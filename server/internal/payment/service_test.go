package payment

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"undangan-lirasa/server/internal/domain"
	"undangan-lirasa/server/internal/invitation"
	"undangan-lirasa/server/internal/store"
)

type clock struct{ t time.Time }

func (c *clock) Now() time.Time { return c.t }

type recNotify struct{ invoices, reminders int }

func (r *recNotify) Invoice(context.Context, *domain.Order, *domain.Invitation) { r.invoices++ }
func (r *recNotify) Reminder(context.Context, *domain.Invitation, int)          { r.reminders++ }

type recPurge struct{ slugs []string }

func (p *recPurge) PurgeSlug(_ context.Context, s string) { p.slugs = append(p.slugs, s) }

type recMedia struct{ deleted []string }

func (m *recMedia) DeleteFolder(_ context.Context, id string) error {
	m.deleted = append(m.deleted, id)
	return nil
}

func setup(t *testing.T) (*Service, *Fake, *store.Memory, *clock, *domain.Invitation) {
	t.Helper()
	ck := &clock{t: time.Date(2026, 11, 25, 10, 0, 0, 0, time.UTC)}
	st := store.NewMemory()
	st.Now = ck.Now
	fk := NewFake("http://localhost")
	svc := &Service{Store: st, Gateway: fk, Notify: &recNotify{}, Purge: &recPurge{}, Media: &recMedia{},
		PublicURL: "http://localhost", APIURL: "http://localhost", Now: ck.Now, Log: slog.New(slog.NewTextHandler(io.Discard, nil))}
	inv := &domain.Invitation{Slug: "raka-sekar", Theme: "botanikal", Status: domain.StatusDraft, Package: domain.PkgCoba, Content: []byte(`{}`)}
	if err := st.CreateInvitation(context.Background(), inv); err != nil {
		t.Fatal(err)
	}
	return svc, fk, st, ck, inv
}

func checkout(t *testing.T, svc *Service, inv *domain.Invitation, pkg domain.Package, promo string) *domain.Order {
	t.Helper()
	o, err := svc.Checkout(context.Background(), CheckoutInput{InvitationID: inv.ID, Package: pkg, PromoCode: promo})
	if err != nil {
		t.Fatalf("checkout: %v", err)
	}
	return o
}

func TestSignatureMatchesIPaymuFormula(t *testing.T) {
	body := []byte(`{"transactionId":"4719"}`)
	h := sha256.Sum256(body)
	str := "POST:0000001234567890:" + hex.EncodeToString(h[:]) + ":SANDBOX-KEY"
	mac := hmac.New(sha256.New, []byte("SANDBOX-KEY"))
	mac.Write([]byte(str))
	want := hex.EncodeToString(mac.Sum(nil))
	if got := Sign("post", "0000001234567890", body, "SANDBOX-KEY"); got != want {
		t.Fatalf("signature salah: %s != %s", got, want)
	}
}

func TestIPaymuClientSendsSignedRequest(t *testing.T) {
	var gotSig, gotVA string
	var gotBody []byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotSig, gotVA = r.Header.Get("signature"), r.Header.Get("va")
		gotBody, _ = io.ReadAll(r.Body)
		io.WriteString(w, `{"Status":200,"Message":"success","Data":{"TransactionId":4719,"ReferenceId":"TDG-1","Status":1,"StatusDesc":"Berhasil","Amount":"249000","SuccessDate":"2026-11-25 10:00:00"}}`)
	}))
	defer srv.Close()
	c := NewIPaymu("VA1", "KEY1", true)
	c.BaseURL = srv.URL
	trx, err := c.CheckTransaction(context.Background(), "4719")
	if err != nil {
		t.Fatal(err)
	}
	if gotVA != "VA1" || gotSig != Sign("POST", "VA1", gotBody, "KEY1") {
		t.Fatal("header va/signature tidak sesuai")
	}
	if !trx.IsPaid() || trx.Amount != 249000 || trx.ReferenceID != "TDG-1" || trx.TransactionID != "4719" {
		t.Fatalf("parse transaksi salah: %+v", trx)
	}
}

func TestCheckoutLocksPriceAndMovesToPending(t *testing.T) {
	svc, _, st, _, inv := setup(t)
	o := checkout(t, svc, inv, domain.PkgSignature, "")
	if o.Amount != 249000 || o.Kind != "new" || o.PaymentURL == "" {
		t.Fatalf("order salah: %+v", o)
	}
	got, _ := st.GetInvitation(context.Background(), inv.ID)
	if got.Status != domain.StatusPendingPayment {
		t.Fatalf("status %s, harus pending_payment", got.Status)
	}
	if _, err := svc.Checkout(context.Background(), CheckoutInput{InvitationID: inv.ID, Package: domain.PkgCoba}); !errors.Is(err, ErrBadPackage) {
		t.Fatalf("paket gratis tidak boleh di-checkout: %v", err)
	}
}

