package payment

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"sync"
	"time"

	"undangan-lirasa/server/internal/domain"
	"undangan-lirasa/server/internal/invitation"
	"undangan-lirasa/server/internal/store"
)

// Notifier mengirim invoice/pengingat lewat email & WhatsApp. Implementasi dev hanya mencatat log.
type Notifier interface {
	Invoice(ctx context.Context, o *domain.Order, inv *domain.Invitation)
	Reminder(ctx context.Context, inv *domain.Invitation, daysLeft int)
}

// Purger membersihkan cache CDN per slug (Cloudflare) setelah status/konten berubah.
type Purger interface {
	PurgeSlug(ctx context.Context, slug string)
}

type MediaDeleter interface {
	DeleteFolder(ctx context.Context, invitationID string) error
}

type Service struct {
	Store    store.Store
	Gateway  Gateway  // iPaymu: dipakai saat Active = "ipaymu", dan selalu untuk menyelesaikan order iPaymu lama
	Midtrans Midtrans // nil bila Midtrans tidak dikonfigurasi
	Tripay   Tripay   // nil bila Tripay tidak dikonfigurasi
	// Active: gateway untuk tagihan baru (PAYMENT_GATEWAY). Kosong = otomatis: Tripay bila dikonfigurasi,
	// lalu Midtrans, lalu iPaymu. Nilai "ipaymu" | "midtrans" | "tripay" memaksa gateway itu.
	Active    string
	Notify    Notifier
	Purge     Purger
	Media     MediaDeleter
	PublicURL string // https://tandang.id
	APIURL    string // https://api.tandang.id
	Now       func() time.Time
	Log       *slog.Logger

	locks sync.Map // reference_id -> *sync.Mutex (di produksi: SELECT ... FOR UPDATE di Postgres)
}

var (
	ErrAmountMismatch = errors.New("nominal tidak cocok")
	ErrRefMismatch    = errors.New("reference_id tidak cocok")
	ErrNotPaid        = errors.New("transaksi belum lunas")
	ErrOrderClosed    = errors.New("order sudah tidak pending")
	ErrRefundDenied   = errors.New("refund tidak memenuhi syarat")
	ErrBadPackage     = errors.New("paket tidak valid")
	ErrGateway        = errors.New("layanan pembayaran sedang bermasalah, coba lagi sebentar")
	ErrArchived       = errors.New("undangan sudah diarsipkan dan tidak bisa dibayar; buat undangan baru")
	ErrPaidButClosed  = errors.New("pembayaran diterima, tetapi undangan tidak bisa diaktifkan; tim akan menghubungi Anda untuk refund")
)

// ActiveGateway: gateway yang dipakai untuk tagihan baru (pembeli dalam negeri).
// PAYMENT_GATEWAY kosong: Tripay bila kuncinya ada, lalu Midtrans, lalu iPaymu, supaya deploy yang belum
// punya kunci Tripay tetap memakai gateway yang sudah jalan.
func (s *Service) ActiveGateway() string {
	switch {
	case s.Active == GatewayMidtrans && s.Midtrans != nil:
		return GatewayMidtrans
	case s.Active == GatewayTripay && s.Tripay != nil:
		return GatewayTripay
	case s.Active == "" && s.Tripay != nil:
		return GatewayTripay
	case s.Active == "" && s.Midtrans != nil:
		return GatewayMidtrans
	}
	return GatewayIPaymu
}

// CardIntlAvailable: pilihan "bayar dari luar negeri" (kartu kredit/debit internasional lewat Midtrans)
// hanya tersedia bila Midtrans dikonfigurasi, apa pun gateway bawaannya.
func (s *Service) CardIntlAvailable() bool { return s.Midtrans != nil }

// checkoutGateway: nilai kolom gateway untuk tagihan baru.
func (s *Service) checkoutGateway(international bool) string {
	if international {
		return GatewayMidtransCard
	}
	return s.ActiveGateway()
}

// orderGateway: gateway yang membuat tagihan order ini. Order lama tanpa nilai = iPaymu.
// Tagihan kartu internasional dibuat lewat Midtrans, jadi diverifikasi sebagai Midtrans.
func orderGateway(o *domain.Order) string {
	switch o.Gateway {
	case GatewayMidtrans, GatewayTripay:
		return o.Gateway
	case GatewayMidtransCard:
		return GatewayMidtrans
	}
	return GatewayIPaymu
}

// rawGateway: nilai kolom gateway apa adanya (kosong = iPaymu), untuk membedakan tagihan kartu internasional.
func rawGateway(o *domain.Order) string {
	if o.Gateway == "" {
		return GatewayIPaymu
	}
	return o.Gateway
}

func (s *Service) lock(ref string) func() {
	m, _ := s.locks.LoadOrStore(ref, &sync.Mutex{})
	mu := m.(*sync.Mutex)
	mu.Lock()
	return mu.Unlock
}

func newRef(now time.Time) string {
	b := make([]byte, 4)
	_, _ = rand.Read(b)
	return fmt.Sprintf("TDG-%s-%X", now.Format("060102"), b)
}

