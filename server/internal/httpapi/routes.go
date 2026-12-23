package httpapi

import (
	"bytes"
	"crypto/sha1"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"undangan-lirasa/server/internal/auth"
	"undangan-lirasa/server/internal/domain"
	"undangan-lirasa/server/internal/invitation"
	"undangan-lirasa/server/internal/media"
	"undangan-lirasa/server/internal/payment"
	"undangan-lirasa/server/internal/store"
	"undangan-lirasa/server/internal/xlsx"
)

func (a *App) routes(m *http.ServeMux) {
	m.HandleFunc("GET /healthz", a.healthz)

	// Auth (PRD US-01, bagian 8)
	m.HandleFunc("POST /api/v1/auth/register", a.authRegister)
	m.HandleFunc("POST /api/v1/auth/verify", a.authVerify)
	m.HandleFunc("POST /api/v1/auth/login", a.authLogin)
	m.HandleFunc("POST /api/v1/auth/resend", a.authResend)
	m.HandleFunc("POST /api/v1/auth/forgot", a.authForgot)
	m.HandleFunc("POST /api/v1/auth/reset", a.authReset)
	// Logout tidak lewat pemeriksaan CSRF: efeknya hanya mengakhiri sesi milik sendiri, dan harus selalu berhasil.
	m.HandleFunc("POST /api/v1/auth/logout", func(w http.ResponseWriter, r *http.Request) {
		// Hanya cookie yang masih berlaku yang boleh mematikan sesi; cookie lama tidak bisa mengeluarkan pemiliknya.
		if sess, ok := a.Sessions.Read(r); ok {
			if u, err := a.Store.GetUser(r.Context(), sess.UserID); err == nil && u.SessionVersion == sess.Version {
				if err := a.Store.BumpSession(r.Context(), u.ID); err != nil {
					a.Log.Error("akhiri sesi", "err", err)
				}
			}
		}
		a.Sessions.Clear(w)
		writeJSON(w, 200, map[string]bool{"ok": true})
	})
	m.HandleFunc("GET /api/v1/me", a.withUser(a.me))

	m.HandleFunc("GET /api/v1/packages", a.packages)
	m.HandleFunc("GET /api/v1/themes", a.themes)
	m.HandleFunc("GET /api/v1/admin/themes", a.requireAdmin(a.adminThemes))
	m.HandleFunc("GET /api/v1/admin/layouts", a.requireAdmin(a.adminLayouts))
	m.HandleFunc("POST /api/v1/admin/themes", a.requireAdmin(a.adminSaveTheme))
	m.HandleFunc("PUT /api/v1/admin/themes/{slug}", a.requireAdmin(a.adminSaveTheme))
	m.HandleFunc("DELETE /api/v1/admin/themes/{slug}", a.requireSuperadmin(a.adminDeleteTheme))

	// Undangan & editor
	m.HandleFunc("POST /api/v1/invitations", a.requireUser(a.createInvitation))
	m.HandleFunc("GET /api/v1/invitations", a.requireUser(a.listInvitations))
	m.HandleFunc("GET /api/v1/invitations/{id}", a.withUser(a.getInvitation))
	m.HandleFunc("PATCH /api/v1/invitations/{id}", a.withUser(a.patchInvitation))
	m.HandleFunc("DELETE /api/v1/invitations/{id}", a.withUser(a.deleteInvitation))
	m.HandleFunc("POST /api/v1/invitations/{id}/claim", a.requireUser(a.claimInvitation))
	m.HandleFunc("POST /api/v1/invitations/{id}/publish", a.requireUser(a.publishInvitation))

	// Media (US-02)
	m.HandleFunc("POST /api/v1/media/sign", a.withUser(a.mediaSign))
	m.HandleFunc("POST /api/v1/invitations/{id}/media", a.withUser(a.addMedia))
	m.HandleFunc("POST /api/v1/webhooks/cloudinary", a.cloudinaryWebhook)

	// Tamu (US-03)
	m.HandleFunc("GET /api/v1/invitations/{id}/guests", a.requireUser(a.listGuests))
	m.HandleFunc("PATCH /api/v1/invitations/{id}/guests/{gid}", a.requireUser(a.updateGuest))
	m.HandleFunc("DELETE /api/v1/invitations/{id}/guests/{gid}", a.requireUser(a.deleteGuest))
	m.HandleFunc("POST /api/v1/invitations/{id}/guests", a.requireUser(a.addGuest))
	m.HandleFunc("POST /api/v1/invitations/{id}/guests/import", a.requireUser(a.importGuests))

	// RSVP & ucapan (US-04)
	m.HandleFunc("GET /api/v1/invitations/{id}/rsvps", a.requireUser(a.listRSVPs))
	m.HandleFunc("GET /api/v1/invitations/{id}/rsvps.xlsx", a.requireUser(a.exportRSVPs))
	m.HandleFunc("GET /api/v1/invitations/{id}/wishes", a.requireUser(a.listWishes))
	m.HandleFunc("PATCH /api/v1/invitations/{id}/wishes/{wid}", a.requireUser(a.moderateWish))
	m.HandleFunc("POST /api/v1/public/{slug}/rsvp", a.publicRSVP)
	m.HandleFunc("POST /api/v1/public/{slug}/wishes", a.publicWish)
	m.HandleFunc("GET /api/v1/public/{slug}/wishes", a.publicWishes)

	// Pembayaran (US-05, PRD 4.3)
	m.HandleFunc("POST /api/v1/orders", a.requireUser(a.createOrder))
	m.HandleFunc("POST /api/v1/orders/{ref}/upgrade", a.requireUser(a.upgradeOrder))
	m.HandleFunc("GET /api/v1/orders/{ref}", a.requireUser(a.getOrder))
	m.HandleFunc("GET /api/v1/orders", a.requireUser(a.listOrders))
	m.HandleFunc("POST /api/v1/orders/{ref}/cancel", a.requireUser(a.cancelOrder))
	m.HandleFunc("POST /api/v1/promo/check", a.withUser(a.checkPromo))
	m.HandleFunc("POST /api/v1/webhooks/ipaymu", a.ipaymuWebhook)
	m.HandleFunc("POST /api/v1/webhooks/midtrans", a.midtransWebhook)
	m.HandleFunc("POST /api/v1/webhooks/tripay", a.tripayWebhook)

	// Admin (PRD 5.1)
	m.HandleFunc("GET /api/v1/admin/stats", a.requireAdmin(a.adminStats))
	m.HandleFunc("GET /api/v1/admin/orders", a.requireAdmin(a.adminOrders))
	m.HandleFunc("GET /api/v1/admin/refund-queue", a.requireAdmin(a.adminRefundQueue))
	m.HandleFunc("GET /api/v1/admin/users", a.requireAdmin(a.adminUsers))
	m.HandleFunc("GET /api/v1/admin/wishes", a.requireAdmin(a.adminWishes))
	m.HandleFunc("PATCH /api/v1/admin/wishes/{wid}", a.requireAdmin(a.adminModerate))
	m.HandleFunc("POST /api/v1/admin/orders/{ref}/refund", a.requireSuperadmin(a.adminRefund))
	m.HandleFunc("PATCH /api/v1/admin/users/{uid}/role", a.requireSuperadmin(a.adminSetRole))
	m.HandleFunc("GET /api/v1/admin/site-settings", a.requireSuperadmin(a.adminGetSiteSettings))
	m.HandleFunc("PUT /api/v1/admin/site-settings", a.requireSuperadmin(a.adminUpdateSiteSettings))
	m.HandleFunc("POST /api/v1/admin/orders/{ref}/pay", a.requireSuperadmin(a.adminManualPay))
	m.HandleFunc("POST /api/v1/admin/orders/{ref}/status", a.requireSuperadmin(a.adminSetOrderStatus))
	m.HandleFunc("DELETE /api/v1/admin/invitations/{id}", a.requireSuperadmin(a.adminDeleteInvitation))
	m.HandleFunc("GET /api/v1/admin/audit", a.requireAdmin(a.adminAudit))
	m.HandleFunc("GET /api/v1/admin/promos", a.requireAdmin(a.adminPromos))
	m.HandleFunc("GET /api/v1/admin/promos/{code}/orders", a.requireAdmin(a.adminPromoOrders))
	m.HandleFunc("POST /api/v1/admin/promos", a.requireSuperadmin(a.adminCreatePromo))
	m.HandleFunc("PUT /api/v1/admin/promos/{code}", a.requireSuperadmin(a.adminUpdatePromo))

	// Internal: purge cache CDN per slug
	m.HandleFunc("POST /internal/purge/{slug}", a.internalPurge)

	// SEO teknis
	m.HandleFunc("GET /sitemap.xml", a.sitemap)
	m.HandleFunc("GET /robots.txt", a.robots)

	// Simulator iPaymu (dev)
	if a.Fake != nil {
		m.HandleFunc("GET /dev/ipaymu/{id}", a.fakePayPage)
		m.HandleFunc("POST /dev/ipaymu/{id}", a.fakePay)
	}
	// Simulator Midtrans (dev)
	if a.FakeMidtrans != nil {
		m.HandleFunc("GET /dev/midtrans/{ref}", a.fakeMidtransPage)
		m.HandleFunc("POST /dev/midtrans/{ref}", a.fakeMidtransPay)
	}
	// Simulator Tripay (dev)
	if a.FakeTripay != nil {
		m.HandleFunc("GET /dev/tripay/{ref}", a.fakeTripayPage)
		m.HandleFunc("POST /dev/tripay/{ref}", a.fakeTripayPay)
	}

	// Frontend
	m.Handle("GET /app/", a.spa(a.Files.App, "/app/"))
	m.Handle("GET /assets/invite/", http.StripPrefix("/assets/invite/", immutable(http.FileServer(http.FS(a.Files.Invite)))))
	m.HandleFunc("GET /dev/themes", a.devThemes)
	m.HandleFunc("GET /", a.root) // marketing statis, lalu /{slug} undangan
}