func TestCallbackAloneNeverActivates(t *testing.T) {
	svc, _, st, _, inv := setup(t)
	o := checkout(t, svc, inv, domain.PkgSignature, "")
	// Callback palsu mengaku "berhasil", tapi iPaymu bilang masih pending.
	err := svc.HandleCallback(context.Background(), &Callback{TrxID: o.GatewayRef, ReferenceID: o.ReferenceID, Status: "berhasil", StatusCode: "1", Amount: "249000"}, []byte(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	got, _ := st.GetInvitation(context.Background(), inv.ID)
	ord, _ := st.GetOrderByRef(context.Background(), o.ReferenceID)
	if got.Status != domain.StatusPendingPayment || ord.Status != domain.OrderPending {
		t.Fatalf("callback tanpa verifikasi mengubah status: inv=%s order=%s", got.Status, ord.Status)
	}
	evs, _ := st.ListPaymentEvents(context.Background(), o.ReferenceID)
	if len(evs) != 1 || evs[0].Verified {
		t.Fatalf("payment_event harus tercatat dan tidak terverifikasi: %+v", evs)
	}
}

func TestVerifiedCallbackActivatesOnceIdempotent(t *testing.T) {
	svc, fk, st, ck, inv := setup(t)
	o := checkout(t, svc, inv, domain.PkgSignature, "")
	fk.SetStatus(o.GatewayRef, 1)
	cb := &Callback{TrxID: o.GatewayRef, ReferenceID: o.ReferenceID, Status: "berhasil", StatusCode: "1"}

	var wg sync.WaitGroup
	for i := 0; i < 10; i++ { // callback ganda bersamaan
		wg.Add(1)
		go func() { defer wg.Done(); _ = svc.HandleCallback(context.Background(), cb, []byte(`{}`)) }()
	}
	wg.Wait()

	got, _ := st.GetInvitation(context.Background(), inv.ID)
	if got.Status != domain.StatusActive || got.Package != domain.PkgSignature {
		t.Fatalf("harus active/signature: %s/%s", got.Status, got.Package)
	}
	if got.ExpiresAt == nil || !got.ExpiresAt.Equal(ck.t.AddDate(0, 12, 0)) && got.ExpiresAt.Sub(ck.t) < 360*24*time.Hour {
		t.Fatalf("expires_at salah: %v", got.ExpiresAt)
	}
	if n := svc.Notify.(*recNotify).invoices; n != 1 {
		t.Fatalf("invoice terkirim %d kali, harus 1", n)
	}
	evs, _ := st.ListPaymentEvents(context.Background(), "")
	if len(evs) != 1 {
		t.Fatalf("idempotency key gagal: %d event", len(evs))
	}
	if p := svc.Purge.(*recPurge).slugs; len(p) != 1 || p[0] != "raka-sekar" {
		t.Fatalf("cache slug harus di-purge sekali: %v", p)
	}
}

func TestFailedCallbackIsRetriedWhileOrderPending(t *testing.T) {
	svc, fk, st, _, inv := setup(t)
	o := checkout(t, svc, inv, domain.PkgSignature, "")
	fk.SetStatus(o.GatewayRef, 1)
	cb := &Callback{TrxID: o.GatewayRef, ReferenceID: o.ReferenceID, Status: "berhasil", StatusCode: "1"}
	ctx := context.Background()

	// Percobaan pertama gagal (di sini sesi iPaymu sempat tidak cocok); iPaymu akan mengirim ulang.
	fk.mu.Lock()
	fk.trx[o.GatewayRef].SessionID = "SESI-LAIN"
	fk.mu.Unlock()
	if err := svc.HandleCallback(ctx, cb, []byte(`{}`)); err == nil {
		t.Fatal("percobaan pertama harus gagal")
	}
	fk.mu.Lock()
	fk.trx[o.GatewayRef].SessionID = o.GatewayRef
	fk.mu.Unlock()

	// Kiriman ulang dengan trx_id dan status yang sama tidak boleh diabaikan selama order masih pending.
	if err := svc.HandleCallback(ctx, cb, []byte(`{}`)); err != nil {
		t.Fatal(err)
	}
	ord, _ := st.GetOrderByRef(ctx, o.ReferenceID)
	if ord.Status != domain.OrderPaid {
		t.Fatalf("callback ulang harus menandai lunas, status %s", ord.Status)
	}
	evs, _ := st.ListPaymentEvents(ctx, o.ReferenceID)
	if len(evs) != 1 || !evs[0].Verified || evs[0].Note != "ok" {
		t.Fatalf("payment_event harus satu dan terverifikasi: %+v", evs)
	}

	// Setelah lunas, kiriman berikutnya baru benar-benar duplikat dan catatannya tetap "ok".
	if err := svc.HandleCallback(ctx, cb, []byte(`{}`)); err != nil {
		t.Fatal(err)
	}
	evs, _ = st.ListPaymentEvents(ctx, o.ReferenceID)
	if !evs[0].Verified || evs[0].Note != "ok" {
		t.Fatalf("catatan event tertimpa: %+v", evs)
	}
	if n := svc.Notify.(*recNotify).invoices; n != 1 {
		t.Fatalf("invoice terkirim %d kali, harus 1", n)
	}
}

func TestAmountDifferenceOnlyLogged(t *testing.T) {
	svc, fk, st, _, inv := setup(t)
	o := checkout(t, svc, inv, domain.PkgSignature, "")
	fk.SetStatus(o.GatewayRef, 1)
	fk.AmountOverride[o.GatewayRef] = 1000
	got, err := svc.Verify(context.Background(), o.ReferenceID, o.GatewayRef)
	if err != nil || got.Status != domain.OrderPaid {
		t.Fatalf("nominal beda hanya dicatat, order tetap lunas lewat ref dan status: %v %+v", err, got)
	}
	if inv2, _ := st.GetInvitation(context.Background(), inv.ID); inv2.Status != domain.StatusActive {
		t.Fatal("undangan harus aktif")
	}
}

func TestForeignSessionRejected(t *testing.T) {
	svc, fk, st, _, inv := setup(t)
	o := checkout(t, svc, inv, domain.PkgSignature, "")
	fk.SetStatus(o.GatewayRef, 1)
	fk.mu.Lock()
	fk.trx[o.GatewayRef].SessionID = "SESI-LAIN"
	fk.mu.Unlock()
	if _, err := svc.Verify(context.Background(), o.ReferenceID, o.GatewayRef); !errors.Is(err, ErrRefMismatch) {
		t.Fatalf("transaksi dari sesi lain harus ditolak: %v", err)
	}
	if inv2, _ := st.GetInvitation(context.Background(), inv.ID); inv2.Status == domain.StatusActive {
		t.Fatal("undangan tidak boleh aktif")
	}
}

func TestReferenceMismatchRejected(t *testing.T) {
	svc, fk, _, _, inv := setup(t)
	o1 := checkout(t, svc, inv, domain.PkgEsensial, "")
	o2 := checkout(t, svc, inv, domain.PkgSignature, "") // paket berbeda: tagihan pending tidak dipakai ulang
	fk.SetStatus(o1.GatewayRef, 1)
	// penyerang memakai trx_id lunas milik order lain
	if _, err := svc.Verify(context.Background(), o2.ReferenceID, o1.GatewayRef); !errors.Is(err, ErrRefMismatch) {
		t.Fatalf("harus ErrRefMismatch, dapat %v", err)
	}
}

func TestBillExpiresAfter24hBackToDraft(t *testing.T) {
	svc, _, st, ck, inv := setup(t)
	o := checkout(t, svc, inv, domain.PkgSignature, "")
	ck.t = ck.t.Add(23 * time.Hour)
	if n := svc.ExpireBills(context.Background()); n != 0 {
		t.Fatal("belum 24 jam")
	}
	ck.t = ck.t.Add(2 * time.Hour)
	if n := svc.ExpireBills(context.Background()); n != 1 {
		t.Fatal("tagihan harus kedaluwarsa")
	}
	got, _ := st.GetInvitation(context.Background(), inv.ID)
	ord, _ := st.GetOrderByRef(context.Background(), o.ReferenceID)
	if got.Status != domain.StatusDraft || ord.Status != domain.OrderExpired {
		t.Fatalf("inv=%s order=%s", got.Status, ord.Status)
	}
}

func TestPollingActivatesWhenCallbackLate(t *testing.T) {
	svc, fk, st, ck, inv := setup(t)
	o := checkout(t, svc, inv, domain.PkgEsensial, "")
	svc.PollPending(context.Background())
	got, _ := st.GetInvitation(context.Background(), inv.ID)
	if got.Status != domain.StatusPendingPayment {
		t.Fatal("belum bayar, harus tetap pending")
	}
	fk.SetStatus(o.GatewayRef, 1)
	ck.t = ck.t.Add(5 * time.Minute)
	svc.PollPending(context.Background())
	got, _ = st.GetInvitation(context.Background(), inv.ID)
	if got.Status != domain.StatusActive {
		t.Fatalf("polling harus mengaktifkan, status %s", got.Status)
	}
}

func TestUpgradePaysDifferenceAndKeepsFirstPaidDate(t *testing.T) {
	svc, fk, st, ck, inv := setup(t)
	o := checkout(t, svc, inv, domain.PkgEsensial, "")
	fk.SetStatus(o.GatewayRef, 1)
	first := ck.t
	if _, err := svc.Verify(context.Background(), o.ReferenceID, ""); err != nil {
		t.Fatal(err)
	}
	ck.t = ck.t.AddDate(0, 1, 0)
	up := checkout(t, svc, inv, domain.PkgSignature, "")
	if up.Kind != "upgrade" || up.Amount != 249000-129000 {
		t.Fatalf("upgrade harus bayar selisih 120000: %+v", up)
	}
	fk.SetStatus(up.GatewayRef, 1)
	if _, err := svc.Verify(context.Background(), up.ReferenceID, ""); err != nil {
		t.Fatal(err)
	}
	got, _ := st.GetInvitation(context.Background(), inv.ID)
	if got.Package != domain.PkgSignature || !got.ExpiresAt.Equal(first.AddDate(0, 12, 0)) {
		t.Fatalf("masa aktif harus 12 bulan dari bayar pertama: %v", got.ExpiresAt)
	}
	if _, err := svc.Checkout(context.Background(), CheckoutInput{InvitationID: inv.ID, Package: domain.PkgEsensial}); !errors.Is(err, domain.ErrNotUpgrade) {
		t.Fatalf("downgrade harus ditolak: %v", err)
	}
}

func TestPromoPercentNominalAndQuota(t *testing.T) {
	svc, fk, st, _, inv := setup(t)
	ctx := context.Background()
	_ = st.UpsertPromo(ctx, &domain.PromoCode{Code: "PAMERAN10", Kind: "percent", Value: 10, Quota: domain.IntPtr(1), Active: true})
	_ = st.UpsertPromo(ctx, &domain.PromoCode{Code: "HEMAT50", Kind: "nominal", Value: 50000, Quota: domain.IntPtr(5), Active: true})
	o := checkout(t, svc, inv, domain.PkgSignature, "pameran10")
	if o.Discount != 24900 {
		t.Fatalf("diskon 10%% = 24900, dapat %d", o.Discount)
	}
	fk.SetStatus(o.GatewayRef, 1)
	if _, err := svc.Verify(ctx, o.ReferenceID, ""); err != nil {
		t.Fatal(err)
	}
	p, _ := st.GetPromo(ctx, "PAMERAN10")
	if p.Used != 1 {
		t.Fatal("kuota promo harus terpakai saat lunas")
	}
	inv2 := &domain.Invitation{Slug: "b", Theme: "botanikal", Content: []byte(`{}`), Status: domain.StatusDraft, Package: domain.PkgCoba}
	_ = st.CreateInvitation(ctx, inv2)
	if _, err := svc.Checkout(ctx, CheckoutInput{InvitationID: inv2.ID, Package: domain.PkgSignature, PromoCode: "PAMERAN10"}); !errors.Is(err, domain.ErrPromoInvalid) {
		t.Fatalf("kuota habis harus ditolak: %v", err)
	}
	o2, err := svc.Checkout(ctx, CheckoutInput{InvitationID: inv2.ID, Package: domain.PkgEsensial, PromoCode: "HEMAT50"})
	if err != nil || o2.Discount != 50000 {
		t.Fatalf("nominal 50000: %v %+v", err, o2)
	}
}

func TestLifecycleRemindExpirePurge(t *testing.T) {
	svc, fk, st, ck, inv := setup(t)
	ctx := context.Background()
	o := checkout(t, svc, inv, domain.PkgEsensial, "")
	fk.SetStatus(o.GatewayRef, 1)
	_, _ = svc.Verify(ctx, o.ReferenceID, "")
	got, _ := st.GetInvitation(ctx, inv.ID)
	exp := *got.ExpiresAt

	ck.t = exp.Add(-14*24*time.Hour + time.Hour)
	if r, _, _ := svc.Lifecycle(ctx); r != 1 {
		t.Fatal("pengingat H-14")
	}
	ck.t = exp.Add(time.Minute)
	if _, e, _ := svc.Lifecycle(ctx); e != 1 {
		t.Fatal("harus expired")
	}
	got, _ = st.GetInvitation(ctx, inv.ID)
	if got.Status != domain.StatusExpired {
		t.Fatal(got.Status)
	}
	ck.t = exp.Add(91 * 24 * time.Hour)
	if _, _, p := svc.Lifecycle(ctx); p != 1 {
		t.Fatal("data harus dihapus setelah 90 hari")
	}
	if d := svc.Media.(*recMedia).deleted; len(d) != 1 {
		t.Fatal("aset Cloudinary harus ikut dihapus")
	}
	got, _ = st.GetInvitation(ctx, inv.ID)
	if got.Status != domain.StatusArchived {
		t.Fatal(got.Status)
	}
}

func TestExtendFromExpired(t *testing.T) {
	svc, fk, st, ck, inv := setup(t)
	ctx := context.Background()
	o := checkout(t, svc, inv, domain.PkgEsensial, "")
	fk.SetStatus(o.GatewayRef, 1)
	_, _ = svc.Verify(ctx, o.ReferenceID, "")
	got, _ := st.GetInvitation(ctx, inv.ID)
	ck.t = got.ExpiresAt.Add(time.Hour)
	svc.Lifecycle(ctx)
	ext, err := svc.Checkout(ctx, CheckoutInput{InvitationID: inv.ID, Kind: "extend"})
	if err != nil || ext.Amount != domain.ExtendPrice {
		t.Fatalf("perpanjang Rp49.000: %v %+v", err, ext)
	}
	fk.SetStatus(ext.GatewayRef, 1)
	if _, err := svc.Verify(ctx, ext.ReferenceID, ""); err != nil {
		t.Fatal(err)
	}
	got, _ = st.GetInvitation(ctx, inv.ID)
	if got.Status != domain.StatusActive || got.ExpiresAt.Before(ck.t.AddDate(0, 5, 27)) {
		t.Fatalf("perpanjang harus active +6 bulan: %s %v", got.Status, got.ExpiresAt)
	}
}

func TestRefundRules(t *testing.T) {
	svc, fk, st, ck, inv := setup(t)
	ctx := context.Background()
	o := checkout(t, svc, inv, domain.PkgSignature, "")
	fk.SetStatus(o.GatewayRef, 1)
	_, _ = svc.Verify(ctx, o.ReferenceID, "")
	for i := 0; i < 21; i++ {
		g := &domain.Guest{InvitationID: inv.ID, Name: "T", Token: strings.Repeat("x", i+1), PaxQuota: 2}
		_ = st.CreateGuest(ctx, g)
		_ = st.MarkGuestOpened(ctx, g.ID)
	}
	if _, err := svc.Refund(ctx, o.ReferenceID, "admin", false); !errors.Is(err, ErrRefundDenied) {
		t.Fatalf("21 tamu sudah membuka, refund harus ditolak: %v", err)
	}
	ck.t = ck.t.Add(time.Hour)
	r, err := svc.Refund(ctx, o.ReferenceID, "admin", true)
	if err != nil || r.Status != domain.OrderRefunded {
		t.Fatalf("refund paksa admin: %v", err)
	}
	got, _ := st.GetInvitation(ctx, inv.ID)
	if got.Status != domain.StatusDraft {
		t.Fatal("undangan kembali draft setelah refund")
	}
}

func TestParseCallbackForm(t *testing.T) {
	r := httptest.NewRequest("POST", "/", strings.NewReader("trx_id=4719&sid=abc&reference_id=TDG-1&status=berhasil&status_code=1&amount=249000"))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	cb, raw, err := ParseCallback(r)
	if err != nil || cb.TrxID != "4719" || cb.ReferenceID != "TDG-1" || cb.StatusCode != "1" || len(raw) == 0 {
		t.Fatalf("%v %+v", err, cb)
	}
	r = httptest.NewRequest("POST", "/", strings.NewReader(`{"trx_id":4719,"reference_id":"TDG-1","status_code":1}`))
	r.Header.Set("Content-Type", "application/json")
	cb, _, err = ParseCallback(r)
	if err != nil || cb.TrxID != "4719" || cb.StatusCode != "1" {
		t.Fatalf("json: %v %+v", err, cb)
	}
}

func TestCheckoutRejectsContentOverLimit(t *testing.T) {
	svc, _, st, _, inv := setup(t)
	ctx := context.Background()
	photos := `{"gallery":[{},{},{},{},{},{}]}` // 6 foto, batas Essentials 5
	_, _ = st.UpdateInvitation(ctx, inv.ID, func(i *domain.Invitation) error { i.Content = []byte(photos); return nil })
	if _, err := svc.Checkout(ctx, CheckoutInput{InvitationID: inv.ID, Package: domain.PkgEsensial}); !errors.Is(err, invitation.ErrFeature) {
		t.Fatalf("harus ditolak: %v", err)
	}
	checkout(t, svc, inv, domain.PkgSignature, "") // batas signature 10
}

func TestExpiryFollowsEventDate(t *testing.T) {
	paid := time.Date(2026, 1, 10, 0, 0, 0, 0, time.UTC)
	at := func(start string) time.Time {
		return *domain.ExpiresAt(domain.PkgEsensial, paid, []byte(`{"events":[{"start":"`+start+`"}]}`))
	}
	for start, want := range map[string]time.Time{
		"2026-05-01T08:00:00Z": time.Date(2026, 8, 1, 8, 0, 0, 0, time.UTC), // 3 bulan setelah acara
		"2025-01-01T08:00:00Z": paid.AddDate(0, 3, 0),                       // acara lewat: minimal 3 bulan
		"2028-01-01T08:00:00Z": paid.AddDate(1, 0, 0),                       // maksimal 12 bulan
		"rusak":                paid.AddDate(1, 0, 0),
	} {
		if got := at(start); !got.Equal(want) {
			t.Fatalf("%s: %v, mau %v", start, got, want)
		}
	}
}

func TestHematQuotaAndStrictLink(t *testing.T) {
	svc, fk, st, _, inv := setup(t)
	ctx := context.Background()
	o := checkout(t, svc, inv, domain.PkgHemat, "")
	if o.Amount != 75000 || o.Package != domain.PkgHemat {
		t.Fatalf("hemat 75000: %+v", o)
	}
	fk.SetStatus(o.GatewayRef, 1)
	if _, err := svc.Verify(ctx, o.ReferenceID, ""); err != nil {
		t.Fatal(err)
	}
	got, _ := st.GetInvitation(ctx, inv.ID)
	is := &invitation.Service{Store: st, PhoneKey: make([]byte, 32)}
	if !invitation.Locked(got) {
		t.Fatal("hemat wajib link bernama")
	}
	for n := 0; n < 100; n++ {
		if _, err := is.AddGuest(ctx, got, "Tamu", "", "", 1); err != nil {
			t.Fatal(n, err)
		}
	}
	if _, err := is.AddGuest(ctx, got, "Lebih", "", "", 1); !errors.Is(err, invitation.ErrFeature) {
		t.Fatalf("tamu ke-101 harus ditolak: %v", err)
	}
}

func TestArchivedInvitationCannotCheckout(t *testing.T) {
	svc, _, st, _, inv := setup(t)
	if _, err := st.UpdateInvitation(context.Background(), inv.ID, func(i *domain.Invitation) error {
		i.Status = domain.StatusArchived
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Checkout(context.Background(), CheckoutInput{InvitationID: inv.ID, Package: domain.PkgSignature}); !errors.Is(err, ErrArchived) {
		t.Fatalf("undangan diarsipkan harus ditolak dengan ErrArchived, dapat: %v", err)
	}
}

func TestPaidOrderForClosedInvitationIsRecordedNotActivated(t *testing.T) {
	svc, _, st, _, inv := setup(t)
	o := checkout(t, svc, inv, domain.PkgSignature, "")
	// Tagihan sudah dibuat, lalu undangan diarsipkan sebelum pembayaran masuk.
	if _, err := st.UpdateInvitation(context.Background(), inv.ID, func(i *domain.Invitation) error {
		i.Status = domain.StatusArchived
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	got, err := svc.markPaid(context.Background(), o.ReferenceID, "TRX-1", svc.Now())
	if !errors.Is(err, ErrPaidButClosed) {
		t.Fatalf("harus ErrPaidButClosed, dapat: %v", err)
	}
	if got == nil || got.Status != domain.OrderPaid {
		t.Fatalf("order harus tercatat lunas, dapat: %+v", got)
	}
	inv2, _ := st.GetInvitation(context.Background(), inv.ID)
	if inv2.Status != domain.StatusArchived {
		t.Fatalf("undangan diarsipkan tidak boleh berubah, status %s", inv2.Status)
	}
}

func TestCheckoutReusesPendingBill(t *testing.T) {
	svc, _, _, _, inv := setup(t)
	o1 := checkout(t, svc, inv, domain.PkgSignature, "")
	o2 := checkout(t, svc, inv, domain.PkgSignature, "")
	if o1.ReferenceID != o2.ReferenceID {
		t.Fatalf("tagihan pending harus dipakai ulang: %s vs %s", o1.ReferenceID, o2.ReferenceID)
	}
	o3 := checkout(t, svc, inv, domain.PkgEsensial, "")
	if o3.ReferenceID == o1.ReferenceID {
		t.Fatal("paket berbeda harus membuat tagihan baru")
	}
}

func TestCheckoutDoesNotReuseExpiredBill(t *testing.T) {
	svc, _, _, ck, inv := setup(t)
	o1 := checkout(t, svc, inv, domain.PkgSignature, "")
	ck.t = ck.t.Add(25 * time.Hour)
	o2 := checkout(t, svc, inv, domain.PkgSignature, "")
	if o1.ReferenceID == o2.ReferenceID {
		t.Fatal("tagihan kedaluwarsa tidak boleh dipakai ulang")
	}
}

func TestCancelOrderReturnsDraftAndBlocksPaid(t *testing.T) {
	svc, _, st, _, inv := setup(t)
	o := checkout(t, svc, inv, domain.PkgSignature, "")
	got, err := svc.CancelOrder(context.Background(), o.ReferenceID, "tes")
	if err != nil || got.Status != domain.OrderExpired {
		t.Fatalf("batal: %v %+v", err, got)
	}
	i, _ := st.GetInvitation(context.Background(), inv.ID)
	if i.Status != domain.StatusDraft {
		t.Fatalf("undangan harus kembali draft, dapat %s", i.Status)
	}
	if _, err := svc.CancelOrder(context.Background(), o.ReferenceID, "tes"); !errors.Is(err, ErrOrderClosed) {
		t.Fatalf("batal dua kali harus ErrOrderClosed: %v", err)
	}
}

func TestManualPayActivatesInvitation(t *testing.T) {
	svc, _, st, _, inv := setup(t)
	o := checkout(t, svc, inv, domain.PkgSignature, "")
	if _, err := svc.ManualPay(context.Background(), o.ReferenceID, "super@tes"); err != nil {
		t.Fatal(err)
	}
	got, _ := st.GetInvitation(context.Background(), inv.ID)
	if got.Status != domain.StatusActive {
		t.Fatalf("bayar manual harus mengaktifkan undangan, dapat %s", got.Status)
	}
	if _, err := svc.ManualPay(context.Background(), o.ReferenceID, "super@tes"); !errors.Is(err, ErrOrderClosed) {
		t.Fatalf("bayar manual dua kali harus ditolak: %v", err)
	}
}

func TestGatewayFailureCancelsOrderAndReturnsErrGateway(t *testing.T) {
	svc, fk, st, _, inv := setup(t)
	fk.FailCreate = errors.New("ipaymu 500")
	_, err := svc.Checkout(context.Background(), CheckoutInput{InvitationID: inv.ID, Package: domain.PkgSignature})
	if !errors.Is(err, ErrGateway) {
		t.Fatalf("harus ErrGateway: %v", err)
	}
	pend, _ := st.ListOrders(context.Background(), domain.OrderPending)
	if len(pend) != 0 {
		t.Fatalf("tidak boleh ada tagihan pending menggantung: %d", len(pend))
	}
	got, _ := st.GetInvitation(context.Background(), inv.ID)
	if got.Status != domain.StatusDraft {
		t.Fatalf("undangan harus kembali draft, dapat %s", got.Status)
	}
	fk.FailCreate = nil
	if _, err := svc.Checkout(context.Background(), CheckoutInput{InvitationID: inv.ID, Package: domain.PkgSignature}); err != nil {
		t.Fatalf("coba lagi harus berhasil: %v", err)
	}
}

func TestLatePaymentOnClosedOrDeletedOrderGoesToRefundQueue(t *testing.T) {
	svc, fk, st, _, inv := setup(t)
	o := checkout(t, svc, inv, domain.PkgSignature, "")
	if _, err := svc.CancelOrder(context.Background(), o.ReferenceID, "tes"); err != nil {
		t.Fatal(err)
	}
	fk.SetStatus(o.GatewayRef, 1) // pelanggan tetap membayar di iPaymu
	cb := &Callback{TrxID: o.GatewayRef, ReferenceID: o.ReferenceID, Status: "berhasil", StatusCode: "1", Amount: "249000"}
	if err := svc.HandleCallback(context.Background(), cb, []byte(`{}`)); err != nil {
		t.Fatal(err)
	}
	logs, _ := st.ListAudit(context.Background(), 50)
	n := 0
	for _, l := range logs {
		if l.Action == "order.paid_invitation_closed" && l.Target == o.ReferenceID {
			n++
		}
	}
	if n != 1 {
		t.Fatalf("harus masuk antrean refund tepat sekali, dapat %d", n)
	}
	got, _ := st.GetInvitation(context.Background(), inv.ID)
	if got.Status == domain.StatusActive {
		t.Fatal("pembayaran terlambat tidak boleh mengaktifkan undangan")
	}
}

func TestIPaymuCreateRedirectDoesNotEscapeAmpersand(t *testing.T) {
	var gotSig string
	var gotBody []byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotSig = r.Header.Get("signature")
		gotBody, _ = io.ReadAll(r.Body)
		io.WriteString(w, `{"Status":200,"Message":"success","Data":{"SessionID":"S1","Url":"https://pay.example/x"}}`)
	}))
	defer srv.Close()
	c := NewIPaymu("VA1", "KEY1", true)
	c.BaseURL = srv.URL
	_, err := c.CreateRedirect(context.Background(), RedirectRequest{ReferenceID: "TDG-1", Product: "Lirasa Signature (new)", Amount: 249000,
		BuyerName: "Raka & Sekar <3>", BuyerEmail: "a@b.id", ReturnURL: "http://x?a=1&b=2"})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(gotBody), `\u0026`) || strings.Contains(string(gotBody), `\u003c`) || !strings.Contains(string(gotBody), "Raka & Sekar <3>") {
		t.Fatalf("body tidak boleh meng-escape karakter HTML: %s", gotBody)
	}
	if gotBody[len(gotBody)-1] == '\n' {
		t.Fatal("body tidak boleh diakhiri newline")
	}
	if gotSig != Sign("POST", "VA1", gotBody, "KEY1") {
		t.Fatal("tanda tangan harus dihitung dari byte yang sama dengan yang dikirim")
	}
}

func TestIPaymuCreateRedirectBodyShapeAndWIBTimestamp(t *testing.T) {
	var gotBody []byte
	var gotTS string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotBody, _ = io.ReadAll(r.Body)
		gotTS = r.Header.Get("timestamp")
		io.WriteString(w, `{"Status":200,"Message":"success","Data":{"SessionID":"S1","Url":"https://pay.example/x"}}`)
	}))
	defer srv.Close()
	c := NewIPaymu("VA1", "KEY1", true)
	c.BaseURL = srv.URL
	c.Now = func() time.Time { return time.Date(2026, 12, 2, 15, 30, 0, 0, time.UTC) }
	if _, err := c.CreateRedirect(context.Background(), RedirectRequest{ReferenceID: "TDG-1", Product: "P", Amount: 249000, BuyerName: "A", BuyerEmail: "a@b.id", ExpiredHours: 24}); err != nil {
		t.Fatal(err)
	}
	if gotTS != "20261202223000" {
		t.Fatalf("timestamp harus WIB (UTC+7), dapat %s", gotTS)
	}
	want := `{"product":["P"],"qty":[1],"price":[249000],"returnUrl":"","cancelUrl":"","notifyUrl":"","referenceId":"TDG-1","buyerName":"A","buyerEmail":"a@b.id","expired":24,"expiredType":"hours"}`
	if string(gotBody) != want {
		t.Fatalf("bentuk body berubah:\n got %s\nwant %s", gotBody, want)
	}
}