type CheckoutInput struct {
	InvitationID string
	UserID       string
	Package      domain.Package
	PromoCode    string
	Kind         string // "" = otomatis (new/upgrade), atau "extend"
	BuyerName    string
	BuyerEmail   string
	BuyerPhone   string
	// International: pembeli di luar negeri membayar dengan kartu kredit/debit internasional (Visa, Mastercard,
	// JCB, Amex) lewat Snap Midtrans khusus kartu dengan 3D Secure. Harga tetap rupiah.
	International bool
}

var ErrCardIntlUnavailable = errors.New("pembayaran kartu internasional belum tersedia")

// reusablePending mengembalikan tagihan pending yang masih berlaku dan punya link pembayaran, atau nil.
// Tagihan dari gateway lain tidak dipakai ulang: setelah PAYMENT_GATEWAY diganti, tagihan baru dibuat lewat gateway aktif.
func (s *Service) reusablePending(ctx context.Context, invID, kind string, pkg domain.Package, promo, gateway string, now time.Time) (*domain.Order, error) {
	list, err := s.Store.ListOrdersByInvitation(ctx, invID)
	if err != nil {
		return nil, err
	}
	for i := range list {
		o := list[i]
		if o.Status == domain.OrderPending && o.Kind == kind && o.Package == pkg && o.PaymentURL != "" &&
			o.PromoCode == strings.ToUpper(promo) && o.ExpiresAt.After(now) && rawGateway(&o) == gateway {
			return &o, nil
		}
	}
	return nil, nil
}

// CancelOrder membatalkan tagihan yang masih pending. Undangan yang belum pernah lunas kembali ke draft.
// Pembatalan di sisi iPaymu belum dilakukan; tagihan yang sudah dibayar tetap ditolak (ErrOrderClosed).
func (s *Service) CancelOrder(ctx context.Context, ref, actor string) (*domain.Order, error) {
	o, err := s.Store.GetOrderByRef(ctx, ref)
	if err != nil {
		return nil, err
	}
	out, err := s.expireOrder(ctx, o)
	if err != nil {
		return nil, err
	}
	_ = s.Store.AddAudit(ctx, domain.AuditLog{Actor: actor, Action: "order.cancelled", Target: ref, Diff: "{}"})
	return out, nil
}

// quote menentukan jenis order dan harga yang ditagih untuk undangan ini: baru = harga paket,
// upgrade = selisih harga paket, extend = biaya perpanjangan paket yang sama.
func quote(inv *domain.Invitation, pkg domain.Package, kind string) (int, domain.Package, string, error) {
	switch {
	case kind == "extend":
		if inv.Status != domain.StatusActive && inv.Status != domain.StatusExpired {
			return 0, pkg, kind, domain.ErrInvalidTransition
		}
		return domain.ExtendPrice, inv.Package, kind, nil
	case inv.Status == domain.StatusActive:
		price, err := domain.UpgradePrice(inv.Package, pkg)
		return price, pkg, "upgrade", err
	case inv.Status == domain.StatusDraft || inv.Status == domain.StatusPendingPayment:
		if !pkg.Sellable() {
			return 0, pkg, "new", ErrBadPackage
		}
		return domain.Packages[pkg].Price, pkg, "new", nil
	default:
		return 0, pkg, kind, domain.ErrInvalidTransition
	}
}

// promoDiscount memeriksa kode promo (aktif, masa berlaku, kuota, paket, minimal belanja, batas per pengguna)
// dan menghitung potongan untuk harga yang ditagih. Kode kosong = tanpa potongan.
func (s *Service) promoDiscount(ctx context.Context, code, userID string, price int, pkg domain.Package, now time.Time) (int, error) {
	code = strings.TrimSpace(code)
	if code == "" {
		return 0, nil
	}
	p, err := s.Store.GetPromo(ctx, code)
	if err != nil {
		return 0, domain.ErrPromoInvalid
	}
	d, err := p.Discount(price, pkg, now)
	if err != nil {
		return 0, err
	}
	if p.PerUserLimit != nil && userID != "" {
		n, err := s.Store.CountPromoUses(ctx, p.Code, userID)
		if err != nil {
			return 0, err
		}
		if n >= *p.PerUserLimit {
			return 0, fmt.Errorf("%w: batas pemakaian untuk akun Anda sudah tercapai", domain.ErrPromoInvalid)
		}
	}
	return d, nil
}

// PromoPreview: potongan dan total yang akan ditagih bila kode dipakai, dihitung sama persis dengan Checkout.
// Tanpa undangan (invitationID kosong), harga paket penuh dipakai.
func (s *Service) PromoPreview(ctx context.Context, invitationID, userID string, pkg domain.Package, kind, code string) (price, discount int, err error) {
	price = domain.Packages[pkg].Price
	if invitationID != "" {
		inv, err := s.Store.GetInvitation(ctx, invitationID)
		if err != nil {
			return 0, 0, err
		}
		if price, pkg, _, err = quote(inv, pkg, kind); err != nil {
			return 0, 0, err
		}
	} else if !pkg.Sellable() {
		return 0, 0, ErrBadPackage
	}
	discount, err = s.promoDiscount(ctx, code, userID, price, pkg, s.Now())
	return price, discount, err
}