func (a *App) healthz(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, 200, map[string]any{"status": "ok", "uptime_s": int(time.Since(a.Started).Seconds())})
}

// ---------- Auth ----------

func (a *App) me(w http.ResponseWriter, r *http.Request) {
	u := currentUser(r)
	if u == nil {
		writeErr(w, 401, "belum masuk")
		return
	}
	writeJSON(w, 200, map[string]any{"user": u})
}

func (a *App) packages(w http.ResponseWriter, r *http.Request) {
	list := []domain.PackageSpec{}
	for _, p := range []domain.Package{domain.PkgCoba, domain.PkgHemat, domain.PkgEsensial, domain.PkgSignature} {
		list = append(list, domain.Packages[p])
	}
	w.Header().Set("Cache-Control", "public, max-age=300")
	// payment: gateway bawaan dan apakah pilihan "bayar dari luar negeri" (kartu internasional) tersedia.
	writeJSON(w, 200, map[string]any{"packages": list, "extend_price": domain.ExtendPrice,
		"payment": map[string]any{"gateway": a.Pay.ActiveGateway(), "card_intl": a.Pay.CardIntlAvailable()}})
}

func (a *App) themes(w http.ResponseWriter, r *http.Request) {
	list, err := a.Store.ListThemes(r.Context(), false)
	if err != nil {
		a.fail(w, err)
		return
	}
	w.Header().Set("Cache-Control", "public, max-age=60")
	writeJSON(w, 200, map[string]any{"themes": list})
}

// ---------- Undangan ----------

type invView struct {
	*domain.Invitation
	PublicURL string             `json:"public_url"`
	DraftKey  string             `json:"draft_key,omitempty"`
	Spec      domain.PackageSpec `json:"package_spec"`
	Cloud     string             `json:"cloud"`
}

func (a *App) view(inv *domain.Invitation, withKey bool) invView {
	v := invView{Invitation: inv, PublicURL: a.Cfg.PublicURL + "/" + inv.Slug, Spec: domain.Packages[inv.Package], Cloud: a.Cfg.CloudName}
	if withKey {
		v.DraftKey = inv.DraftKey
	}
	return v
}

// canEdit: pemilik, admin, atau pemegang draft key (draft belum diklaim).
func (a *App) canEdit(r *http.Request, inv *domain.Invitation) bool {
	if u := currentUser(r); u != nil && (u.ID == inv.UserID || domain.IsStaff(u.Role)) {
		return true
	}
	k := r.Header.Get("X-Draft-Key")
	return inv.UserID == "" && inv.DraftKey != "" && subtle.ConstantTimeCompare([]byte(k), []byte(inv.DraftKey)) == 1
}

func (a *App) loadEditable(w http.ResponseWriter, r *http.Request) *domain.Invitation {
	inv, err := a.Store.GetInvitation(r.Context(), r.PathValue("id"))
	if err != nil {
		a.fail(w, err)
		return nil
	}
	if !a.canEdit(r, inv) {
		writeErr(w, 403, "Anda tidak punya akses ke undangan ini")
		return nil
	}
	return inv
}

