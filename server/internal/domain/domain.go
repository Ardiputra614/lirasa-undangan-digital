// Package domain berisi aturan bisnis Tandang yang tidak bergantung pada HTTP atau database:
// paket & harga (PRD 4.1), siklus status undangan (PRD 4.3), dan aturan RSVP.
package domain

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

// ---------- Paket & harga (PRD 4.1) ----------

type Package string

const (
	PkgCoba      Package = "coba"
	PkgHemat     Package = "hemat"
	PkgEsensial  Package = "esensial"
	PkgSignature Package = "signature"
	PkgAtelier   Package = "atelier"
	PkgAcara     Package = "acara"  // khitanan, aqiqah, ulang tahun, syukuran
	PkgKantor    Package = "kantor" // acara kantor/komunitas
)

type PackageSpec struct {
	Code          Package `json:"code"`
	Name          string  `json:"name"`
	Price         int     `json:"price"`
	StrikePrice   int     `json:"strike_price,omitempty"`
	ActiveMonths  int     `json:"active_months"` // batas paling lama sejak bayar; 0 = selamanya
	Gallery       int     `json:"gallery"`
	GiftAccounts  int     `json:"gift_accounts"` // -1 = tanpa batas
	Sessions      int     `json:"sessions"`      // -1 = tanpa batas
	PersonalLinks bool    `json:"personal_links"`
	GuestQuota    int     `json:"guest_quota"` // link bernama; 0 = tanpa batas
	StrictLink    bool    `json:"strict_link"` // isi hanya terbuka lewat link bernama
	CSVImport     bool    `json:"csv_import"`
	CoEditors     int     `json:"co_editors"`
	Rank          int     `json:"rank"`
}

// Packages: yang dijual hanya hemat, esensial, signature; sisanya disimpan untuk data lama.
var Packages = map[Package]PackageSpec{
	PkgCoba:      {Code: PkgCoba, Name: "Coba", Price: 0, Gallery: 3, Rank: 0},
	PkgHemat:     {Code: PkgHemat, Name: "Hemat", Price: 75000, ActiveMonths: 12, Gallery: 3, GiftAccounts: 3, Sessions: 2, PersonalLinks: true, GuestQuota: 100, StrictLink: true, Rank: 1},
	PkgEsensial:  {Code: PkgEsensial, Name: "Esensial", Price: 129000, ActiveMonths: 12, Gallery: 5, GiftAccounts: 3, Sessions: 2, PersonalLinks: true, CSVImport: true, GuestQuota: 300, Rank: 2},
	PkgSignature: {Code: PkgSignature, Name: "Signature", Price: 249000, ActiveMonths: 12, Gallery: 10, GiftAccounts: 3, Sessions: 3, PersonalLinks: true, CSVImport: true, CoEditors: 1, Rank: 3},
	PkgAtelier:   {Code: PkgAtelier, Name: "Atelier", Price: 549000, StrikePrice: 699000, ActiveMonths: 0, Gallery: 80, GiftAccounts: -1, Sessions: -1, PersonalLinks: true, CSVImport: true, CoEditors: 3, Rank: 4},
	PkgAcara:     {Code: PkgAcara, Name: "Acara keluarga", Price: 79000, ActiveMonths: 12, Gallery: 30, GiftAccounts: 1, Sessions: 3, PersonalLinks: true, CSVImport: true, Rank: 2},
	PkgKantor:    {Code: PkgKantor, Name: "Acara kantor", Price: 349000, ActiveMonths: 12, Gallery: 30, GiftAccounts: 0, Sessions: -1, PersonalLinks: true, CSVImport: true, Rank: 2},
}

const (
	ExtendPrice        = 49000 // perpanjang 6 bulan
	ExtendMonths       = 6
	OrderTTL           = 24 * time.Hour
	PreviewTTL         = 3 * 24 * time.Hour
	DataRetentionAfter = 90 * 24 * time.Hour
	RefundWindow       = 7 * 24 * time.Hour
	RefundMaxOpens     = 20
)

func (p Package) Valid() bool { _, ok := Packages[p]; return ok }