// Checkout membuat order dengan harga terkunci lalu meminta URL pembayaran ke gateway aktif (iPaymu atau Midtrans).
func (s *Service) Checkout(ctx context.Context, in CheckoutInput) (*domain.Order, error) {
	now := s.Now()
	inv, err := s.Store.GetInvitation(ctx, in.InvitationID)
	if err != nil {
		return nil, err
	}
	if inv.Status == domain.StatusArchived {
		return nil, ErrArchived
	}
	price, pkg, kind, err := quote(inv, in.Package, in.Kind)
	if err != nil {
		return nil, err
	}
	// Tolak sebelum bayar bila daftar tamu atau isi undangan melebihi batas paket.
	if kind != "extend" {
		if q := domain.Packages[pkg].GuestQuota; q > 0 {
			gs, err := s.Store.ListGuests(ctx, inv.ID)
			if err != nil {
				return nil, err
			}
			if len(gs) > q {
				return nil, fmt.Errorf("%w: paket ini maksimal %d nama tamu, daftar Anda %d", invitation.ErrFeature, q, len(gs))
			}
		}
		if _, err := invitation.ValidateContent(inv.Content, pkg); err != nil {
			return nil, err
		}
	}

	if in.International && !s.CardIntlAvailable() {
		return nil, ErrCardIntlUnavailable
	}
	gateway := s.checkoutGateway(in.International)
	// Pakai ulang tagihan yang masih berlaku untuk paket, jenis, promo, dan cara bayar yang sama, supaya tidak ada tagihan menggantung.
	if reuse, err := s.reusablePending(ctx, inv.ID, kind, pkg, in.PromoCode, gateway, now); err != nil {
		return nil, err
	} else if reuse != nil {
		return reuse, nil
	}
	discount, err := s.promoDiscount(ctx, in.PromoCode, in.UserID, price, pkg, now)
	if err != nil {
		return nil, err
	}

	o := &domain.Order{
		ReferenceID:  newRef(now),
		InvitationID: inv.ID,
		UserID:       in.UserID,
		Package:      pkg,
		Kind:         kind,
		Amount:       price,
		Discount:     discount,
		PromoCode:    strings.ToUpper(in.PromoCode),
		Status:       domain.OrderPending,
		Gateway:      gateway,
		ExpiresAt:    now.Add(domain.OrderTTL),
	}
	if gateway == GatewayTripay {
		// Batas bayar Tripay berbeda per channel (QRIS paling lama 60 menit); order ikut batas itu supaya
		// link yang sudah kedaluwarsa di Tripay tidak dipakai ulang.
		o.ExpiresAt = now.Add(s.Tripay.ExpiryFor(domain.OrderTTL))
	}
	if err := s.Store.CreateOrder(ctx, o); err != nil {
		return nil, err
	}
	if kind == "new" {
		if _, err := s.Store.UpdateInvitation(ctx, inv.ID, func(i *domain.Invitation) error {
			st, err := domain.Next(i.Status, domain.TrCheckout)
			i.Status = st
			return err
		}); err != nil {
			return nil, err
		}
	}

	payable := o.Amount - o.Discount
	if payable == 0 { // promo 100%: tidak perlu gateway, tapi tetap lewat jalur markPaid yang sama
		return s.markPaid(ctx, o.ReferenceID, "FREE-"+o.ReferenceID, now)
	}
	req := RedirectRequest{
		ReferenceID:  o.ReferenceID,
		Product:      fmt.Sprintf("Lirasa %s (%s)", domain.Packages[o.Package].Name, kind),
		Amount:       payable,
		BuyerName:    in.BuyerName,
		BuyerEmail:   in.BuyerEmail,
		BuyerPhone:   in.BuyerPhone,
		ReturnURL:    fmt.Sprintf("%s/app/bayar/%s", s.PublicURL, o.ReferenceID),
		CancelURL:    fmt.Sprintf("%s/app/bayar/%s?batal=1", s.PublicURL, o.ReferenceID),
		NotifyURL:    s.APIURL + "/api/v1/webhooks/ipaymu",
		ExpiredHours: 24,
	}
	var res *RedirectResult
	switch o.Gateway {
	case GatewayTripay:
		req.NotifyURL = s.APIURL + "/api/v1/webhooks/tripay"
		req.ExpiresAt = o.ExpiresAt
		res, err = s.Tripay.Create(ctx, req)
	case GatewayMidtrans, GatewayMidtransCard:
		// URL notifikasi juga dikirim per transaksi (header X-Override-Notification).
		req.NotifyURL = s.APIURL + "/api/v1/webhooks/midtrans"
		req.CardOnly = o.Gateway == GatewayMidtransCard
		res, err = s.Midtrans.CreateSnap(ctx, req)
	default:
		res, err = s.Gateway.CreateRedirect(ctx, req)
	}
	if err != nil {
		// Detail asli hanya di log server; pelanggan melihat pesan umum. Order dibatalkan agar tidak menggantung.
		s.Log.Error("gateway gagal membuat tagihan", "gateway", o.Gateway, "ref", o.ReferenceID, "err", err)
		_, _ = s.expireOrder(ctx, o)
		return nil, ErrGateway
	}
	return s.Store.UpdateOrder(ctx, o.ReferenceID, func(x *domain.Order) error {
		x.GatewayRef, x.PaymentURL = res.SessionID, res.URL
		return nil
	})
}