func (a *App) createInvitation(w http.ResponseWriter, r *http.Request) {
	var in struct{ Theme string }
	if err := readJSON(r, &in); err != nil {
		writeErr(w, 400, "format tidak valid")
		return
	}
	if ok, _, _ := a.Limiter.Allow("create:"+clientIP(r), 20, time.Hour); !ok {
		writeErr(w, 429, "terlalu banyak draft dari jaringan ini")
		return
	}
	inv, err := a.Inv.CreateFromTheme(r.Context(), in.Theme, currentUser(r).ID)
	if err != nil {
		a.fail(w, err)
		return
	}
	writeJSON(w, 201, a.view(inv, true))
}

func (a *App) listInvitations(w http.ResponseWriter, r *http.Request) {
	list, err := a.Store.ListInvitations(r.Context(), currentUser(r).ID)
	if err != nil {
		a.fail(w, err)
		return
	}
	out := make([]invView, 0, len(list))
	for i := range list {
		if list[i].Status == domain.StatusArchived { // dihapus pengguna atau sudah dibersihkan sistem
			continue
		}
		out = append(out, a.view(&list[i], false))
	}
	writeJSON(w, 200, map[string]any{"invitations": out})
}

func (a *App) getInvitation(w http.ResponseWriter, r *http.Request) {
	if inv := a.loadEditable(w, r); inv != nil {
		writeJSON(w, 200, a.view(inv, false))
	}
}

func (a *App) patchInvitation(w http.ResponseWriter, r *http.Request) {
	inv := a.loadEditable(w, r)
	if inv == nil {
		return
	}
	var in struct {
		Content   json.RawMessage  `json:"content"`
		Theme     *string          `json:"theme"`
		Palette   *string          `json:"palette"`
		Slug      *string          `json:"slug"`
		Indexable *bool            `json:"indexable"`
		Settings  *domain.Settings `json:"settings"`
	}
	if err := readJSON(r, &in); err != nil {
		writeErr(w, 400, "format tidak valid")
		return
	}
	if len(in.Content) > 0 {
		if _, err := invitation.ValidateContent(in.Content, inv.Package); err != nil {
			writeErr(w, 422, err.Error())
			return
		}
	}
	if in.Slug != nil {
		s := invitation.Slugify(*in.Slug)
		if len(s) < 3 {
			writeErr(w, 422, "alamat minimal 3 huruf")
			return
		}
		if other, err := a.Store.GetInvitationBySlug(r.Context(), s); err == nil && other.ID != inv.ID {
			writeErr(w, 409, "alamat sudah dipakai, coba yang lain")
			return
		}
		in.Slug = &s
	}
	// Validasi tema di luar UpdateInvitation: closure berjalan di dalam lock/transaksi baris.
	if in.Theme != nil && *in.Theme != inv.Theme {
		if t, err := a.Store.GetTheme(r.Context(), *in.Theme); err != nil || !t.Active {
			a.fail(w, invitation.ErrUnknownTheme)
			return
		}
	}
	oldSlug := inv.Slug
	updated, err := a.Store.UpdateInvitation(r.Context(), inv.ID, func(i *domain.Invitation) error {
		if len(in.Content) > 0 {
			i.Content = in.Content
			// Acara diundur: masa aktif ikut mundur.
			if i.Status == domain.StatusActive && i.FirstPaidAt != nil {
				i.Extend(domain.ExpiresAt(i.Package, *i.FirstPaidAt, i.Content))
			}
		}
		if in.Theme != nil {
			i.Theme = *in.Theme
		}
		if in.Palette != nil {
			i.Palette = *in.Palette
		}
		if in.Slug != nil {
			i.Slug = *in.Slug
		}
		if in.Indexable != nil {
			i.Indexable = *in.Indexable
		}
		if in.Settings != nil {
			in.Settings.ShowBranding = i.Settings.ShowBranding
			if i.Package == domain.PkgSignature || i.Package == domain.PkgAtelier {
				in.Settings.ShowBranding = in.Settings.ShowBranding && i.Package != domain.PkgAtelier
			}
			i.Settings = *in.Settings
		}
		return nil
	})
	if err != nil {
		a.fail(w, err)
		return
	}
	a.Purger.PurgeSlug(r.Context(), oldSlug)
	if oldSlug != updated.Slug {
		a.Purger.PurgeSlug(r.Context(), updated.Slug)
	}
	writeJSON(w, 200, a.view(updated, false))
}

// deleteInvitation: pemilik/staff menghapus undangan non-aktif (draft, menunggu bayar, kedaluwarsa, arsip).
func (a *App) deleteInvitation(w http.ResponseWriter, r *http.Request) {
	inv := a.loadEditable(w, r)
	if inv == nil {
		return
	}
	if inv.Status == domain.StatusActive {
		writeErr(w, 409, "undangan aktif tidak bisa dihapus; hubungi admin untuk refund")
		return
	}
	if err := a.Store.DeleteInvitationData(r.Context(), inv.ID); err != nil {
		a.fail(w, err)
		return
	}
	// Data pembayaran yang belum lunas (pending, kedaluwarsa, gagal) ikut dihapus. Order lunas dan refund tetap disimpan.
	if refs, err := a.Store.DeleteUnpaidOrders(r.Context(), inv.ID); err == nil && len(refs) > 0 {
		if u := currentUser(r); u != nil {
			_ = a.Store.AddAudit(r.Context(), domain.AuditLog{Actor: u.Email, Action: "order.deleted_unpaid", Target: inv.ID, Diff: fmt.Sprintf(`{"refs":%q}`, strings.Join(refs, ","))})
		}
	}
	_, _ = a.Store.UpdateInvitation(r.Context(), inv.ID, func(i *domain.Invitation) error {
		i.Status = domain.StatusArchived // tidak tampil lagi di daftar pengguna
		i.Slug = i.ID                    // bebaskan slug agar bisa dipakai ulang
		i.DraftKey = ""
		return nil
	})
	a.Purger.PurgeSlug(r.Context(), inv.Slug)
	if u := currentUser(r); u != nil {
		_ = a.Store.AddAudit(r.Context(), domain.AuditLog{Actor: u.Email, Action: "invitation.delete", Target: inv.ID, Diff: `{}`})
	}
	writeJSON(w, 200, map[string]bool{"ok": true})
}