// ActiveAfterEvent: undangan tetap aktif sekian bulan setelah acara terakhir.
const ActiveAfterEvent = 3

// ExpiresAt: 3 bulan setelah acara terakhir, paling cepat 3 bulan dan paling lama ActiveMonths
// setelah pembayaran pertama. Tanpa tanggal acara yang terbaca dipakai batas paling lama.
// Mengembalikan nil untuk paket "arsip selamanya".
func ExpiresAt(p Package, firstPaid time.Time, content json.RawMessage) *time.Time {
	spec := Packages[p]
	if spec.ActiveMonths == 0 {
		return nil
	}
	latest := firstPaid.AddDate(0, spec.ActiveMonths, 0)
	var c struct {
		Events []struct {
			Start string `json:"start"`
		} `json:"events"`
	}
	_ = json.Unmarshal(content, &c)
	var last time.Time
	for _, e := range c.Events {
		if t, err := time.Parse(time.RFC3339, e.Start); err == nil && t.After(last) {
			last = t
		}
	}
	if last.IsZero() {
		return &latest
	}
	t := last.AddDate(0, ActiveAfterEvent, 0)
	if earliest := firstPaid.AddDate(0, ActiveAfterEvent, 0); t.Before(earliest) {
		t = earliest
	}
	if t.After(latest) {
		t = latest
	}
	return &t
}

// Extend memundurkan masa aktif, tidak pernah memajukannya (menjaga perpanjangan berbayar).
func (i *Invitation) Extend(t *time.Time) {
	if t == nil || i.ExpiresAt == nil || t.After(*i.ExpiresAt) {
		i.ExpiresAt = t
	}
}

// ---------- Status undangan (PRD 4.3) ----------

type Status string

const (
	StatusDraft          Status = "draft"
	StatusPendingPayment Status = "pending_payment"
	StatusActive         Status = "active"
	StatusExpired        Status = "expired"
	StatusArchived       Status = "archived"
)

var ErrInvalidTransition = errors.New("transisi status tidak diizinkan")

type Trigger string

const (
	TrCheckout        Trigger = "checkout"
	TrPaymentVerified Trigger = "payment_verified"
	TrBillExpired     Trigger = "bill_expired"
	TrTermEnded       Trigger = "term_ended"
	TrUpgradePaid     Trigger = "upgrade_paid"
	TrExtendPaid      Trigger = "extend_paid"
	TrPurge           Trigger = "purge"
)

var transitions = map[Status]map[Trigger]Status{
	StatusDraft:          {TrCheckout: StatusPendingPayment},
	StatusPendingPayment: {TrPaymentVerified: StatusActive, TrBillExpired: StatusDraft, TrCheckout: StatusPendingPayment},
	StatusActive:         {TrUpgradePaid: StatusActive, TrExtendPaid: StatusActive, TrTermEnded: StatusExpired, TrCheckout: StatusActive},
	StatusExpired:        {TrExtendPaid: StatusActive, TrPurge: StatusArchived},
}

// Next mengembalikan status berikutnya atau ErrInvalidTransition.
// Satu-satunya jalan menuju "active" dari pending adalah TrPaymentVerified, yang hanya dipicu
// oleh callback iPaymu yang sudah dicek ulang lewat API cek transaksi.
func Next(cur Status, t Trigger) (Status, error) {
	if n, ok := transitions[cur][t]; ok {
		return n, nil
	}
	return cur, fmt.Errorf("%w: %s --%s-->", ErrInvalidTransition, cur, t)
}

// ---------- Entitas ----------

type Invitation struct {
	ID          string          `json:"id"`
	UserID      string          `json:"user_id,omitempty"`
	Slug        string          `json:"slug"`
	Theme       string          `json:"theme"`
	Palette     string          `json:"palette"`
	Status      Status          `json:"status"`
	Package     Package         `json:"package"`
	Content     json.RawMessage `json:"content"`
	Settings    Settings        `json:"settings"`
	Indexable   bool            `json:"indexable"`
	FirstPaidAt *time.Time      `json:"first_paid_at,omitempty"`
	ExpiresAt   *time.Time      `json:"expires_at,omitempty"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`
	// DraftKey mengizinkan edit draft sebelum login (US-01). Dikosongkan saat draft diklaim akun.
	DraftKey string `json:"-"`
}