// HandleCallback dipanggil dari POST /webhooks/ipaymu. Isi callback disimpan apa adanya
// ke payment_events, lalu status SELALU dicek ulang ke iPaymu sebelum order ditandai paid.
func (s *Service) HandleCallback(ctx context.Context, cb *Callback, raw []byte) error {
	return s.processEvent(ctx, GatewayIPaymu, "ipaymu:"+cb.TrxID+":"+cb.StatusCode, cb.ReferenceID, cb.TrxID, raw)
}

// HandleMidtransNotification dipanggil dari POST /webhooks/midtrans. Signature notifikasi diperiksa
// (SHA512 dengan server key), isi disimpan ke payment_events, lalu status SELALU dicek ulang lewat
// GET Status Midtrans sebelum order ditandai paid. Isi notifikasi tidak pernah dipakai sebagai bukti lunas.
func (s *Service) HandleMidtransNotification(ctx context.Context, raw []byte) (*MidtransNotification, error) {
	if s.Midtrans == nil {
		return nil, ErrGateway
	}
	n, err := ParseMidtransNotification(raw)
	if err != nil {
		return n, err
	}
	if !s.Midtrans.ValidSignature(n.OrderID, n.StatusCode, n.GrossAmount, n.SignatureKey) {
		return n, ErrBadSignature
	}
	key := "midtrans:" + n.TransactionID + ":" + n.TransactionStatus + ":" + n.FraudStatus
	return n, s.processEvent(ctx, GatewayMidtrans, key, n.OrderID, "", raw)
}

// HandleTripayCallback dipanggil dari POST /webhooks/tripay. X-Callback-Signature (HMAC-SHA256 body dengan
// private key) wajib cocok, lalu status SELALU dicek ulang lewat transaction/detail Tripay sebelum order
// ditandai paid. Event selain payment_status diabaikan.
func (s *Service) HandleTripayCallback(ctx context.Context, raw []byte, signature, event string) (*TripayCallback, error) {
	if s.Tripay == nil {
		return nil, ErrGateway
	}
	if !s.Tripay.ValidCallback(raw, signature) {
		return nil, ErrBadSignature
	}
	cb := &TripayCallback{}
	if err := json.Unmarshal(raw, cb); err != nil || cb.Reference == "" || cb.MerchantRef == "" {
		return cb, ErrBadCallback
	}
	if event != "" && event != "payment_status" {
		return cb, nil
	}
	key := "tripay:" + cb.Reference + ":" + strings.ToUpper(cb.Status)
	return cb, s.processEvent(ctx, GatewayTripay, key, cb.MerchantRef, cb.Reference, raw)
}

// processEvent: alur bersama callback iPaymu dan notifikasi Midtrans. Idempoten lewat idempotency key;
// kiriman ulang untuk order yang masih pending tetap diproses (percobaan sebelumnya bisa gagal di tengah).
func (s *Service) processEvent(ctx context.Context, gw, key, ref, trxID string, raw []byte) error {
	inserted, err := s.Store.InsertPaymentEvent(ctx, &domain.PaymentEvent{
		OrderRef: ref, IdempotencyKey: key, Payload: json.RawMessage(safeJSON(raw)),
	})
	if err != nil {
		return err
	}
	retry := !inserted
	if retry {
		// Event yang sama pernah tercatat. Abaikan hanya bila order-nya sudah tidak pending (sudah diproses).
		// Bila percobaan sebelumnya gagal (cek ke gateway error, server restart, panic), order masih pending
		// dan kiriman ulang harus diproses lagi; kalau tidak, order itu tidak pernah lunas.
		o, err := s.Store.GetOrderByRef(ctx, ref)
		if errors.Is(err, store.ErrNotFound) || (err == nil && o.Status != domain.OrderPending) {
			s.Log.Info("callback duplikat diabaikan", "key", key)
			return nil
		}
		if err != nil {
			return err
		}
		s.Log.Info("callback ulang untuk order yang masih pending, dicek ulang ke gateway", "key", key)
	}
	_, err = s.Verify(ctx, ref, trxID)
	switch {
	case err == nil:
		s.Log.Info("callback pembayaran: order lunas", "gateway", gw, "key", key, "ref", ref)
	case errors.Is(err, ErrNotPaid):
		// Isi callback bilang berhasil, tetapi cek ulang ke gateway belum lunas (misalnya tes notif dari dashboard).
		s.Log.Info("callback pembayaran: transaksi belum lunas menurut cek ke gateway", "gateway", gw, "key", key, "ref", ref, "err", err)
	case errors.Is(err, ErrOrderClosed):
	default:
		s.Log.Warn("callback pembayaran belum bisa menandai lunas", "gateway", gw, "key", key, "ref", ref, "err", err)
	}
	// Callback ulang yang kalah cepat dari proses lain (order sudah lunas) tidak menimpa catatan "ok".
	if !(retry && errors.Is(err, ErrOrderClosed)) {
		note := "ok"
		if err != nil {
			note = err.Error()
		}
		_ = s.Store.UpdatePaymentEvent(ctx, key, err == nil, note)
	}
	if errors.Is(err, ErrOrderClosed) || errors.Is(err, store.ErrNotFound) {
		s.flagLatePayment(ctx, gw, ref, trxID)
	}
	if errors.Is(err, ErrNotPaid) || errors.Is(err, ErrOrderClosed) {
		return nil // bukan error untuk gateway; cukup tercatat
	}
	return err
}