func (a *App) claimInvitation(w http.ResponseWriter, r *http.Request) {
	inv, err := a.Store.GetInvitation(r.Context(), r.PathValue("id"))
	if err != nil {
		a.fail(w, err)
		return
	}
	if inv.UserID != "" || subtle.ConstantTimeCompare([]byte(r.Header.Get("X-Draft-Key")), []byte(inv.DraftKey)) != 1 {
		writeErr(w, 403, "draft tidak bisa diklaim")
		return
	}
	uid := currentUser(r).ID
	inv, err = a.Store.UpdateInvitation(r.Context(), inv.ID, func(i *domain.Invitation) error { i.UserID, i.DraftKey = uid, ""; return nil })
	if err != nil {
		a.fail(w, err)
		return
	}
	writeJSON(w, 200, a.view(inv, false))
}

func (a *App) publishInvitation(w http.ResponseWriter, r *http.Request) {
	inv := a.loadEditable(w, r)
	if inv == nil {
		return
	}
	if _, err := invitation.ValidateContent(inv.Content, inv.Package); err != nil {
		writeErr(w, 422, err.Error())
		return
	}
	a.Purger.PurgeSlug(r.Context(), inv.Slug)
	writeJSON(w, 200, map[string]any{"ok": true, "status": inv.Status, "public_url": a.Cfg.PublicURL + "/" + inv.Slug, "needs_payment": inv.IsPreview()})
}

// ---------- Media ----------

// maxMedia: pagar kuota Cloudinary, longgar karena foto yang diganti ikut terhitung.
const maxMedia = 40

func (a *App) mediaSign(w http.ResponseWriter, r *http.Request) {
	var in struct {
		InvitationID string `json:"invitation_id"`
	}
	if err := readJSON(r, &in); err != nil {
		writeErr(w, 400, "format tidak valid")
		return
	}
	r.SetPathValue("id", in.InvitationID)
	inv := a.loadEditable(w, r)
	if inv == nil {
		return
	}
	if ok, _, _ := a.Limiter.Allow("sign:"+inv.ID, 200, time.Hour); !ok {
		writeErr(w, 429, "terlalu banyak upload")
		return
	}
	if n, _ := a.Store.ListMedia(r.Context(), inv.ID); len(n) >= maxMedia {
		writeErr(w, 422, "batas upload foto undangan ini sudah tercapai")
		return
	}
	writeJSON(w, 200, a.Cloud.Sign(inv.ID))
}

func (a *App) addMedia(w http.ResponseWriter, r *http.Request) {
	inv := a.loadEditable(w, r)
	if inv == nil {
		return
	}
	var in struct {
		PublicID      string `json:"public_id"`
		Width, Height int
		FocalX        *float64 `json:"focal_x"`
		FocalY        *float64 `json:"focal_y"`
	}
	if err := readJSON(r, &in); err != nil || !(strings.HasPrefix(in.PublicID, media.Folder(inv.ID)+"/") || strings.HasPrefix(in.PublicID, media.OldPrefix+inv.ID+"/")) {
		writeErr(w, 422, "public_id harus berada di folder undangan ini")
		return
	}
	n, _ := a.Store.ListMedia(r.Context(), inv.ID)
	if len(n) >= maxMedia {
		writeErr(w, 422, "batas upload foto undangan ini sudah tercapai")
		return
	}
	md := &domain.Media{InvitationID: inv.ID, PublicID: in.PublicID, Width: in.Width, Height: in.Height, FocalX: in.FocalX, FocalY: in.FocalY}
	if err := a.Store.AddMedia(r.Context(), md); err != nil {
		a.fail(w, err)
		return
	}
	variants := map[string]string{}
	for _, wd := range media.Widths {
		variants[strconv.Itoa(wd)] = media.URL(a.Cfg.CloudName, md.PublicID, wd, md.FocalX, md.FocalY)
	}
	writeJSON(w, 201, map[string]any{"media": md, "variants": variants})
}

// Webhook Cloudinary: X-Cld-Signature = sha1(body + X-Cld-Timestamp + api_secret).
func (a *App) cloudinaryWebhook(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	ts := r.Header.Get("X-Cld-Timestamp")
	h := sha1.Sum(append(append(body, []byte(ts)...), []byte(a.Cfg.CloudSecret)...))
	if a.Cfg.CloudSecret == "" || subtle.ConstantTimeCompare([]byte(hex.EncodeToString(h[:])), []byte(r.Header.Get("X-Cld-Signature"))) != 1 {
		writeErr(w, 401, "signature tidak valid")
		return
	}
	a.Log.Info("webhook cloudinary", "bytes", len(body))
	writeJSON(w, 200, map[string]bool{"ok": true})
}

// ---------- Tamu ----------

type guestView struct {
	domain.Guest
	Phone string `json:"phone,omitempty"`
	Link  string `json:"link"`
	WAURL string `json:"wa_url"`
	RSVP  string `json:"rsvp,omitempty"`
}

func coupleName(raw json.RawMessage) string {
	var c invitation.Content
	_ = json.Unmarshal(raw, &c)
	return strings.TrimSpace(c.Couple.Groom.Short + " & " + c.Couple.Bride.Short)
}

func (a *App) guestViews(r *http.Request, inv *domain.Invitation) ([]guestView, error) {
	gs, err := a.Store.ListGuests(r.Context(), inv.ID)
	if err != nil {
		return nil, err
	}
	rs, _ := a.Store.ListRSVPs(r.Context(), inv.ID)
	byGuest := map[string]domain.RSVP{}
	for _, x := range rs {
		if x.GuestID != "" {
			byGuest[x.GuestID] = x
		}
	}
	couple := coupleName(inv.Content)
	out := make([]guestView, 0, len(gs))
	for _, g := range gs {
		link := a.Cfg.PublicURL + "/" + inv.Slug + "?to=" + g.Token
		phone := a.Inv.DecryptPhone(g.Phone)
		msg := url.QueryEscape(invitation.WAMessage(inv.Settings.WATemplate, g.Name, link, couple))
		wa := "https://wa.me/?text=" + msg
		if phone != "" {
			wa = "https://wa.me/" + phone + "?text=" + msg
		}
		v := guestView{Guest: g, Phone: maskPhone(phone), Link: link, WAURL: wa}
		v.Guest.Phone = ""
		if x, ok := byGuest[g.ID]; ok {
			v.RSVP = string(x.Status)
		}
		out = append(out, v)
	}
	return out, nil
}

// maskPhone: nomor disamarkan sebagian di dashboard (PRD 9.3).
func maskPhone(p string) string {
	if len(p) < 8 {
		return p
	}
	return p[:5] + strings.Repeat("•", len(p)-8) + p[len(p)-3:]
}

