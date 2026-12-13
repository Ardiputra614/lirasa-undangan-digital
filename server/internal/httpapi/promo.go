package httpapi

import (
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"time"

	"undangan-lirasa/server/internal/domain"
	"undangan-lirasa/server/internal/store"
)

// checkPromo: pratinjau potongan di halaman checkout. Dihitung dengan aturan yang sama persis dengan Checkout,
// termasuk harga upgrade bila invitation_id dikirim dan undangan itu milik pengguna yang masuk.
func (a *App) checkPromo(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Code         string         `json:"code"`
		Package      domain.Package `json:"package"`
		InvitationID string         `json:"invitation_id"`
		Kind         string         `json:"kind"`
	}
	_ = readJSON(r, &in)
	if ok, _, _ := a.Limiter.Allow("promo:"+clientIP(r), 20, 10*time.Minute); !ok {
		writeErr(w, 429, "terlalu banyak percobaan")
		return
	}
	if strings.TrimSpace(in.Code) == "" {
		writeErr(w, 422, domain.ErrPromoInvalid.Error())
		return
	}
	userID, invID := "", ""
	if u := currentUser(r); u != nil {
		userID = u.ID
		if in.InvitationID != "" {
			// Undangan orang lain diabaikan: pratinjau jatuh ke harga paket penuh.
			if inv, err := a.Store.GetInvitation(r.Context(), in.InvitationID); err == nil && inv.UserID == u.ID {
				invID = inv.ID
			}
		}
	}
	price, d, err := a.Pay.PromoPreview(r.Context(), invID, userID, in.Package, in.Kind, in.Code)
	if err != nil {
		a.fail(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{"code": strings.ToUpper(strings.TrimSpace(in.Code)), "price": price, "discount": d, "total": price - d})
}

type promoStat struct {
	domain.PromoCode
	PaidOrders    int `json:"paid_orders"`
	PendingOrders int `json:"pending_orders"`
	TotalDiscount int `json:"total_discount"`
	Revenue       int `json:"revenue"`
}

func (a *App) adminPromos(w http.ResponseWriter, r *http.Request) {
	ps, err := a.Store.ListPromos(r.Context())
	if err != nil {
		a.fail(w, err)
		return
	}
	orders, _ := a.Store.ListOrders(r.Context(), "")
	byCode := map[string]*promoStat{}
	out := make([]*promoStat, 0, len(ps))
	for _, p := range ps {
		st := &promoStat{PromoCode: p}
		byCode[strings.ToUpper(p.Code)] = st
		out = append(out, st)
	}
	for _, o := range orders {
		st := byCode[strings.ToUpper(o.PromoCode)]
		if st == nil {
			continue
		}
		switch o.Status {
		case domain.OrderPaid:
			st.PaidOrders++
			st.TotalDiscount += o.Discount
			st.Revenue += o.Amount - o.Discount
		case domain.OrderPending:
			st.PendingOrders++
		}
	}
	writeJSON(w, 200, map[string]any{"promos": out})
}

func (a *App) adminPromoOrders(w http.ResponseWriter, r *http.Request) {
	code := strings.ToUpper(strings.TrimSpace(r.PathValue("code")))
	orders, err := a.Store.ListOrders(r.Context(), "")
	if err != nil {
		a.fail(w, err)
		return
	}
	type row struct {
		domain.Order
		Slug  string `json:"slug"`
		Buyer string `json:"buyer"`
	}
	out := []row{}
	for _, o := range orders {
		if strings.ToUpper(o.PromoCode) != code {
			continue
		}
		x := row{Order: o}
		if inv, err := a.Store.GetInvitation(r.Context(), o.InvitationID); err == nil {
			x.Slug = inv.Slug
		}
		if u, err := a.Store.GetUser(r.Context(), o.UserID); err == nil {
			x.Buyer = firstNonEmpty(u.Email, u.Phone)
		}
		out = append(out, x)
	}
	writeJSON(w, 200, map[string]any{"orders": out})
}

type promoInput struct {
	Code         string           `json:"code"`
	Description  string           `json:"description"`
	Kind         string           `json:"kind"`
	Value        int              `json:"value"`
	MaxDiscount  *int             `json:"max_discount"`
	MinAmount    int              `json:"min_amount"`
	Quota        *int             `json:"quota"`
	PerUserLimit *int             `json:"per_user_limit"`
	Packages     []domain.Package `json:"packages"`
	Active       bool             `json:"active"`
	ValidFrom    *time.Time       `json:"valid_from"`
	ValidUntil   *time.Time       `json:"valid_until"`
}

var promoCodeRe = regexp.MustCompile(`^[A-Z0-9]{3,32}$`)

var errPromoForm = errors.New("isian promo tidak valid")