// flagLatePayment: callback datang untuk order yang sudah tidak pending (kedaluwarsa, dibatalkan, atau sudah dihapus).
// Bila gateway memastikan transaksi itu lunas, uangnya sudah diterima: catat ke antrean refund. Isi callback tidak dipercaya;
// kelunasan dicek ulang lewat API gateway.
func (s *Service) flagLatePayment(ctx context.Context, gw, ref, trxID string) {
	if o, err := s.Store.GetOrderByRef(ctx, ref); err == nil && (o.Status == domain.OrderPaid || o.Status == domain.OrderRefunded) {
		return // callback susulan untuk order yang sudah beres
	}
	var paidID string
	var amount int
	switch gw {
	case GatewayTripay:
		if s.Tripay == nil || trxID == "" {
			return
		}
		t, err := s.Tripay.Detail(ctx, trxID)
		if err != nil || !t.IsPaid() || t.MerchantRef != ref {
			return
		}
		paidID, amount = t.Reference, t.Amount
	case GatewayMidtrans:
		if s.Midtrans == nil {
			return
		}
		st, err := s.Midtrans.Status(ctx, ref)
		if err != nil || !st.IsPaid() || st.OrderID != ref {
			return
		}
		paidID, amount = st.TransactionID, st.GrossAmount
	default:
		trx, err := s.Gateway.CheckTransaction(ctx, trxID)
		if err != nil || !trx.IsPaid() || trx.ReferenceID != ref {
			return
		}
		paidID, amount = trx.TransactionID, trx.Amount
	}
	_ = s.Store.AddAudit(ctx, domain.AuditLog{Actor: gw, Action: "order.paid_invitation_closed", Target: ref,
		Diff: fmt.Sprintf(`{"reason":"order_closed_or_deleted","trx_id":%q,"amount":%d}`, paidID, amount)})
	s.Log.Error("pembayaran diterima untuk order yang sudah tidak aktif, perlu refund", "gateway", gw, "ref", ref, "trx", paidID)
}

func safeJSON(raw []byte) []byte {
	if json.Valid(raw) {
		return raw
	}
	b, _ := json.Marshal(string(raw))
	return b
}

// Verify mengecek transaksi ke gateway order ini (iPaymu atau Midtrans) dan mencocokkan reference_id + nominal
// sebelum mengubah status. Order lama iPaymu tetap dicek ke iPaymu walau gateway aktif sudah Midtrans.
func (s *Service) Verify(ctx context.Context, ref, trxID string) (*domain.Order, error) {
	unlock := s.lock(ref)
	defer unlock()

	o, err := s.Store.GetOrderByRef(ctx, ref)
	if err != nil {
		return nil, err
	}
	if o.Status != domain.OrderPending {
		return o, ErrOrderClosed
	}
	switch orderGateway(o) {
	case GatewayMidtrans:
		return s.verifyMidtrans(ctx, o)
	case GatewayTripay:
		return s.verifyTripay(ctx, o, trxID)
	}
	if trxID == "" {
		// Yang tersimpan di GatewayRef setelah checkout adalah SessionID iPaymu, bukan ID transaksi.
		// Cari ID transaksinya lewat riwayat iPaymu berdasarkan referenceId kita.
		if trxID, err = s.Gateway.FindByReference(ctx, ref, o.CreatedAt.Add(-24*time.Hour)); err != nil {
			return nil, err
		}
		if trxID == "" {
			return o, ErrNotPaid // belum ada transaksi di iPaymu
		}
	}
	trx, err := s.Gateway.CheckTransaction(ctx, trxID)
	if err != nil {
		return nil, err
	}
	if trx.ReferenceID != o.ReferenceID {
		return nil, ErrRefMismatch
	}
	// Transaksi harus sesi pembayaran yang dibuat server kita saat checkout (GatewayRef = SessionID iPaymu),
	// bukan transaksi lain yang kebetulan memakai reference yang sama.
	if trx.SessionID != "" && o.GatewayRef != "" && !strings.EqualFold(trx.SessionID, o.GatewayRef) {
		return nil, fmt.Errorf("%w: sesi iPaymu %s bukan milik order ini", ErrRefMismatch, trx.SessionID)
	}
	// Nominal dibuat server saat checkout dan tidak bisa diubah pembeli di halaman iPaymu. Biaya admin yang
	// ditanggung pembeli membuat Amount lebih besar dari tagihan, jadi perbedaan nominal hanya dicatat.
	if !trx.Covers(o.Amount - o.Discount) {
		s.Log.Warn("nominal iPaymu berbeda dari tagihan", "ref", ref, "tagihan", o.Amount-o.Discount, "amount", trx.Amount, "fee", trx.Fee, "sub_total", trx.SubTotal)
	}
	if trx.IsExpired() {
		return s.expireOrder(ctx, o)
	}
	if !trx.IsPaid() {
		// Status asli dari iPaymu ikut dibawa agar terlihat di log dan catatan payment_event.
		return o, fmt.Errorf("%w: status iPaymu %d (%s), trx %s", ErrNotPaid, trx.Status, trx.StatusDesc, trx.TransactionID)
	}
	paidAt := trx.PaidAt
	if paidAt.IsZero() {
		paidAt = s.Now()
	}
	return s.markPaid(ctx, ref, trx.TransactionID, paidAt)
}