func (a *App) listGuests(w http.ResponseWriter, r *http.Request) {
	inv := a.loadEditable(w, r)
	if inv == nil {
		return
	}
	gv, err := a.guestViews(r, inv)
	if err != nil {
		a.fail(w, err)
		return
	}
	tpl := inv.Settings.WATemplate
	if tpl == "" {
		tpl = invitation.DefaultWATemplate
	}
	writeJSON(w, 200, map[string]any{"guests": gv, "wa_template": tpl, "personal_links": domain.Packages[inv.Package].PersonalLinks || inv.IsPreview(), "guest_quota": domain.Packages[inv.Package].GuestQuota})
}

func (a *App) addGuest(w http.ResponseWriter, r *http.Request) {
	inv := a.loadEditable(w, r)
	if inv == nil {
		return
	}
	var in struct {
		Name, Phone, Group string
		PaxQuota           int `json:"pax_quota"`
	}
	if err := readJSON(r, &in); err != nil {
		writeErr(w, 400, "format tidak valid")
		return
	}
	g, err := a.Inv.AddGuest(r.Context(), inv, in.Name, in.Phone, in.Group, in.PaxQuota)
	if err != nil {
		a.fail(w, err)
		return
	}
	writeJSON(w, 201, map[string]any{"guest": g})
}

func (a *App) importGuests(w http.ResponseWriter, r *http.Request) {
	inv := a.loadEditable(w, r)
	if inv == nil {
		return
	}
	var src io.Reader = r.Body
	if strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/") {
		f, _, err := r.FormFile("file")
		if err != nil {
			writeErr(w, 400, "file CSV tidak ditemukan")
			return
		}
		defer f.Close()
		src = f
	}
	res, err := a.Inv.ImportCSV(r.Context(), inv, src)
	if err != nil {
		a.fail(w, err)
		return
	}
	writeJSON(w, 200, res)
}

// updateGuest: nama, nomor WA, grup, dan kuota orang. Nama hanya bisa diganti selama link belum dibuka,
// agar kuota nama tidak bisa diputar; isian lain tetap bisa diubah. Nomor hanya diganti bila dikirim
// (dashboard hanya menerima nomor tersamar), dan string kosong menghapus nomor.
func (a *App) updateGuest(w http.ResponseWriter, r *http.Request) {
	inv := a.loadEditable(w, r)
	if inv == nil {
		return
	}
	var in struct {
		Name     *string `json:"name"`
		Phone    *string `json:"phone"`
		Group    *string `json:"group"`
		PaxQuota *int    `json:"pax_quota"`
	}
	if err := readJSON(r, &in); err != nil {
		writeErr(w, 400, "format tidak valid")
		return
	}
	g, err := a.Inv.UpdateGuest(r.Context(), inv, r.PathValue("gid"), in.Name, in.Phone, in.Group, in.PaxQuota)
	if errors.Is(err, invitation.ErrGuestMissing) {
		writeErr(w, 404, "tamu tidak ditemukan")
		return
	}
	if errors.Is(err, store.ErrNotFound) {
		writeErr(w, 409, "link sudah dibuka tamu, nama tidak bisa diubah. Nomor, grup, dan kuota tetap bisa diubah")
		return
	}
	if err != nil {
		a.fail(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true, "guest_id": g.ID})
}

func (a *App) deleteGuest(w http.ResponseWriter, r *http.Request) {
	if inv := a.loadEditable(w, r); inv != nil {
		a.guestChanged(w, a.Store.DeleteGuest(r.Context(), inv.ID, r.PathValue("gid")))
	}
}

func (a *App) guestChanged(w http.ResponseWriter, err error) {
	if errors.Is(err, invitation.ErrGuestMissing) {
		writeErr(w, 404, "tamu tidak ditemukan")
		return
	}
	if errors.Is(err, store.ErrNotFound) {
		writeErr(w, 409, "link sudah dibuka tamu, nama tidak bisa diubah atau dihapus")
		return
	}
	if err != nil {
		a.fail(w, err)
		return
	}
	writeJSON(w, 200, map[string]bool{"ok": true})
}

// ---------- RSVP & ucapan ----------

func (a *App) listRSVPs(w http.ResponseWriter, r *http.Request) {
	inv := a.loadEditable(w, r)
	if inv == nil {
		return
	}
	rs, err := a.Store.ListRSVPs(r.Context(), inv.ID)
	if err != nil {
		a.fail(w, err)
		return
	}
	sum := map[string]int{"hadir": 0, "tidak": 0, "ragu": 0, "pax": 0, "responses": len(rs)}
	for _, x := range rs {
		sum[string(x.Status)]++
		sum["pax"] += x.Pax
	}
	gs, _ := a.Store.ListGuests(r.Context(), inv.ID)
	opened, _ := a.Store.CountOpenedGuests(r.Context(), inv.ID)
	sum["guests"], sum["opened"] = len(gs), opened
	writeJSON(w, 200, map[string]any{"rsvps": rs, "summary": sum})
}

var statusLabel = map[domain.RSVPStatus]string{domain.RSVPHadir: "Hadir", domain.RSVPTidak: "Tidak hadir", domain.RSVPRagu: "Masih ragu"}