// validate memeriksa isian dan mengisi p. used: jumlah pemakaian saat ini (kuota tidak boleh di bawahnya).
func (in *promoInput) validate(p *domain.PromoCode, used int) error {
	bad := func(msg string) error { return fmt.Errorf("%w: %s", errPromoForm, msg) }
	in.Description = strings.TrimSpace(in.Description)
	if len([]rune(in.Description)) > 200 {
		return bad("keterangan maksimal 200 karakter")
	}
	switch in.Kind {
	case "percent":
		if in.Value < 1 || in.Value > 100 {
			return bad("persen harus 1 sampai 100")
		}
	case "nominal":
		if in.Value < 1 {
			return bad("nominal potongan harus lebih dari 0")
		}
		in.MaxDiscount = nil // batas potongan hanya berarti untuk persen
	default:
		return bad("jenis harus persen atau nominal")
	}
	if in.MaxDiscount != nil && *in.MaxDiscount < 1 {
		return bad("maksimal potongan harus lebih dari 0, atau kosongkan")
	}
	if in.MinAmount < 0 {
		return bad("minimal belanja tidak boleh negatif")
	}
	if in.Quota != nil && *in.Quota < 0 {
		return bad("kuota tidak boleh negatif")
	}
	if in.Quota != nil && *in.Quota < used {
		return bad(fmt.Sprintf("kuota tidak boleh di bawah pemakaian saat ini (%d)", used))
	}
	if in.PerUserLimit != nil && *in.PerUserLimit < 1 {
		return bad("batas per pengguna minimal 1, atau kosongkan")
	}
	seen := map[domain.Package]bool{}
	pkgs := []domain.Package{}
	for _, x := range in.Packages {
		if !x.Sellable() {
			return bad("paket " + string(x) + " tidak dijual")
		}
		if !seen[x] {
			seen[x] = true
			pkgs = append(pkgs, x)
		}
	}
	if in.ValidFrom != nil && in.ValidUntil != nil && !in.ValidUntil.After(*in.ValidFrom) {
		return bad("waktu berakhir harus setelah waktu mulai")
	}
	p.Description, p.Kind, p.Value = in.Description, in.Kind, in.Value
	p.MaxDiscount, p.MinAmount, p.Quota, p.PerUserLimit = in.MaxDiscount, in.MinAmount, in.Quota, in.PerUserLimit
	p.Packages, p.Active, p.ValidFrom, p.ValidUntil = pkgs, in.Active, in.ValidFrom, in.ValidUntil
	return nil
}

func (a *App) adminCreatePromo(w http.ResponseWriter, r *http.Request) {
	var in promoInput
	if err := readJSON(r, &in); err != nil {
		writeErr(w, 400, "format data salah")
		return
	}
	code := strings.ToUpper(strings.TrimSpace(in.Code))
	if !promoCodeRe.MatchString(code) {
		writeErr(w, 422, "kode harus 3 sampai 32 huruf atau angka, tanpa spasi")
		return
	}
	if _, err := a.Store.GetPromo(r.Context(), code); err == nil {
		writeErr(w, 409, "kode "+code+" sudah ada")
		return
	} else if !errors.Is(err, store.ErrNotFound) {
		a.fail(w, err)
		return
	}
	p := &domain.PromoCode{Code: code}
	if err := in.validate(p, 0); err != nil {
		writeErr(w, 422, err.Error())
		return
	}
	if p.ValidFrom == nil {
		now := a.Now()
		p.ValidFrom = &now
	}
	if err := a.Store.UpsertPromo(r.Context(), p); err != nil {
		a.fail(w, err)
		return
	}
	a.auditPromo(r, "promo.create", code, in)
	saved, err := a.Store.GetPromo(r.Context(), code)
	if err != nil {
		a.fail(w, err)
		return
	}
	writeJSON(w, 201, map[string]any{"promo": saved})
}

func (a *App) adminUpdatePromo(w http.ResponseWriter, r *http.Request) {
	var in promoInput
	if err := readJSON(r, &in); err != nil {
		writeErr(w, 400, "format data salah")
		return
	}
	cur, err := a.Store.GetPromo(r.Context(), r.PathValue("code"))
	if err != nil {
		a.fail(w, err)
		return
	}
	if err := in.validate(cur, cur.Used); err != nil {
		writeErr(w, 422, err.Error())
		return
	}
	if cur.ValidFrom == nil {
		cur.ValidFrom = &cur.CreatedAt
	}
	if err := a.Store.UpsertPromo(r.Context(), cur); err != nil {
		a.fail(w, err)
		return
	}
	a.auditPromo(r, "promo.update", cur.Code, in)
	saved, err := a.Store.GetPromo(r.Context(), cur.Code)
	if err != nil {
		a.fail(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{"promo": saved})
}

func (a *App) auditPromo(r *http.Request, action, code string, in promoInput) {
	u := currentUser(r)
	_ = a.Store.AddAudit(r.Context(), domain.AuditLog{Actor: firstNonEmpty(u.Email, u.Phone), Action: action, Target: code, Diff: strings.TrimSpace(string(mustJSON(in)))})
}