// verifyMidtrans: GET Status Midtrans adalah satu-satunya bukti lunas. order_id dan nominal harus sama persis
// dengan tagihan (biaya Midtrans ditanggung merchant, jadi gross_amount = tagihan). Dipanggil dengan kunci order dipegang.
func (s *Service) verifyMidtrans(ctx context.Context, o *domain.Order) (*domain.Order, error) {
	if s.Midtrans == nil {
		return nil, fmt.Errorf("%w: Midtrans belum dikonfigurasi untuk order %s", ErrGateway, o.ReferenceID)
	}
	st, err := s.Midtrans.Status(ctx, o.ReferenceID)
	if errors.Is(err, ErrMidtransNotFound) {
		return o, ErrNotPaid // pelanggan belum memilih metode bayar
	}
	if err != nil {
		return nil, err
	}
	if st.OrderID != o.ReferenceID {
		return nil, ErrRefMismatch
	}
	if st.IsClosed() {
		return s.expireOrder(ctx, o)
	}
	if !st.IsPaid() {
		return o, fmt.Errorf("%w: status Midtrans %s (fraud %s), trx %s", ErrNotPaid, st.TransactionStatus, st.FraudStatus, st.TransactionID)
	}
	if want := o.Amount - o.Discount; st.GrossAmount != want {
		s.Log.Error("nominal Midtrans berbeda dari tagihan, tidak ditandai lunas", "ref", o.ReferenceID, "tagihan", want, "gross_amount", st.GrossAmount)
		return nil, fmt.Errorf("%w: tagihan %d, Midtrans %d", ErrAmountMismatch, want, st.GrossAmount)
	}
	paidAt := st.SettledAt
	if paidAt.IsZero() {
		paidAt = s.Now()
	}
	return s.markPaid(ctx, o.ReferenceID, st.TransactionID, paidAt)
}

// verifyTripay: transaction/detail Tripay adalah satu-satunya bukti lunas. Reference yang dicek adalah milik
// order (GatewayRef dari checkout), merchant_ref harus sama dan nominal sama dengan tagihan (dengan atau tanpa
// biaya yang dibebankan ke pembeli). Dipanggil dengan kunci order dipegang.
func (s *Service) verifyTripay(ctx context.Context, o *domain.Order, trxID string) (*domain.Order, error) {
	if s.Tripay == nil {
		return nil, fmt.Errorf("%w: Tripay belum dikonfigurasi untuk order %s", ErrGateway, o.ReferenceID)
	}
	ref := o.GatewayRef
	if ref == "" {
		ref = trxID
	}
	if ref == "" {
		return o, ErrNotPaid
	}
	if trxID != "" && o.GatewayRef != "" && !strings.EqualFold(trxID, o.GatewayRef) {
		return nil, fmt.Errorf("%w: reference Tripay %s bukan milik order ini", ErrRefMismatch, trxID)
	}
	t, err := s.Tripay.Detail(ctx, ref)
	if errors.Is(err, ErrTripayNotFound) {
		return o, ErrNotPaid
	}
	if err != nil {
		return nil, err
	}
	if t.MerchantRef != o.ReferenceID {
		return nil, ErrRefMismatch
	}
	if t.IsClosed() {
		return s.expireOrder(ctx, o)
	}
	if !t.IsPaid() {
		return o, fmt.Errorf("%w: status Tripay %s, reference %s", ErrNotPaid, t.Status, t.Reference)
	}
	if want := o.Amount - o.Discount; !t.Covers(want) {
		s.Log.Error("nominal Tripay berbeda dari tagihan, tidak ditandai lunas", "ref", o.ReferenceID, "tagihan", want, "amount", t.Amount, "fee_customer", t.FeeCustomer)
		return nil, fmt.Errorf("%w: tagihan %d, Tripay %d", ErrAmountMismatch, want, t.Amount)
	}
	paidAt := t.PaidAt
	if paidAt.IsZero() {
		paidAt = s.Now()
	}
	return s.markPaid(ctx, o.ReferenceID, t.Reference, paidAt)
}