func TestIPaymuFindByReferenceUsesHistory(t *testing.T) {
	var gotPath, gotSig string
	var gotBody []byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath, gotSig = r.URL.Path, r.Header.Get("signature")
		gotBody, _ = io.ReadAll(r.Body)
		io.WriteString(w, `{"Status":200,"Message":"success","Data":{"Transaction":[{"TransactionId":111,"ReferenceId":"TDG-LAIN"},{"TransactionId":4719,"ReferenceId":"TDG-1"}],"Total_Page":1}}`)
	}))
	defer srv.Close()
	c := NewIPaymu("VA1", "KEY1", true)
	c.BaseURL = srv.URL
	id, err := c.FindByReference(context.Background(), "TDG-1", time.Now().Add(-time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if gotPath != "/api/v2/history" || gotSig != Sign("POST", "VA1", gotBody, "KEY1") {
		t.Fatalf("permintaan riwayat salah: %s", gotPath)
	}
	if id != "4719" {
		t.Fatalf("ID transaksi salah: %q", id)
	}
	if id, _ := c.FindByReference(context.Background(), "TDG-BELUM", time.Now()); id != "" {
		t.Fatalf("referensi tanpa transaksi harus kosong, dapat %q", id)
	}
}

func TestPromoPreviewUpgradeAndPerUserLimit(t *testing.T) {
	svc, fk, st, _, inv := setup(t)
	ctx := context.Background()
	inv.UserID = "u1"
	_ = st.UpsertPromo(ctx, &domain.PromoCode{Code: "SEPULUH", Kind: "percent", Value: 10, Active: true, PerUserLimit: domain.IntPtr(1)})
	price, d, err := svc.PromoPreview(ctx, inv.ID, "u1", domain.PkgEsensial, "", "sepuluh")
	if err != nil || price != 129000 || d != 12900 {
		t.Fatalf("baru: %d %d %v", price, d, err)
	}
	o, err := svc.Checkout(ctx, CheckoutInput{InvitationID: inv.ID, UserID: "u1", Package: domain.PkgEsensial, PromoCode: "SEPULUH"})
	if err != nil {
		t.Fatal(err)
	}
	fk.SetStatus(o.GatewayRef, 1)
	if _, err := svc.Verify(ctx, o.ReferenceID, ""); err != nil {
		t.Fatal(err)
	}
	// Undangan kini aktif di Esensial: pratinjau upgrade ke Signature memakai selisih harga.
	price, d, err = svc.PromoPreview(ctx, inv.ID, "u2", domain.PkgSignature, "", "SEPULUH")
	if err != nil || price != 120000 || d != 12000 {
		t.Fatalf("upgrade: %d %d %v", price, d, err)
	}
	if _, _, err := svc.PromoPreview(ctx, inv.ID, "u1", domain.PkgSignature, "", "SEPULUH"); !errors.Is(err, domain.ErrPromoInvalid) {
		t.Fatalf("batas per akun harus menolak: %v", err)
	}
}

// Kasus produksi: tagihan 75.000, pembeli membayar 76.350 (biaya admin), Fee total 1.725.
func TestBuyerFeePaid(t *testing.T) {
	svc, fk, st, _, inv := setup(t)
	o := checkout(t, svc, inv, domain.PkgHemat, "")
	fk.SetStatus(o.GatewayRef, 1)
	fk.AmountOverride[o.GatewayRef] = 76350
	fk.FeeOverride[o.GatewayRef] = 1725
	got, err := svc.Verify(context.Background(), o.ReferenceID, o.GatewayRef)
	if err != nil || got.Status != domain.OrderPaid {
		t.Fatalf("harus lunas: %v %+v", err, got)
	}
	if inv2, _ := st.GetInvitation(context.Background(), inv.ID); inv2.Status != domain.StatusActive {
		t.Fatal("undangan harus aktif")
	}
}

func TestCoversSubTotal(t *testing.T) {
	if (&Transaction{Amount: 76350, Fee: 1725, SubTotal: 70000}).Covers(75000) {
		t.Fatal("SubTotal yang berbeda dari tagihan harus ditolak")
	}
	if !(&Transaction{Amount: 76350, Fee: 1725, SubTotal: 75000}).Covers(75000) {
		t.Fatal("SubTotal sama dengan tagihan harus diterima")
	}
	if !(&Transaction{Amount: 75000}).Covers(75000) {
		t.Fatal("biaya ditanggung penjual (Amount = tagihan) harus diterima")
	}
}