func (a *App) exportRSVPs(w http.ResponseWriter, r *http.Request) {
	inv := a.loadEditable(w, r)
	if inv == nil {
		return
	}
	if domain.Packages[inv.Package].Rank < domain.Packages[domain.PkgSignature].Rank {
		writeErr(w, 422, "export Excel tersedia di paket Signature")
		return
	}
	rs, _ := a.Store.ListRSVPs(r.Context(), inv.ID)
	rows := [][]string{{"Nama", "Kehadiran", "Jumlah orang", "Ucapan", "Diperbarui"}}
	wib := time.FixedZone("WIB", 7*3600)
	for _, x := range rs {
		rows = append(rows, []string{x.Name, statusLabel[x.Status], strconv.Itoa(x.Pax), x.Message, x.UpdatedAt.In(wib).Format("02/01/2006 15.04")})
	}
	var buf bytes.Buffer
	if err := xlsx.Write(&buf, "RSVP", rows); err != nil {
		a.fail(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="rsvp-%s.xlsx"`, inv.Slug))
	_, _ = w.Write(buf.Bytes())
}

func (a *App) listWishes(w http.ResponseWriter, r *http.Request) {
	inv := a.loadEditable(w, r)
	if inv == nil {
		return
	}
	ws, err := a.Store.ListWishes(r.Context(), inv.ID, true)
	if err != nil {
		a.fail(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{"wishes": ws})
}

func (a *App) moderateWish(w http.ResponseWriter, r *http.Request) {
	inv := a.loadEditable(w, r)
	if inv == nil {
		return
	}
	var in struct {
		Hidden bool `json:"is_hidden"`
	}
	_ = readJSON(r, &in)
	ws, _ := a.Store.ListWishes(r.Context(), inv.ID, true)
	for _, x := range ws {
		if x.ID == r.PathValue("wid") {
			_ = a.Store.SetWishHidden(r.Context(), x.ID, in.Hidden)
			a.Purger.PurgeSlug(r.Context(), inv.Slug)
			writeJSON(w, 200, map[string]bool{"ok": true})
			return
		}
	}
	writeErr(w, 404, "ucapan tidak ditemukan")
}

func (a *App) publicRSVP(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Name, Token, Message string
		Status               domain.RSVPStatus
		Pax                  int
		Captcha              string `json:"cf_turnstile"`
	}
	if err := readJSON(r, &in); err != nil {
		writeErr(w, 400, "format tidak valid")
		return
	}
	res, err := a.Inv.SubmitRSVP(r.Context(), r.PathValue("slug"), invitation.RSVPInput{
		Name: in.Name, Token: in.Token, Message: in.Message, Status: in.Status, Pax: in.Pax, Captcha: in.Captcha, IP: clientIP(r),
	})
	if err != nil {
		a.fail(w, err)
		return
	}
	if in.Message != "" {
		a.Purger.PurgeSlug(r.Context(), r.PathValue("slug"))
	}
	writeJSON(w, 200, map[string]any{"rsvp": map[string]any{"status": res.Status, "pax": res.Pax, "name": res.Name}})
}

func (a *App) publicWish(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Name, Token, Message string
		Captcha              string `json:"cf_turnstile"`
	}
	if err := readJSON(r, &in); err != nil {
		writeErr(w, 400, "format tidak valid")
		return
	}
	wish, err := a.Inv.SubmitWish(r.Context(), r.PathValue("slug"), in.Name, in.Token, in.Message, in.Captcha, clientIP(r))
	if err != nil {
		a.fail(w, err)
		return
	}
	a.Purger.PurgeSlug(r.Context(), r.PathValue("slug"))
	writeJSON(w, 201, map[string]any{"wish": map[string]any{"name": wish.Name, "message": wish.Message, "hidden": wish.Hidden}})
}

func (a *App) publicWishes(w http.ResponseWriter, r *http.Request) {
	inv, err := a.Store.GetInvitationBySlug(r.Context(), r.PathValue("slug"))
	if err != nil {
		a.fail(w, err)
		return
	}
	if invitation.Locked(inv) {
		if _, err := a.Inv.Guest(r.Context(), inv, r.URL.Query().Get("to")); err != nil {
			a.fail(w, invitation.ErrNeedLink)
			return
		}
	}
	writeJSON(w, 200, map[string]any{"wishes": a.pubWishes(r, inv, 50)})
}

func (a *App) pubWishes(r *http.Request, inv *domain.Invitation, n int) []invitation.PubWish {
	ws, _ := a.Store.ListWishes(r.Context(), inv.ID, false)
	out := []invitation.PubWish{}
	for i, x := range ws {
		if i >= n {
			break
		}
		out = append(out, invitation.PubWish{Name: x.Name, Message: x.Message, At: x.CreatedAt.Format(time.RFC3339)})
	}
	return out
}

// ---------- Pembayaran ----------

func (a *App) createOrder(w http.ResponseWriter, r *http.Request) {
	var in struct {
		InvitationID string         `json:"invitation_id"`
		Package      domain.Package `json:"package"`
		Promo        string         `json:"promo"`
		Kind         string         `json:"kind"`
		// International: bayar dari luar negeri dengan kartu kredit/debit internasional (lewat Midtrans).
		International bool `json:"international"`
	}
	if err := readJSON(r, &in); err != nil {
		writeErr(w, 400, "format tidak valid")
		return
	}
	r.SetPathValue("id", in.InvitationID)
	inv := a.loadEditable(w, r)
	if inv == nil {
		return
	}
	if inv.UserID == "" {
		writeErr(w, 403, "simpan draft ke akun Anda sebelum membayar")
		return
	}
	u := currentUser(r)
	o, err := a.Pay.Checkout(r.Context(), payment.CheckoutInput{InvitationID: inv.ID, UserID: u.ID, Package: in.Package, PromoCode: in.Promo, Kind: in.Kind, International: in.International,
		BuyerName: firstNonEmpty(u.Name, coupleName(inv.Content)), BuyerEmail: u.Email, BuyerPhone: u.Phone})
	if err != nil {
		a.fail(w, err)
		return
	}
	writeJSON(w, 201, map[string]any{"order": o})
}

func firstNonEmpty(s ...string) string {
	for _, x := range s {
		if strings.TrimSpace(x) != "" && x != "&" {
			return x
		}
	}
	return "Pelanggan Lirasa"
}

func (a *App) upgradeOrder(w http.ResponseWriter, r *http.Request) {
	o, err := a.Store.GetOrderByRef(r.Context(), r.PathValue("ref"))
	if err != nil {
		a.fail(w, err)
		return
	}
	var in struct {
		Package domain.Package `json:"package"`
		Promo   string         `json:"promo"`
	}
	_ = readJSON(r, &in)
	r.SetPathValue("id", o.InvitationID)
	inv := a.loadEditable(w, r)
	if inv == nil {
		return
	}
	// Upgrade dari tagihan kartu internasional tetap lewat kartu internasional.
	no, err := a.Pay.Checkout(r.Context(), payment.CheckoutInput{InvitationID: inv.ID, UserID: currentUser(r).ID, Package: in.Package, PromoCode: in.Promo,
		International: o.Gateway == payment.GatewayMidtransCard})
	if err != nil {
		a.fail(w, err)
		return
	}
	writeJSON(w, 201, map[string]any{"order": no})
}

// getOrder dipakai halaman sukses (auto-refresh). Bila masih pending, sekalian cek ulang ke gateway order itu.
func (a *App) getOrder(w http.ResponseWriter, r *http.Request) {
	o, err := a.Store.GetOrderByRef(r.Context(), r.PathValue("ref"))
	if err != nil {
		a.fail(w, err)
		return
	}
	u := currentUser(r)
	if o.UserID != u.ID && !domain.IsStaff(u.Role) {
		writeErr(w, 403, "bukan order Anda")
		return
	}
	if o.Status == domain.OrderPending && o.GatewayRef != "" {
		if ok, _, _ := a.Limiter.Allow("verify:"+o.ReferenceID, 1, 5*time.Second); ok {
			if v, err := a.Pay.Verify(r.Context(), o.ReferenceID, ""); err == nil {
				o = v
			} else if !errors.Is(err, payment.ErrNotPaid) && !errors.Is(err, payment.ErrOrderClosed) {
				a.Log.Warn("cek status order ke gateway gagal", "gateway", o.Gateway, "ref", o.ReferenceID, "err", err)
			}
		}
	}
	// Galat tidak boleh diabaikan: undangan yang sudah tidak ada, atau permintaan yang dibatalkan/timeout
	// (misalnya saat cek ke iPaymu lama), membuat inv nil dan a.view panic.
	inv, err := a.Store.GetInvitation(r.Context(), o.InvitationID)
	if err != nil {
		a.fail(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{"order": o, "invitation": a.view(inv, false)})
}

// ipaymuWebhook: isi callback tidak dipercaya. Yang dipakai hanya trx_id dan reference_id, lalu HandleCallback
// selalu menanyakan status ke iPaymu (cek transaksi) dan mencocokkan reference serta nominal sebelum menandai lunas.
// Karena itu signature callback tidak diperiksa di sini: cara hitung lama (sama dengan signature request) salah
// menurut dokumentasi iPaymu sehingga semua callback asli ditolak 401.
func (a *App) ipaymuWebhook(w http.ResponseWriter, r *http.Request) {
	cb, raw, err := payment.ParseCallback(r)
	if err != nil {
		a.Log.Warn("callback iPaymu tidak lengkap", "raw", string(raw))
		writeErr(w, 400, "callback tidak lengkap")
		return
	}
	if err := a.Pay.HandleCallback(r.Context(), cb, raw); err != nil {
		a.Log.Error("callback iPaymu", "ref", cb.ReferenceID, "err", err)
		writeErr(w, 500, "gagal memproses, iPaymu akan mengulang")
		return
	}
	writeJSON(w, 200, map[string]bool{"success": true})
}

// midtransWebhook: signature_key diperiksa dengan server key, lalu status selalu dicek ulang lewat GET Status
// Midtrans sebelum order ditandai lunas. Midtrans mengulang notifikasi bila jawaban bukan 2xx.
func (a *App) midtransWebhook(w http.ResponseWriter, r *http.Request) {
	raw, err := io.ReadAll(io.LimitReader(r.Body, 64<<10))
	if err != nil {
		writeErr(w, 400, "body tidak terbaca")
		return
	}
	n, err := a.Pay.HandleMidtransNotification(r.Context(), raw)
	ref := ""
	if n != nil {
		ref = n.OrderID
	}
	switch {
	case err == nil:
		writeJSON(w, 200, map[string]bool{"success": true})
	case errors.Is(err, payment.ErrBadCallback):
		a.Log.Warn("notifikasi Midtrans tidak lengkap", "raw", string(raw))
		writeErr(w, 400, "notifikasi tidak lengkap")
	case errors.Is(err, payment.ErrBadSignature):
		a.Log.Warn("notifikasi Midtrans dengan signature salah", "ref", ref)
		writeErr(w, 401, "signature tidak cocok")
	case errors.Is(err, store.ErrNotFound):
		// Order tidak dikenal, misalnya tombol tes notifikasi di dashboard Midtrans. Dijawab 200 agar tidak diulang.
		a.Log.Info("notifikasi Midtrans untuk order yang tidak ada", "ref", ref)
		writeJSON(w, 200, map[string]bool{"success": true})
	case errors.Is(err, payment.ErrGateway) && a.Pay.Midtrans == nil:
		writeErr(w, 404, "Midtrans tidak aktif")
	default:
		a.Log.Error("notifikasi Midtrans", "ref", ref, "err", err)
		writeErr(w, 503, "gagal memproses, Midtrans akan mengulang")
	}
}

// tripayWebhook: X-Callback-Signature diperiksa dengan private key, lalu status selalu dicek ulang lewat
// transaction/detail Tripay sebelum order ditandai lunas. Tripay menunggu jawaban {"success": true}.
func (a *App) tripayWebhook(w http.ResponseWriter, r *http.Request) {
	raw, err := io.ReadAll(io.LimitReader(r.Body, 64<<10))
	if err != nil {
		writeErr(w, 400, "body tidak terbaca")
		return
	}
	cb, err := a.Pay.HandleTripayCallback(r.Context(), raw, r.Header.Get("X-Callback-Signature"), r.Header.Get("X-Callback-Event"))
	ref := ""
	if cb != nil {
		ref = cb.MerchantRef
	}
	switch {
	case err == nil:
		writeJSON(w, 200, map[string]bool{"success": true})
	case errors.Is(err, payment.ErrBadSignature):
		a.Log.Warn("callback Tripay dengan signature salah")
		writeJSON(w, 401, map[string]any{"success": false, "message": "signature tidak cocok"})
	case errors.Is(err, payment.ErrBadCallback):
		a.Log.Warn("callback Tripay tidak lengkap", "raw", string(raw))
		writeJSON(w, 400, map[string]any{"success": false, "message": "callback tidak lengkap"})
	case errors.Is(err, store.ErrNotFound):
		a.Log.Info("callback Tripay untuk order yang tidak ada", "ref", ref)
		writeJSON(w, 200, map[string]bool{"success": true})
	case errors.Is(err, payment.ErrGateway) && a.Pay.Tripay == nil:
		writeErr(w, 404, "Tripay tidak aktif")
	default:
		a.Log.Error("callback Tripay", "ref", ref, "err", err)
		writeJSON(w, 500, map[string]any{"success": false, "message": "gagal memproses"})
	}
}

// ---------- Admin ----------

func (a *App) adminStats(w http.ResponseWriter, r *http.Request) {
	os, _ := a.Store.ListOrders(r.Context(), "")
	us, _ := a.Store.ListUsers(r.Context())
	is, _ := a.Store.ListInvitations(r.Context(), "")
	st := map[string]int{"orders": len(os), "users": len(us), "invitations": len(is)}
	wib := time.FixedZone("WIB", 7*3600)
	today := a.Now().In(wib).Format("2006-01-02")
	for _, o := range os {
		st["orders_"+string(o.Status)]++
		if o.Status == domain.OrderPaid {
			st["revenue"] += o.Amount - o.Discount
			if o.PaidAt != nil && o.PaidAt.In(wib).Format("2006-01-02") == today {
				st["revenue_today"] += o.Amount - o.Discount
			}
		}
	}
	for _, i := range is {
		st["inv_"+string(i.Status)]++
	}
	writeJSON(w, 200, st)
}

func (a *App) adminOrders(w http.ResponseWriter, r *http.Request) {
	os, err := a.Store.ListOrders(r.Context(), domain.OrderStatus(r.URL.Query().Get("status")))
	if err != nil {
		a.fail(w, err)
		return
	}
	type row struct {
		domain.Order
		Slug   string `json:"slug"`
		Buyer  string `json:"buyer"`
		Events int    `json:"payment_events"`
	}
	out := make([]row, 0, len(os))
	for _, o := range os {
		x := row{Order: o}
		if inv, err := a.Store.GetInvitation(r.Context(), o.InvitationID); err == nil {
			x.Slug = inv.Slug
		}
		if u, err := a.Store.GetUser(r.Context(), o.UserID); err == nil {
			x.Buyer = firstNonEmpty(u.Email, u.Phone)
		}
		ev, _ := a.Store.ListPaymentEvents(r.Context(), o.ReferenceID)
		x.Events = len(ev)
		out = append(out, x)
	}
	writeJSON(w, 200, map[string]any{"orders": out})
}

func (a *App) adminUsers(w http.ResponseWriter, r *http.Request) {
	us, err := a.Store.ListUsers(r.Context())
	if err != nil {
		a.fail(w, err)
		return
	}
	type row struct {
		domain.User
		Invitations int `json:"invitations"`
	}
	out := []row{}
	for _, u := range us {
		is, _ := a.Store.ListInvitations(r.Context(), u.ID)
		out = append(out, row{u, len(is)})
	}
	writeJSON(w, 200, map[string]any{"users": out})
}

func (a *App) adminWishes(w http.ResponseWriter, r *http.Request) {
	ws, _ := a.Store.ListAllWishes(r.Context())
	type row struct {
		domain.Wish
		Slug string `json:"slug"`
	}
	out := []row{}
	for _, x := range ws {
		s := ""
		if inv, err := a.Store.GetInvitation(r.Context(), x.InvitationID); err == nil {
			s = inv.Slug
		}
		out = append(out, row{x, s})
	}
	writeJSON(w, 200, map[string]any{"wishes": out})
}

func (a *App) adminModerate(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Hidden bool `json:"is_hidden"`
	}
	_ = readJSON(r, &in)
	if err := a.Store.SetWishHidden(r.Context(), r.PathValue("wid"), in.Hidden); err != nil {
		a.fail(w, err)
		return
	}
	_ = a.Store.AddAudit(r.Context(), domain.AuditLog{Actor: currentUser(r).Email, Action: "wish.moderate", Target: r.PathValue("wid"), Diff: fmt.Sprintf(`{"is_hidden":%v}`, in.Hidden)})
	writeJSON(w, 200, map[string]bool{"ok": true})
}

func (a *App) adminRefund(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Force bool `json:"force"`
	}
	_ = readJSON(r, &in)
	o, err := a.Pay.Refund(r.Context(), r.PathValue("ref"), currentUser(r).Email, in.Force)
	if err != nil {
		a.fail(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{"order": o})
}

func (a *App) adminSetRole(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Role string `json:"role"`
	}
	_ = readJSON(r, &in)
	valid := false
	for _, x := range domain.Roles {
		valid = valid || x == in.Role
	}
	if !valid {
		writeErr(w, 422, "role tidak dikenal")
		return
	}
	me := currentUser(r)
	if r.PathValue("uid") == me.ID && in.Role != domain.RoleSuperadmin {
		writeErr(w, 422, "superadmin tidak bisa menurunkan role dirinya sendiri")
		return
	}
	if err := a.Store.SetUserRole(r.Context(), r.PathValue("uid"), in.Role); err != nil {
		a.fail(w, err)
		return
	}
	_ = a.Store.AddAudit(r.Context(), domain.AuditLog{Actor: firstNonEmpty(me.Email, me.Phone), Action: "user.role", Target: r.PathValue("uid"), Diff: fmt.Sprintf(`{"role":%q}`, in.Role)})
	writeJSON(w, 200, map[string]bool{"ok": true})
}

func (a *App) adminAudit(w http.ResponseWriter, r *http.Request) {
	l, _ := a.Store.ListAudit(r.Context(), 100)
	if l == nil {
		l = []domain.AuditLog{} // jangan kirim null, .map di klien akan crash
	}
	writeJSON(w, 200, map[string]any{"audit": l})
}
func (a *App) internalPurge(w http.ResponseWriter, r *http.Request) {
	if subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), []byte("Bearer "+a.Cfg.InternalToken)) != 1 {
		writeErr(w, 401, "token internal salah")
		return
	}
	a.Purger.PurgeSlug(r.Context(), r.PathValue("slug"))
	writeJSON(w, 200, map[string]bool{"purged": true})
}

var _ = auth.SessionCookie

// listOrders: riwayat pesanan milik pengguna yang sedang login.
func (a *App) listOrders(w http.ResponseWriter, r *http.Request) {
	os, err := a.Store.ListOrdersByUser(r.Context(), currentUser(r).ID)
	if err != nil {
		a.fail(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{"orders": os})
}

// cancelOrder: pemilik atau staf membatalkan tagihan yang masih pending.
func (a *App) cancelOrder(w http.ResponseWriter, r *http.Request) {
	u := currentUser(r)
	o, err := a.Store.GetOrderByRef(r.Context(), r.PathValue("ref"))
	if err != nil {
		a.fail(w, err)
		return
	}
	if o.UserID != u.ID && !domain.IsStaff(u.Role) {
		writeErr(w, 403, "bukan order Anda")
		return
	}
	out, err := a.Pay.CancelOrder(r.Context(), o.ReferenceID, "pengguna:"+u.ID)
	if err != nil {
		a.fail(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{"order": out})
}

// adminRefundQueue: pembayaran yang sudah diterima tetapi undangannya tidak bisa diaktifkan, perlu refund manual.
func (a *App) adminRefundQueue(w http.ResponseWriter, r *http.Request) {
	logs, err := a.Store.ListAudit(r.Context(), 500)
	if err != nil {
		a.fail(w, err)
		return
	}
	out := []domain.AuditLog{}
	for _, l := range logs {
		if l.Action == "order.paid_invitation_closed" {
			out = append(out, l)
		}
	}
	writeJSON(w, 200, map[string]any{"items": out})
}