// ManualPay: superadmin menandai order lunas secara manual (mis. transfer bank). Memakai jalur markPaid yang sama,
// sehingga undangan ikut aktif dan invoice terkirim. Hanya untuk order yang masih pending.
func (s *Service) ManualPay(ctx context.Context, ref, actor string) (*domain.Order, error) {
	o, err := s.markPaid(ctx, ref, "MANUAL-"+ref, s.Now())
	if err != nil && !errors.Is(err, ErrPaidButClosed) {
		return o, err
	}
	_ = s.Store.AddAudit(ctx, domain.AuditLog{Actor: actor, Action: "order.manual_pay", Target: ref, Diff: `{"status":"paid"}`})
	return o, err
}

func (s *Service) markPaid(ctx context.Context, ref, gatewayRef string, paidAt time.Time) (*domain.Order, error) {
	o, err := s.Store.UpdateOrder(ctx, ref, func(x *domain.Order) error {
		if x.Status != domain.OrderPending {
			return ErrOrderClosed
		}
		x.Status, x.PaidAt = domain.OrderPaid, &paidAt
		if !strings.HasPrefix(gatewayRef, "FREE-") || x.GatewayRef == "" {
			x.GatewayRef = gatewayRef
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if o.PromoCode != "" {
		if err := s.Store.ConsumePromo(ctx, o.PromoCode); err != nil {
			s.Log.Warn("kuota promo habis saat pelunasan", "ref", ref, "code", o.PromoCode)
		}
	}
	inv, err := s.Store.UpdateInvitation(ctx, o.InvitationID, func(i *domain.Invitation) error {
		trig := domain.TrPaymentVerified
		switch o.Kind {
		case "upgrade":
			trig = domain.TrUpgradePaid
		case "extend":
			trig = domain.TrExtendPaid
		}
		st, err := domain.Next(i.Status, trig)
		if err != nil {
			return err
		}
		i.Status = st
		if i.FirstPaidAt == nil {
			i.FirstPaidAt = &paidAt
		}
		switch o.Kind {
		case "extend":
			base := paidAt
			if i.ExpiresAt != nil && i.ExpiresAt.After(base) {
				base = *i.ExpiresAt
			}
			t := base.AddDate(0, domain.ExtendMonths, 0)
			i.ExpiresAt = &t
		default:
			i.Package = o.Package
			i.Extend(domain.ExpiresAt(o.Package, *i.FirstPaidAt, i.Content))
		}
		i.Settings.ShowBranding = i.Package == domain.PkgHemat || i.Package == domain.PkgEsensial || i.Package == domain.PkgCoba
		return nil
	})
	if err != nil {
		if errors.Is(err, domain.ErrInvalidTransition) {
			// Order sudah tercatat lunas, tapi undangan tidak lagi boleh diaktifkan (misalnya sudah diarsipkan
			// saat tagihan dibayar). Catat untuk tinjauan refund; jangan biarkan dana tanpa jejak.
			_ = s.Store.AddAudit(ctx, domain.AuditLog{Actor: orderGateway(o), Action: "order.paid_invitation_closed", Target: ref,
				Diff: fmt.Sprintf(`{"package":%q,"amount":%d,"kind":%q}`, o.Package, o.Amount-o.Discount, o.Kind)})
			s.Log.Error("pembayaran diterima tetapi undangan tidak bisa diaktifkan, perlu refund", "ref", ref, "invitation_id", o.InvitationID)
			return o, ErrPaidButClosed
		}
		return nil, err
	}
	_ = s.Store.AddAudit(ctx, domain.AuditLog{Actor: orderGateway(o), Action: "order.paid", Target: ref,
		Diff: fmt.Sprintf(`{"package":%q,"amount":%d,"invitation_status":%q}`, o.Package, o.Amount-o.Discount, inv.Status)})
	if s.Purge != nil {
		s.Purge.PurgeSlug(ctx, inv.Slug)
	}
	if s.Notify != nil {
		s.Notify.Invoice(ctx, o, inv)
	}
	return o, nil
}

func (s *Service) expireOrder(ctx context.Context, o *domain.Order) (*domain.Order, error) {
	o, err := s.Store.UpdateOrder(ctx, o.ReferenceID, func(x *domain.Order) error {
		if x.Status != domain.OrderPending {
			return ErrOrderClosed
		}
		x.Status = domain.OrderExpired
		return nil
	})
	if err != nil {
		return nil, err
	}
	if o.Kind == "new" {
		_, _ = s.Store.UpdateInvitation(ctx, o.InvitationID, func(i *domain.Invitation) error {
			if i.Status == domain.StatusPendingPayment {
				i.Status, _ = domain.Next(i.Status, domain.TrBillExpired)
			}
			return nil
		})
	}
	return o, nil
}

// PollPending: cadangan bila callback terlambat (iPaymu maupun Midtrans). Cek setiap 30 detik sampai 30 menit (US-05).
func (s *Service) PollPending(ctx context.Context) {
	orders, _ := s.Store.ListOrders(ctx, domain.OrderPending)
	now := s.Now()
	for _, o := range orders {
		if o.GatewayRef == "" || now.Sub(o.CreatedAt) > 30*time.Minute {
			continue
		}
		if _, err := s.Verify(ctx, o.ReferenceID, ""); err != nil && !errors.Is(err, ErrNotPaid) {
			s.Log.Debug("polling", "ref", o.ReferenceID, "err", err)
		}
	}
}

// ExpireBills: tagihan pending lebih dari 24 jam dikedaluwarsakan, undangan kembali ke draft.
func (s *Service) ExpireBills(ctx context.Context) int {
	orders, _ := s.Store.ListOrders(ctx, domain.OrderPending)
	now, n := s.Now(), 0
	for _, o := range orders {
		if now.After(o.ExpiresAt) {
			unlock := s.lock(o.ReferenceID)
			if _, err := s.expireOrder(ctx, &o); err == nil {
				n++
			}
			unlock()
		}
	}
	return n
}

// Lifecycle: pengingat H-14/H-3, active -> expired, expired + 90 hari -> hapus data & aset.
func (s *Service) Lifecycle(ctx context.Context) (reminded, expired, purged int) {
	invs, _ := s.Store.ListInvitations(ctx, "")
	now := s.Now()
	for _, inv := range invs {
		if inv.ExpiresAt == nil {
			continue
		}
		left := inv.ExpiresAt.Sub(now)
		switch inv.Status {
		case domain.StatusActive:
			if left <= 0 {
				if _, err := s.Store.UpdateInvitation(ctx, inv.ID, func(i *domain.Invitation) error {
					st, err := domain.Next(i.Status, domain.TrTermEnded)
					i.Status = st
					return err
				}); err == nil {
					expired++
					if s.Purge != nil {
						s.Purge.PurgeSlug(ctx, inv.Slug)
					}
				}
				continue
			}
			days := int(left.Hours()/24) + 1
			if (days == 14 || days == 3) && s.Notify != nil {
				// Idempoten per hari: di produksi disimpan di Redis (SETNX reminder:{id}:{days}).
				s.Notify.Reminder(ctx, &inv, days)
				reminded++
			}
		case domain.StatusExpired:
			if now.Sub(*inv.ExpiresAt) > domain.DataRetentionAfter {
				if s.Media != nil {
					if err := s.Media.DeleteFolder(ctx, inv.ID); err != nil {
						s.Log.Error("hapus aset cloudinary", "inv", inv.ID, "err", err)
						continue
					}
				}
				_ = s.Store.DeleteInvitationData(ctx, inv.ID)
				_, _ = s.Store.UpdateInvitation(ctx, inv.ID, func(i *domain.Invitation) error {
					st, err := domain.Next(i.Status, domain.TrPurge)
					i.Status = st
					return err
				})
				purged++
			}
		}
	}
	return
}

// Refund manual oleh admin. Penuh dalam 7 hari bila undangan belum dibuka > 20 tamu unik (PRD 4.3 poin 6).
func (s *Service) Refund(ctx context.Context, ref, actor string, force bool) (*domain.Order, error) {
	unlock := s.lock(ref)
	defer unlock()
	o, err := s.Store.GetOrderByRef(ctx, ref)
	if err != nil {
		return nil, err
	}
	if o.Status != domain.OrderPaid || o.PaidAt == nil {
		return nil, ErrRefundDenied
	}
	opened, _ := s.Store.CountOpenedGuests(ctx, o.InvitationID)
	if !force && (s.Now().Sub(*o.PaidAt) > domain.RefundWindow || opened > domain.RefundMaxOpens) {
		return nil, fmt.Errorf("%w: %d tamu sudah membuka, dibayar %s", ErrRefundDenied, opened, o.PaidAt.Format("2 Jan 2006"))
	}
	o, err = s.Store.UpdateOrder(ctx, ref, func(x *domain.Order) error {
		t := s.Now()
		x.Status, x.RefundedAt = domain.OrderRefunded, &t
		return nil
	})
	if err != nil {
		return nil, err
	}
	if o.Kind == "new" {
		_, _ = s.Store.UpdateInvitation(ctx, o.InvitationID, func(i *domain.Invitation) error {
			i.Status, i.Package, i.ExpiresAt = domain.StatusDraft, domain.PkgCoba, nil
			return nil
		})
	}
	_ = s.Store.AddAudit(ctx, domain.AuditLog{Actor: actor, Action: "order.refund", Target: ref,
		Diff: `{"amount":` + strconv.Itoa(o.Amount-o.Discount) + `,"force":` + strconv.FormatBool(force) + `}`})
	return o, nil
}