type Settings struct {
	Music         string   `json:"music,omitempty"`
	ShowBranding  bool     `json:"show_branding"`
	Password      string   `json:"-"`
	RSVPDeadline  string   `json:"rsvp_deadline,omitempty"`
	WATemplate    string   `json:"wa_template,omitempty"`
	SectionsOrder []string `json:"sections_order,omitempty"`
}

// Watermark: draft dan pending masih preview.
func (i *Invitation) IsPreview() bool {
	return i.Status == StatusDraft || i.Status == StatusPendingPayment
}

// PreviewExpired: link preview gratis hanya aktif 3 hari.
func (i *Invitation) PreviewExpired(now time.Time) bool {
	return i.IsPreview() && now.Sub(i.CreatedAt) > PreviewTTL
}

type Guest struct {
	ID           string     `json:"id"`
	InvitationID string     `json:"invitation_id"`
	Name         string     `json:"name"`
	Phone        string     `json:"phone,omitempty"`
	Group        string     `json:"group,omitempty"`
	PaxQuota     int        `json:"pax_quota"`
	Token        string     `json:"token"`
	OpenedAt     *time.Time `json:"opened_at,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
}

type RSVPStatus string

const (
	RSVPHadir RSVPStatus = "hadir"
	RSVPTidak RSVPStatus = "tidak"
	RSVPRagu  RSVPStatus = "ragu"
)

type RSVP struct {
	ID           string     `json:"id"`
	InvitationID string     `json:"invitation_id"`
	GuestID      string     `json:"guest_id,omitempty"`
	Name         string     `json:"name"`
	Status       RSVPStatus `json:"status"`
	Pax          int        `json:"pax"`
	Message      string     `json:"message,omitempty"`
	IPHash       string     `json:"-"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

var (
	ErrRSVPStatus = errors.New("status kehadiran tidak dikenal")
	ErrPaxQuota   = errors.New("jumlah orang melebihi kuota")
	ErrNameEmpty  = errors.New("nama wajib diisi")
	ErrTooLong    = errors.New("ucapan terlalu panjang")
)

const DefaultPaxQuota = 2
const MaxMessageLen = 500

// NormalizeRSVP memvalidasi input RSVP. quota=0 berarti tamu umum (pakai default).
func NormalizeRSVP(r *RSVP, quota int) error {
	switch r.Status {
	case RSVPHadir, RSVPTidak, RSVPRagu:
	default:
		return ErrRSVPStatus
	}
	if quota <= 0 {
		quota = DefaultPaxQuota
	}
	if r.Status == RSVPTidak {
		r.Pax = 0
	} else {
		if r.Pax < 1 {
			r.Pax = 1
		}
		if r.Pax > quota {
			return ErrPaxQuota
		}
	}
	if len([]rune(r.Message)) > MaxMessageLen {
		return ErrTooLong
	}
	if r.Name == "" {
		return ErrNameEmpty
	}
	return nil
}

type Wish struct {
	ID           string    `json:"id"`
	InvitationID string    `json:"invitation_id"`
	GuestID      string    `json:"guest_id,omitempty"`
	Name         string    `json:"name"`
	Message      string    `json:"message"`
	Hidden       bool      `json:"is_hidden"`
	IPHash       string    `json:"-"`
	CreatedAt    time.Time `json:"created_at"`
}

type OrderStatus string

const (
	OrderPending  OrderStatus = "pending"
	OrderPaid     OrderStatus = "paid"
	OrderExpired  OrderStatus = "expired"
	OrderFailed   OrderStatus = "failed"
	OrderRefunded OrderStatus = "refunded"
)

type Order struct {
	ID           string      `json:"id"`
	ReferenceID  string      `json:"reference_id"`
	InvitationID string      `json:"invitation_id"`
	UserID       string      `json:"user_id,omitempty"`
	Package      Package     `json:"package"`
	Kind         string      `json:"kind"` // new | upgrade | extend
	Amount       int         `json:"amount"`
	Discount     int         `json:"discount"`
	PromoCode    string      `json:"promo_code,omitempty"`
	Status       OrderStatus `json:"status"`
	Gateway      string      `json:"gateway,omitempty"` // ipaymu | midtrans | tripay | midtrans_card (kartu internasional); kosong (order lama) = ipaymu
	GatewayRef   string      `json:"gateway_ref,omitempty"`
	PaymentURL   string      `json:"payment_url,omitempty"`
	PaidAt       *time.Time  `json:"paid_at,omitempty"`
	ExpiresAt    time.Time   `json:"expires_at"`
	RefundedAt   *time.Time  `json:"refunded_at,omitempty"`
	CreatedAt    time.Time   `json:"created_at"`
}

type PromoCode struct {
	Code         string     `json:"code"`
	Description  string     `json:"description"`
	Kind         string     `json:"kind"` // percent | nominal
	Value        int        `json:"value"`
	MaxDiscount  *int       `json:"max_discount"`   // batas potongan untuk jenis persen; nil = tanpa batas
	MinAmount    int        `json:"min_amount"`     // minimal harga (sebelum diskon) agar kode berlaku
	Quota        *int       `json:"quota"`          // total pemakaian; nil = tanpa batas
	Used         int        `json:"used"`
	PerUserLimit *int       `json:"per_user_limit"` // pemakaian per pengguna; nil = tanpa batas
	Packages     []Package  `json:"packages"`       // paket yang boleh; kosong = semua paket
	Active       bool       `json:"active"`
	ValidFrom    *time.Time `json:"valid_from,omitempty"`
	ValidUntil   *time.Time `json:"valid_until,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
}

var ErrPromoInvalid = errors.New("kode promo tidak berlaku")

// Exhausted: kuota total sudah habis.
func (p *PromoCode) Exhausted() bool { return p.Quota != nil && p.Used >= *p.Quota }

// Discount memeriksa kode (aktif, masa berlaku, kuota, paket, minimal belanja) lalu menghitung potongan
// untuk harga yang benar-benar ditagih. Potongan tidak pernah melebihi harga.
func (p *PromoCode) Discount(price int, pkg Package, now time.Time) (int, error) {
	if p == nil {
		return 0, nil
	}
	switch {
	case !p.Active:
		return 0, fmt.Errorf("%w: kode sudah tidak aktif", ErrPromoInvalid)
	case p.ValidFrom != nil && now.Before(*p.ValidFrom):
		return 0, fmt.Errorf("%w: kode belum bisa dipakai", ErrPromoInvalid)
	case p.ValidUntil != nil && now.After(*p.ValidUntil):
		return 0, fmt.Errorf("%w: masa berlaku sudah berakhir", ErrPromoInvalid)
	case p.Exhausted():
		return 0, fmt.Errorf("%w: kuota sudah habis", ErrPromoInvalid)
	}
	if len(p.Packages) > 0 {
		ok := false
		for _, x := range p.Packages {
			ok = ok || x == pkg
		}
		if !ok {
			return 0, fmt.Errorf("%w: tidak berlaku untuk paket %s", ErrPromoInvalid, Packages[pkg].Name)
		}
	}
	if price < p.MinAmount {
		return 0, fmt.Errorf("%w: minimal belanja Rp%s", ErrPromoInvalid, Thousands(p.MinAmount))
	}
	d := 0
	switch p.Kind {
	case "percent":
		d = price * p.Value / 100
		if p.MaxDiscount != nil && d > *p.MaxDiscount {
			d = *p.MaxDiscount
		}
	case "nominal":
		d = p.Value
	default:
		return 0, ErrPromoInvalid
	}
	if d > price {
		d = price
	}
	return d, nil
}

// Thousands memformat angka dengan pemisah ribuan titik (249000 -> "249.000").
func Thousands(n int) string {
	s := fmt.Sprint(n)
	neg := strings.HasPrefix(s, "-")
	s = strings.TrimPrefix(s, "-")
	var b strings.Builder
	for i := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte('.')
		}
		b.WriteByte(s[i])
	}
	if neg {
		return "-" + b.String()
	}
	return b.String()
}

var ErrNotUpgrade = errors.New("paket tujuan harus lebih tinggi dari paket sekarang")

// Sellable: paket yang bisa dibeli. Tema bebas dipilih di paket mana pun.
func (p Package) Sellable() bool { return p == PkgHemat || p == PkgEsensial || p == PkgSignature }

// UpgradePrice: upgrade = bayar selisih (PRD 4.3 poin 4).
func UpgradePrice(from, to Package) (int, error) {
	f, t := Packages[from], Packages[to]
	if !to.Sellable() || t.Rank <= f.Rank || t.Price <= f.Price {
		return 0, ErrNotUpgrade
	}
	return t.Price - f.Price, nil
}

type PaymentEvent struct {
	ID             string          `json:"id"`
	OrderRef       string          `json:"order_ref"`
	IdempotencyKey string          `json:"idempotency_key"`
	Payload        json.RawMessage `json:"payload"`
	Verified       bool            `json:"verified"`
	Note           string          `json:"note"`
	ReceivedAt     time.Time       `json:"received_at"`
}

// Role pengguna.
const (
	RoleCustomer   = "customer"   // klien yang memesan paket undangan
	RoleReseller   = "reseller"   // WO/MUA/percetakan (v3)
	RoleAdmin      = "admin"      // operasional: order, user, moderasi
	RoleSuperadmin = "superadmin" // pemilik platform: + refund, kelola role
)

var Roles = []string{RoleCustomer, RoleReseller, RoleAdmin, RoleSuperadmin}

func IsStaff(role string) bool { return role == RoleAdmin || role == RoleSuperadmin }

type User struct {
	ID        string    `json:"id"`
	Email     string    `json:"email,omitempty"`
	Phone     string    `json:"phone,omitempty"`
	Name      string    `json:"name"`
	Role      string    `json:"role"`
	CreatedAt time.Time `json:"created_at"`
	// PasswordHash (bcrypt) tidak pernah dikirim ke klien.
	PasswordHash  string `json:"-"`
	EmailVerified bool   `json:"email_verified"`
	// SessionVersion: cookie sesi dengan versi lain ditolak. Naik saat logout dan ganti kata sandi.
	SessionVersion int `json:"-"`
}

type Media struct {
	ID           string    `json:"id"`
	InvitationID string    `json:"invitation_id"`
	PublicID     string    `json:"public_id"`
	Width        int       `json:"width"`
	Height       int       `json:"height"`
	FocalX       *float64  `json:"focal_x,omitempty"`
	FocalY       *float64  `json:"focal_y,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
}

type AuditLog struct {
	Actor     string    `json:"actor"`
	Action    string    `json:"action"`
	Target    string    `json:"target"`
	Diff      string    `json:"diff"`
	CreatedAt time.Time `json:"created_at"`
}

// ---------- Pengaturan situs global (superadmin) ----------

type SiteSettings struct {
	ID             string    `json:"id"`
	BrandName      string    `json:"brand_name"`
	BrandTagline   string    `json:"brand_tagline,omitempty"`
	ContactEmail   string    `json:"contact_email,omitempty"`
	ContactPhone   string    `json:"contact_phone,omitempty"`
	ContactAddress string    `json:"contact_address,omitempty"`
	BlogTitle      string    `json:"blog_title,omitempty"`
	BlogURL        string    `json:"blog_url,omitempty"`
	FooterText     string    `json:"footer_text,omitempty"`
	UpdatedAt      time.Time `json:"updated_at"`
	UpdatedBy      string    `json:"updated_by,omitempty"`
}

var DefaultSiteSettings = SiteSettings{
	BrandName:     "Lirasa",
	BrandTagline:  "Undangan Digital Bermakna",
	ContactEmail:  "hello@lirasa.arvepos.com",
	ContactPhone:  "",
	ContactAddress: "",
	BlogTitle:     "Blog Lirasa",
	BlogURL:       "",
	FooterText:    "© Lirasa — Undangan Digital",
}

// IntPtr: pembantu untuk kolom opsional seperti kuota promo.
func IntPtr(n int) *int { return &n }
