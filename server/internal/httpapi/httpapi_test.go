package httpapi

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"undangan-lirasa/server/internal/auth"
	"undangan-lirasa/server/internal/config"
	"undangan-lirasa/server/internal/domain"
	"undangan-lirasa/server/internal/invitation"
	"undangan-lirasa/server/internal/media"
	"undangan-lirasa/server/internal/payment"
	"undangan-lirasa/server/internal/ratelimit"
	"undangan-lirasa/server/internal/store"
	"undangan-lirasa/server/internal/themes"
)

type nopPurge struct{}

func (nopPurge) PurgeSlug(context.Context, string) {}

func newApp(t *testing.T) (*App, *store.Memory, *payment.Fake) {
	t.Helper()
	st := store.NewMemory()
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	lim := ratelimit.NewMemory()
	fk := payment.NewFake("http://x")
	cfg := config.Config{Env: "development", PublicURL: "http://x", WebDist: t.TempDir(), InviteDist: t.TempDir(), AppDist: t.TempDir()}
	files := ResolveFiles(cfg)
	inv := &invitation.Service{Store: st, Limiter: lim, PhoneKey: make([]byte, 32), Now: time.Now}
	pay := &payment.Service{Store: st, Gateway: fk, Purge: nopPurge{}, Now: time.Now, Log: log, PublicURL: "http://x", APIURL: "http://x"}
	a := &App{Cfg: cfg, Log: log, Store: st, Limiter: lim, Sessions: &auth.Sessions{Secret: []byte("k"), Now: time.Now},
		Inv: inv, Pay: pay, Fake: fk, Cloud: &media.Cloudinary{Now: time.Now}, Purger: nopPurge{}, Now: time.Now, Files: files,
		Codes: &auth.EmailCode{KV: auth.NewMemKV(), Mailer: mailbox, Secret: []byte("k")}}
	for _, th := range themes.Defaults {
		th := th
		_ = st.UpsertTheme(context.Background(), &th)
	}
	return a, st, fk
}

// client membawa cookie sesi + header CSRF.
type client struct {
	h       http.Handler
	cookies []*http.Cookie
	csrf    string
}

func (a *App) as(t *testing.T, st *store.Memory, email, role string) *client {
	u := &domain.User{Email: email, Role: role}
	if err := st.CreateUser(context.Background(), u); err != nil {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	a.Sessions.Issue(w, u.ID, u.SessionVersion)
	c := &client{h: a.Handler(), cookies: w.Result().Cookies()}
	for _, k := range c.cookies {
		if k.Name == auth.CSRFCookie {
			c.csrf = k.Value
		}
	}
	return c
}

func (c *client) do(method, path, body string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	if c != nil {
		for _, k := range c.cookies {
			r.AddCookie(k)
		}
		r.Header.Set(auth.CSRFHeader, c.csrf)
	}
	w := httptest.NewRecorder()
	c.h.ServeHTTP(w, r)
	return w
}

func TestRoles(t *testing.T) {
	a, st, _ := newApp(t)
	cust := a.as(t, st, "klien@contoh.id", domain.RoleCustomer)
	adm := a.as(t, st, "admin@tandang.id", domain.RoleAdmin)
	sup := a.as(t, st, "owner@tandang.id", domain.RoleSuperadmin)

	if w := cust.do("GET", "/api/v1/admin/orders", ""); w.Code != 403 {
		t.Fatalf("customer tidak boleh akses admin: %d", w.Code)
	}
	if w := adm.do("GET", "/api/v1/admin/orders", ""); w.Code != 200 {
		t.Fatalf("admin boleh lihat order: %d", w.Code)
	}
	if w := adm.do("POST", "/api/v1/admin/orders/TDG-X/refund", `{}`); w.Code != 403 {
		t.Fatalf("refund khusus superadmin: %d", w.Code)
	}
	if w := sup.do("POST", "/api/v1/admin/orders/TDG-X/refund", `{}`); w.Code != 404 {
		t.Fatalf("superadmin lolos otorisasi (order tidak ada = 404): %d", w.Code)
	}
	us, _ := st.ListUsers(context.Background())
	var custID, supID string
	for _, u := range us {
		if u.Role == domain.RoleCustomer {
			custID = u.ID
		}
		if u.Role == domain.RoleSuperadmin {
			supID = u.ID
		}
	}
	if w := adm.do("PATCH", "/api/v1/admin/users/"+custID+"/role", `{"role":"admin"}`); w.Code != 403 {
		t.Fatalf("admin tidak boleh mengubah role: %d", w.Code)
	}
	if w := sup.do("PATCH", "/api/v1/admin/users/"+custID+"/role", `{"role":"reseller"}`); w.Code != 200 {
		t.Fatalf("superadmin mengubah role: %d %s", w.Code, w.Body)
	}
	if w := sup.do("PATCH", "/api/v1/admin/users/"+supID+"/role", `{"role":"customer"}`); w.Code != 422 {
		t.Fatalf("superadmin tidak boleh menurunkan diri sendiri: %d", w.Code)
	}
	if w := sup.do("PATCH", "/api/v1/admin/users/"+custID+"/role", `{"role":"raja"}`); w.Code != 422 {
		t.Fatal("role asing harus ditolak")
	}
}

func TestCSRFRequired(t *testing.T) {
	a, st, _ := newApp(t)
	c := a.as(t, st, "klien@contoh.id", domain.RoleCustomer)
	c.csrf = "salah"
	if w := c.do("POST", "/api/v1/invitations", `{"theme":"botanikal"}`); w.Code != 403 {
		t.Fatalf("tanpa CSRF valid harus 403: %d", w.Code)
	}
}

func TestCustomerCannotEditOthers(t *testing.T) {
	a, st, _ := newApp(t)
	c1 := a.as(t, st, "a@contoh.id", domain.RoleCustomer)
	c2 := a.as(t, st, "b@contoh.id", domain.RoleCustomer)
	w := c1.do("POST", "/api/v1/invitations", `{"theme":"botanikal"}`)
	var inv struct{ ID string }
	_ = json.Unmarshal(w.Body.Bytes(), &inv)
	if w := c2.do("GET", "/api/v1/invitations/"+inv.ID, ""); w.Code != 403 {
		t.Fatalf("customer lain harus 403: %d", w.Code)
	}
	if w := c2.do("GET", "/api/v1/invitations/"+inv.ID+"/guests", ""); w.Code != 403 {
		t.Fatalf("daftar tamu orang lain harus 403: %d", w.Code)
	}
}

func TestPublicPagePrivacy(t *testing.T) {
	a, st, _ := newApp(t)
	ctx := context.Background()
	inv, _ := a.Inv.CreateFromTheme(ctx, "botanikal", "")
	g1, _ := a.Inv.AddGuest(ctx, inv, "Bapak Andi Pratama", "0812", "", 2)
	_, _ = a.Inv.AddGuest(ctx, inv, "Ibu Rahasia", "0813", "", 2)
	h := a.Handler()
	get := func(p string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", p, nil))
		return w
	}
	w := get("/" + inv.Slug)
	body := w.Body.String()
	if w.Code != 200 || w.Header().Get("X-Robots-Tag") != "noindex, nofollow" || !strings.Contains(w.Header().Get("Cache-Control"), "s-maxage") {
		t.Fatalf("header salah: %d %v", w.Code, w.Header())
	}
	if !strings.Contains(body, `og:title" content="Undangan Pernikahan Raka &amp; Sekar"`) || strings.Contains(body, "Ibu Rahasia") || strings.Contains(body, "Bapak Andi") {
		t.Fatal("OG harus ada dan data tamu tidak boleh di HTML")
	}
	w = get("/" + inv.Slug + "?to=" + g1.Token)
	if !strings.Contains(w.Body.String(), "Bapak Andi Pratama") || strings.Contains(w.Body.String(), "Ibu Rahasia") || w.Header().Get("Cache-Control") != "private, no-store" {
		t.Fatal("token valid: hanya nama tamu itu, tanpa cache publik")
	}
	w = get("/" + inv.Slug + "?to=" + url.QueryEscape("Nama Karangan"))
	if strings.Contains(w.Body.String(), "Nama Karangan") {
		t.Fatal("?to= bukan token valid tidak boleh menampilkan teks bebas")
	}
	_, _ = st.UpdateInvitation(ctx, inv.ID, func(i *domain.Invitation) error { i.Status = domain.StatusExpired; return nil })
	if w := get("/" + inv.Slug); !strings.Contains(w.Body.String(), "Terima kasih") {
		t.Fatal("expired harus kartu terima kasih")
	}
}

func TestWebhookEndToEnd(t *testing.T) {
	a, st, fk := newApp(t)
	c := a.as(t, st, "klien@contoh.id", domain.RoleCustomer)
	w := c.do("POST", "/api/v1/invitations", `{"theme":"kawung-emas"}`)
	var inv struct{ ID, Slug string }
	_ = json.Unmarshal(w.Body.Bytes(), &inv)
	w = c.do("POST", "/api/v1/orders", `{"invitation_id":"`+inv.ID+`","package":"signature"}`)
	var res struct{ Order domain.Order }
	_ = json.Unmarshal(w.Body.Bytes(), &res)
	if w.Code != 201 || res.Order.Amount != 249000 {
		t.Fatalf("order: %d %s", w.Code, w.Body)
	}
	cb := "trx_id=" + res.Order.GatewayRef + "&reference_id=" + res.Order.ReferenceID + "&status=berhasil&status_code=1&amount=249000"
	post := func() int {
		r := httptest.NewRequest("POST", "/api/v1/webhooks/ipaymu", strings.NewReader(cb))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		r.Header.Set("X-Signature", payment.Sign("POST", "", []byte(cb), a.Cfg.IPaymuAPIKey))
		w := httptest.NewRecorder()
		a.Handler().ServeHTTP(w, r)
		return w.Code
	}
	if post() != 200 {
		t.Fatal("webhook harus 200")
	}
	got, _ := st.GetInvitation(context.Background(), inv.ID)
	if got.Status != domain.StatusPendingPayment {
		t.Fatal("callback tanpa lunas di iPaymu tidak boleh mengaktifkan")
	}
	fk.SetStatus(res.Order.GatewayRef, 1)
	cb = strings.Replace(cb, "status_code=1", "status_code=1&x=2", 1) // retry dengan payload sedikit beda, key sama
	_ = post()
	r2 := httptest.NewRequest("GET", "/api/v1/orders/"+res.Order.ReferenceID, nil)
	_ = r2
	w = c.do("GET", "/api/v1/orders/"+res.Order.ReferenceID, "")
	got, _ = st.GetInvitation(context.Background(), inv.ID)
	if got.Status != domain.StatusActive {
		t.Fatalf("halaman status/polling harus mengaktifkan setelah lunas: %s %s", got.Status, w.Body)
	}
}

func TestThemeRegistryCRUD(t *testing.T) {
	a, st, _ := newApp(t)
	adm := a.as(t, st, "admin@tandang.id", domain.RoleAdmin)
	sup := a.as(t, st, "owner@tandang.id", domain.RoleSuperadmin)
	cust := a.as(t, st, "klien@contoh.id", domain.RoleCustomer)

	body := `{"slug":"melati-putih","name":"Melati Putih","collection":"Kertas","tier":"essentials","layout":"botanikal","active":true,"sort":1,
	  "palettes":[{"key":"putih","label":"Putih","vars":{"--paper":"#FFFFFF","--accent":"#7A5C3E"}}]}`
	if w := cust.do("POST", "/api/v1/admin/themes", body); w.Code != 403 {
		t.Fatal("customer tidak boleh menambah tema")
	}
	if w := adm.do("POST", "/api/v1/admin/themes", body); w.Code != 201 {
		t.Fatalf("admin menambah tema: %d %s", w.Code, w.Body)
	}
	if w := adm.do("POST", "/api/v1/admin/themes", body); w.Code != 409 {
		t.Fatal("slug ganda harus 409")
	}
	bad := strings.Replace(body, `"#FFFFFF"`, `"red;background:url(x)"`, 1)
	if w := adm.do("PUT", "/api/v1/admin/themes/melati-putih", bad); w.Code != 422 {
		t.Fatalf("nilai CSS berbahaya harus ditolak: %d", w.Code)
	}
	if w := adm.do("PUT", "/api/v1/admin/themes/melati-putih", strings.Replace(body, `"botanikal"`, `"tidak-ada"`, 1)); w.Code != 422 {
		t.Fatal("layout yang tidak ada di build harus ditolak")
	}
	// Tema baru langsung bisa dipakai customer.
	w := cust.do("POST", "/api/v1/invitations", `{"theme":"melati-putih"}`)
	var inv struct{ ID, Slug, Palette string }
	_ = json.Unmarshal(w.Body.Bytes(), &inv)
	if w.Code != 201 || inv.Palette != "putih" {
		t.Fatalf("buat undangan dari tema baru: %d %s", w.Code, w.Body)
	}
	// Halaman publik memakai layout + variabel palet dari registry.
	pw := httptest.NewRecorder()
	a.Handler().ServeHTTP(pw, httptest.NewRequest("GET", "/"+inv.Slug, nil))
	if !strings.Contains(pw.Body.String(), `"vars":{"--accent":"#7A5C3E","--paper":"#FFFFFF"}`) || !strings.Contains(pw.Body.String(), `"theme":"botanikal"`) {
		t.Fatal("palet registry tidak diterapkan di halaman publik")
	}
	// Dipakai undangan: tidak boleh dihapus, hanya dinonaktifkan.
	if w := adm.do("DELETE", "/api/v1/admin/themes/melati-putih", ""); w.Code != 403 {
		t.Fatal("hapus tema khusus superadmin")
	}
	if w := sup.do("DELETE", "/api/v1/admin/themes/melati-putih", ""); w.Code != 409 {
		t.Fatalf("tema terpakai harus 409: %d", w.Code)
	}
	if w := adm.do("PUT", "/api/v1/admin/themes/melati-putih", strings.Replace(body, `"active":true`, `"active":false`, 1)); w.Code != 200 {
		t.Fatal("nonaktifkan")
	}
	var pub struct{ Themes []domain.Theme }
	_ = json.Unmarshal(cust.do("GET", "/api/v1/themes", "").Body.Bytes(), &pub)
	for _, th := range pub.Themes {
		if th.Slug == "melati-putih" {
			t.Fatal("tema nonaktif tidak boleh muncul di katalog")
		}
	}
	if w := cust.do("POST", "/api/v1/invitations", `{"theme":"melati-putih"}`); w.Code != 422 {
		t.Fatal("tema nonaktif tidak bisa dipakai untuk undangan baru")
	}
	pw = httptest.NewRecorder()
	a.Handler().ServeHTTP(pw, httptest.NewRequest("GET", "/"+inv.Slug, nil))
	if pw.Code != 200 {
		t.Fatal("undangan lama tetap tampil walau temanya nonaktif")
	}
	// Tema yang tidak dipakai bisa dihapus permanen oleh superadmin.
	_ = adm.do("POST", "/api/v1/admin/themes", strings.Replace(body, "melati-putih", "uji-hapus", 1))
	if w := sup.do("DELETE", "/api/v1/admin/themes/uji-hapus", ""); w.Code != 200 {
		t.Fatalf("hapus: %d %s", w.Code, w.Body)
	}
}

func TestChangeThemeNoDeadlock(t *testing.T) {
	a, st, _ := newApp(t)
	c := a.as(t, st, "klien@contoh.id", domain.RoleCustomer)
	w := c.do("POST", "/api/v1/invitations", `{"theme":"botanikal"}`)
	var inv struct{ ID string }
	_ = json.Unmarshal(w.Body.Bytes(), &inv)
	done := make(chan int, 1)
	go func() {
		done <- c.do("PATCH", "/api/v1/invitations/"+inv.ID, `{"theme":"mewah","palette":"hijau"}`).Code
	}()
	select {
	case code := <-done:
		if code != 200 {
			t.Fatalf("ganti tema: %d", code)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("deadlock saat ganti tema")
	}
	if w := c.do("PATCH", "/api/v1/invitations/"+inv.ID, `{"theme":"tidak-ada"}`); w.Code != 422 {
		t.Fatalf("tema asing: %d", w.Code)
	}
}

func TestThemeOrnaments(t *testing.T) {
	a, st, _ := newApp(t)
	adm := a.as(t, st, "admin@tandang.id", domain.RoleAdmin)
	base := `{"slug":"kenanga","name":"Kenanga","collection":"Kertas","tier":"essentials","layout":"botanikal","active":true,
	  "palettes":[{"key":"utama","label":"Utama","vars":{}}],"ornaments":%s}`
	ok := `{"cover_main":"https://res.cloudinary.com/demo/image/upload/e_background_removal/e_trim/c_scale,w_640/f_webp/q_auto:good/tandang/ornamen/src/melati"}`
	if w := adm.do("POST", "/api/v1/admin/themes", fmt.Sprintf(base, ok)); w.Code != 201 {
		t.Fatalf("ornamen valid: %d %s", w.Code, w.Body)
	}
	for _, bad := range []string{
		`{"cover_main":"https://evil.example.com/x.png"}`,
		`{"cover_main":"javascript:alert(1)"}`,
		`{"latar":"https://res.cloudinary.com/demo/image/upload/x.png"}`,
	} {
		if w := adm.do("PUT", "/api/v1/admin/themes/kenanga", fmt.Sprintf(base, bad)); w.Code != 422 {
			t.Fatalf("ornamen %s harus ditolak: %d", bad, w.Code)
		}
	}
	c := a.as(t, st, "klien@contoh.id", domain.RoleCustomer)
	w := c.do("POST", "/api/v1/invitations", `{"theme":"kenanga"}`)
	var inv struct{ Slug string }
	_ = json.Unmarshal(w.Body.Bytes(), &inv)
	pw := httptest.NewRecorder()
	a.Handler().ServeHTTP(pw, httptest.NewRequest("GET", "/"+inv.Slug, nil))
	if !strings.Contains(pw.Body.String(), `"ornaments":{"cover_main":"https://res.cloudinary.com/demo/`) || !strings.Contains(pw.Body.String(), `rel="preload" as="image"`) {
		t.Fatal("ornamen foto harus dikirim ke halaman publik dan di-preload")
	}
}

func TestDeletedDraftDisappearsFromList(t *testing.T) {
	a, st, _ := newApp(t)
	c := a.as(t, st, "hapus@contoh.id", domain.RoleCustomer)
	w := c.do("POST", "/api/v1/invitations", `{"theme":"kawung-emas"}`)
	var inv struct{ ID string }
	_ = json.Unmarshal(w.Body.Bytes(), &inv)
	if w := c.do("DELETE", "/api/v1/invitations/"+inv.ID, ""); w.Code != 200 {
		t.Fatalf("hapus: %d %s", w.Code, w.Body)
	}
	var list struct{ Invitations []struct{ ID string } }
	w = c.do("GET", "/api/v1/invitations", "")
	_ = json.Unmarshal(w.Body.Bytes(), &list)
	for _, x := range list.Invitations {
		if x.ID == inv.ID {
			t.Fatal("undangan yang dihapus tidak boleh tampil di daftar")
		}
	}
}

func TestCreateInvitationRequiresLogin(t *testing.T) {
	a, _, _ := newApp(t)
	var anon *client
	r := httptest.NewRequest("POST", "/api/v1/invitations", strings.NewReader(`{"theme":"kawung-emas"}`))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	a.Handler().ServeHTTP(w, r)
	_ = anon
	if w.Code != 401 {
		t.Fatalf("tanpa login harus 401, dapat %d %s", w.Code, w.Body)
	}
}

func TestDeletePaidInvitationIsArchived(t *testing.T) {
	a, st, _ := newApp(t)
	c := a.as(t, st, "arsip@contoh.id", domain.RoleCustomer)
	w := c.do("POST", "/api/v1/invitations", `{"theme":"kawung-emas"}`)
	var inv struct{ ID string }
	_ = json.Unmarshal(w.Body.Bytes(), &inv)
	paid := time.Now()
	_, _ = st.UpdateInvitation(context.Background(), inv.ID, func(i *domain.Invitation) error {
		i.Status = domain.StatusExpired
		i.FirstPaidAt = &paid
		return nil
	})
	if w := c.do("DELETE", "/api/v1/invitations/"+inv.ID, ""); w.Code != 200 {
		t.Fatalf("hapus: %d %s", w.Code, w.Body)
	}
	got, _ := st.GetInvitation(context.Background(), inv.ID)
	if got.Status != domain.StatusArchived {
		t.Fatalf("pernah dibayar harus diarsipkan, dapat %s", got.Status)
	}
}

func TestOrderHistoryCancelAndRefundQueue(t *testing.T) {
	a, st, _ := newApp(t)
	c := a.as(t, st, "riwayat@contoh.id", domain.RoleCustomer)
	other := a.as(t, st, "lain@contoh.id", domain.RoleCustomer)
	adm := a.as(t, st, "adm@contoh.id", domain.RoleAdmin)
	w := c.do("POST", "/api/v1/invitations", `{"theme":"kawung-emas"}`)
	var inv struct{ ID string }
	_ = json.Unmarshal(w.Body.Bytes(), &inv)
	w = c.do("POST", "/api/v1/orders", `{"invitation_id":"`+inv.ID+`","package":"signature"}`)
	var res struct{ Order domain.Order }
	_ = json.Unmarshal(w.Body.Bytes(), &res)

	var list struct{ Orders []domain.Order }
	w = c.do("GET", "/api/v1/orders", "")
	_ = json.Unmarshal(w.Body.Bytes(), &list)
	if w.Code != 200 || len(list.Orders) != 1 {
		t.Fatalf("riwayat: %d %s", w.Code, w.Body)
	}
	w = other.do("GET", "/api/v1/orders", "")
	list.Orders = nil
	_ = json.Unmarshal(w.Body.Bytes(), &list)
	if len(list.Orders) != 0 {
		t.Fatal("riwayat tidak boleh bocor ke pengguna lain")
	}
	if w := other.do("POST", "/api/v1/orders/"+res.Order.ReferenceID+"/cancel", `{}`); w.Code != 403 {
		t.Fatalf("batal order orang lain harus 403: %d", w.Code)
	}
	if w := c.do("POST", "/api/v1/orders/"+res.Order.ReferenceID+"/cancel", `{}`); w.Code != 200 {
		t.Fatalf("batal: %d %s", w.Code, w.Body)
	}
	if w := c.do("POST", "/api/v1/orders/"+res.Order.ReferenceID+"/cancel", `{}`); w.Code != 422 {
		t.Fatalf("batal ulang harus 422: %d", w.Code)
	}
	if w := c.do("GET", "/api/v1/admin/refund-queue", ""); w.Code != 403 {
		t.Fatalf("antrean refund khusus staf: %d", w.Code)
	}
	if w := adm.do("GET", "/api/v1/admin/refund-queue", ""); w.Code != 200 {
		t.Fatalf("admin boleh lihat antrean: %d", w.Code)
	}
}

func TestLogoutAlwaysClearsCookiesEvenWithBadCSRF(t *testing.T) {
	a, st, _ := newApp(t)
	c := a.as(t, st, "keluar@contoh.id", domain.RoleCustomer)
	c.csrf = "token-salah"
	w := c.do("POST", "/api/v1/auth/logout", `{}`)
	if w.Code != 200 {
		t.Fatalf("logout harus 200 walau CSRF salah: %d %s", w.Code, w.Body)
	}
	cleared := 0
	for _, ck := range w.Result().Cookies() {
		if ck.MaxAge < 0 {
			cleared++
		}
	}
	if cleared < 2 {
		t.Fatalf("cookie sesi dan CSRF harus dihapus, terhapus %d", cleared)
	}
}

func TestDeleteInvitationRemovesUnpaidOrdersKeepsPaid(t *testing.T) {
	a, st, _ := newApp(t)
	c := a.as(t, st, "bersih@contoh.id", domain.RoleCustomer)
	w := c.do("POST", "/api/v1/invitations", `{"theme":"kawung-emas"}`)
	var inv struct{ ID string }
	_ = json.Unmarshal(w.Body.Bytes(), &inv)
	w = c.do("POST", "/api/v1/orders", `{"invitation_id":"`+inv.ID+`","package":"signature"}`)
	var res struct{ Order domain.Order }
	_ = json.Unmarshal(w.Body.Bytes(), &res)
	ctx := context.Background()
	paid := &domain.Order{ReferenceID: "TDG-PAID-1", InvitationID: inv.ID, UserID: res.Order.UserID, Package: domain.PkgSignature, Kind: "new", Amount: 1, Status: domain.OrderPaid, ExpiresAt: time.Now()}
	if err := st.CreateOrder(ctx, paid); err != nil {
		t.Fatal(err)
	}
	if w := c.do("DELETE", "/api/v1/invitations/"+inv.ID, ""); w.Code != 200 {
		t.Fatalf("hapus: %d %s", w.Code, w.Body)
	}
	if _, err := st.GetOrderByRef(ctx, res.Order.ReferenceID); err == nil {
		t.Fatal("order pending harus ikut terhapus")
	}
	if _, err := st.GetOrderByRef(ctx, "TDG-PAID-1"); err != nil {
		t.Fatalf("order lunas harus tetap ada: %v", err)
	}
}

func TestGetOrderWithoutInvitationDoesNotPanic(t *testing.T) {
	a, st, _ := newApp(t)
	c := a.as(t, st, "yatim@contoh.id", domain.RoleCustomer)
	u, err := st.FindUser(context.Background(), "yatim@contoh.id", "")
	if err != nil {
		t.Fatal(err)
	}
	o := &domain.Order{ReferenceID: "LRS-YATIM", UserID: u.ID, InvitationID: store.NewID(), Package: domain.PkgSignature,
		Kind: "new", Amount: 249000, Status: domain.OrderPaid, CreatedAt: time.Now(), ExpiresAt: time.Now().Add(time.Hour)}
	if err := st.CreateOrder(context.Background(), o); err != nil {
		t.Fatal(err)
	}
	w := c.do("GET", "/api/v1/orders/"+o.ReferenceID, "")
	if w.Code != 404 {
		t.Fatalf("order tanpa undangan harus 404, dapat %d %s", w.Code, w.Body)
	}
}

func TestLinkPreviewImage(t *testing.T) {
	a, st, _ := newApp(t)
	ctx := context.Background()
	_ = os.MkdirAll(filepath.Join(a.Cfg.WebDist, "og", "tema"), 0o755)
	_ = os.WriteFile(filepath.Join(a.Cfg.WebDist, "og", "tema", "mewah.jpg"), []byte("jpg"), 0o644)
	inv, _ := a.Inv.CreateFromTheme(ctx, "mewah", "")
	g, _ := a.Inv.AddGuest(ctx, inv, "Pak Andi", "", "", 2)
	anon := &client{h: a.Handler()}
	for _, p := range []string{"/" + inv.Slug, "/" + inv.Slug + "?to=" + g.Token} {
		if b := anon.do("GET", p, "").Body.String(); !strings.Contains(b, `og:image" content="`+a.Cfg.PublicURL+`/og/tema/mewah.jpg"`) {
			t.Fatalf("tanpa cover, pratinjau link harus gambar tema (%s)", p)
		}
	}
	_, _ = st.UpdateInvitation(ctx, inv.ID, func(i *domain.Invitation) error {
		var m map[string]any
		_ = json.Unmarshal(i.Content, &m)
		m["cover"] = map[string]any{"public_id": "lirasa/cover-uji"}
		i.Content, _ = json.Marshal(m)
		return nil
	})
	if b := anon.do("GET", "/"+inv.Slug+"?to="+g.Token, "").Body.String(); !strings.Contains(b, "lirasa/cover-uji") || strings.Contains(b, "og/tema/mewah.jpg") {
		t.Fatal("dengan cover, pratinjau link harus foto cover")
	}
}

func TestUpdateGuestAllFields(t *testing.T) {
	a, st, _ := newApp(t)
	c := a.as(t, st, "klien@contoh.id", domain.RoleCustomer)
	w := c.do("POST", "/api/v1/invitations", `{"theme":"botanikal"}`)
	var inv struct{ ID string }
	_ = json.Unmarshal(w.Body.Bytes(), &inv)
	w = c.do("POST", "/api/v1/invitations/"+inv.ID+"/guests", `{"name":"Budi","phone":"0812 1111 2222","group":"Kantor","pax_quota":2}`)
	var add struct{ Guest domain.Guest }
	_ = json.Unmarshal(w.Body.Bytes(), &add)
	gp := "/api/v1/invitations/" + inv.ID + "/guests/" + add.Guest.ID
	if w := c.do("PATCH", gp, `{"name":"Budi Santoso","phone":"0813 9999 8888","group":"Keluarga","pax_quota":4}`); w.Code != 200 {
		t.Fatalf("ubah tamu: %d %s", w.Code, w.Body)
	}
	list := func() map[string]any {
		var out struct{ Guests []map[string]any }
		_ = json.Unmarshal(c.do("GET", "/api/v1/invitations/"+inv.ID+"/guests", "").Body.Bytes(), &out)
		return out.Guests[0]
	}
	g := list()
	if g["name"] != "Budi Santoso" || g["group"] != "Keluarga" || g["pax_quota"] != float64(4) || !strings.HasPrefix(g["phone"].(string), "62813") {
		t.Fatalf("isian tidak tersimpan: %v", g)
	}
	// Tanpa field phone, nomor tetap; pax di luar 1..20 ditolak.
	if w := c.do("PATCH", gp, `{"group":"Teman"}`); w.Code != 200 || !strings.HasPrefix(list()["phone"].(string), "62813") {
		t.Fatalf("nomor harus tetap bila tidak dikirim: %d", w.Code)
	}
	if w := c.do("PATCH", gp, `{"pax_quota":0}`); w.Code != 422 {
		t.Fatalf("kuota 0 harus ditolak: %d", w.Code)
	}
	// Setelah link dibuka: nama terkunci, isian lain tetap bisa.
	gs, _ := st.ListGuests(context.Background(), inv.ID)
	_ = st.MarkGuestOpened(context.Background(), gs[0].ID)
	if w := c.do("PATCH", gp, `{"name":"Orang Lain"}`); w.Code != 409 {
		t.Fatalf("ganti nama setelah dibuka harus 409: %d", w.Code)
	}
	if w := c.do("PATCH", gp, `{"name":"Budi Santoso","pax_quota":3,"phone":""}`); w.Code != 200 || (list()["phone"] != nil && list()["phone"] != "") {
		t.Fatalf("isian lain setelah dibuka harus bisa: %d %s", w.Code, w.Body)
	}
}

func TestSalamSampaiKeHalaman(t *testing.T) {
	a, st, _ := newApp(t)
	ctx := context.Background()
	inv, _ := a.Inv.CreateFromTheme(ctx, "kawung-emas", "")
	_, _ = st.UpdateInvitation(ctx, inv.ID, func(i *domain.Invitation) error {
		var m map[string]any
		_ = json.Unmarshal(i.Content, &m)
		m["salam"], m["salam_penutup"] = "Om Swastiastu", ""
		i.Content, _ = json.Marshal(m)
		return nil
	})
	b := (&client{h: a.Handler()}).do("GET", "/"+inv.Slug, "").Body.String()
	if !strings.Contains(b, `"salam":"Om Swastiastu"`) || !strings.Contains(b, `"salam_penutup":""`) {
		t.Fatal("salam pembuka dan penutup (termasuk kosong) harus sampai ke halaman undangan")
	}
}

func TestMidtransWebhookEndToEnd(t *testing.T) {
	a, st, _ := newApp(t)
	mt := payment.NewFakeMidtrans("http://x")
	a.Pay.Midtrans, a.Pay.Active, a.FakeMidtrans = mt, payment.GatewayMidtrans, mt
	c := a.as(t, st, "klien@contoh.id", domain.RoleCustomer)
	w := c.do("POST", "/api/v1/invitations", `{"theme":"kawung-emas"}`)
	var inv struct{ ID, Slug string }
	_ = json.Unmarshal(w.Body.Bytes(), &inv)
	w = c.do("POST", "/api/v1/orders", `{"invitation_id":"`+inv.ID+`","package":"signature"}`)
	var res struct{ Order domain.Order }
	_ = json.Unmarshal(w.Body.Bytes(), &res)
	if w.Code != 201 || res.Order.Gateway != payment.GatewayMidtrans || res.Order.PaymentURL == "" {
		t.Fatalf("order: %d %s", w.Code, w.Body)
	}
	post := func(body []byte) int {
		r := httptest.NewRequest("POST", "/api/v1/webhooks/midtrans", strings.NewReader(string(body)))
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		a.Handler().ServeHTTP(w, r)
		return w.Code
	}
	n := mt.SetStatus(res.Order.ReferenceID, "settlement", "accept")
	bad := *n
	bad.SignatureKey = strings.Repeat("0", 128)
	b, _ := json.Marshal(bad)
	if code := post(b); code != 401 {
		t.Fatalf("signature salah harus 401, dapat %d", code)
	}
	if got, _ := st.GetInvitation(context.Background(), inv.ID); got.Status == domain.StatusActive {
		t.Fatal("notifikasi palsu tidak boleh mengaktifkan")
	}
	// Tombol tes di dashboard Midtrans: order tidak dikenal, signature benar, dijawab 200.
	unknown := &payment.MidtransNotification{OrderID: "tes-123", StatusCode: "200", GrossAmount: "10000.00", TransactionStatus: "settlement",
		SignatureKey: payment.MidtransSignature("tes-123", "200", "10000.00", payment.FakeServerKey)}
	b, _ = json.Marshal(unknown)
	if code := post(b); code != 200 {
		t.Fatalf("order tidak dikenal harus 200, dapat %d", code)
	}
	b, _ = json.Marshal(n)
	if code := post(b); code != 200 {
		t.Fatalf("notifikasi asli harus 200, dapat %d", code)
	}
	if got, _ := st.GetInvitation(context.Background(), inv.ID); got.Status != domain.StatusActive {
		t.Fatalf("undangan harus aktif: %s", got.Status)
	}
	if code := post([]byte(`{}`)); code != 400 {
		t.Fatalf("body kosong harus 400, dapat %d", code)
	}
}

func TestFakeMidtransSimulatorPage(t *testing.T) {
	a, st, _ := newApp(t)
	mt := payment.NewFakeMidtrans("http://x")
	a.Pay.Midtrans, a.Pay.Active, a.FakeMidtrans = mt, payment.GatewayMidtrans, mt
	c := a.as(t, st, "klien2@contoh.id", domain.RoleCustomer)
	w := c.do("POST", "/api/v1/invitations", `{"theme":"kawung-emas"}`)
	var inv struct{ ID string }
	_ = json.Unmarshal(w.Body.Bytes(), &inv)
	w = c.do("POST", "/api/v1/orders", `{"invitation_id":"`+inv.ID+`","package":"signature"}`)
	var res struct{ Order domain.Order }
	_ = json.Unmarshal(w.Body.Bytes(), &res)
	ref := res.Order.ReferenceID
	if w = c.do("GET", "/dev/midtrans/"+ref, ""); w.Code != 200 || !strings.Contains(w.Body.String(), ref) {
		t.Fatalf("halaman simulator: %d", w.Code)
	}
	r := httptest.NewRequest("POST", "/dev/midtrans/"+ref, strings.NewReader("act=settlement"))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rw := httptest.NewRecorder()
	a.Handler().ServeHTTP(rw, r)
	if rw.Code != 303 {
		t.Fatalf("simulator harus redirect, %d", rw.Code)
	}
	if got, _ := st.GetOrderByRef(context.Background(), ref); got.Status != domain.OrderPaid {
		t.Fatalf("simulator bayar harus melunasi: %s", got.Status)
	}
}

func TestTripayWebhookEndToEnd(t *testing.T) {
	a, st, _ := newApp(t)
	tp := payment.NewFakeTripay("http://x")
	a.Pay.Tripay, a.Pay.Active, a.FakeTripay = tp, payment.GatewayTripay, tp
	c := a.as(t, st, "klien@contoh.id", domain.RoleCustomer)
	w := c.do("POST", "/api/v1/invitations", `{"theme":"kawung-emas"}`)
	var inv struct{ ID string }
	_ = json.Unmarshal(w.Body.Bytes(), &inv)
	w = c.do("POST", "/api/v1/orders", `{"invitation_id":"`+inv.ID+`","package":"signature"}`)
	var res struct{ Order domain.Order }
	_ = json.Unmarshal(w.Body.Bytes(), &res)
	if w.Code != 201 || res.Order.Gateway != payment.GatewayTripay {
		t.Fatalf("order: %d %s", w.Code, w.Body)
	}
	post := func(body []byte, sig string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("POST", "/api/v1/webhooks/tripay", strings.NewReader(string(body)))
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("X-Callback-Signature", sig)
		r.Header.Set("X-Callback-Event", "payment_status")
		rw := httptest.NewRecorder()
		a.Handler().ServeHTTP(rw, r)
		return rw
	}
	raw, sig := tp.SetStatus(res.Order.GatewayRef, "PAID")
	if rw := post(raw, strings.Repeat("0", 64)); rw.Code != 401 {
		t.Fatalf("signature salah harus 401, %d", rw.Code)
	}
	unknown := []byte(`{"reference":"DEV-X","merchant_ref":"TDG-TIDAK-ADA","status":"PAID"}`)
	if rw := post(unknown, payment.TripayCallbackSignature(unknown, payment.FakeTripayPrivateKey)); rw.Code != 200 {
		t.Fatalf("order tidak dikenal harus 200, %d", rw.Code)
	}
	if rw := post(raw, sig); rw.Code != 200 || !strings.Contains(rw.Body.String(), `"success":true`) {
		t.Fatalf("callback asli: %d %s", rw.Code, rw.Body)
	}
	if got, _ := st.GetInvitation(context.Background(), inv.ID); got.Status != domain.StatusActive {
		t.Fatalf("undangan harus aktif: %s", got.Status)
	}
}

func TestInternationalCardCheckout(t *testing.T) {
	a, st, _ := newApp(t)
	anon := a.as(t, st, "tamu@contoh.id", domain.RoleCustomer)
	var pk struct {
		Payment struct {
			Gateway  string `json:"gateway"`
			CardIntl bool   `json:"card_intl"`
		} `json:"payment"`
	}
	_ = json.Unmarshal(anon.do("GET", "/api/v1/packages", "").Body.Bytes(), &pk)
	if pk.Payment.CardIntl {
		t.Fatal("tanpa Midtrans, pilihan luar negeri tidak boleh tampil")
	}
	c := a.as(t, st, "klien@contoh.id", domain.RoleCustomer)
	w := c.do("POST", "/api/v1/invitations", `{"theme":"kawung-emas"}`)
	var inv struct{ ID string }
	_ = json.Unmarshal(w.Body.Bytes(), &inv)
	if w = c.do("POST", "/api/v1/orders", `{"invitation_id":"`+inv.ID+`","package":"signature","international":true}`); w.Code != 422 {
		t.Fatalf("kartu internasional tanpa Midtrans harus 422, %d %s", w.Code, w.Body)
	}

	mt := payment.NewFakeMidtrans("http://x")
	tp := payment.NewFakeTripay("http://x")
	a.Pay.Midtrans, a.Pay.Tripay, a.Pay.Active, a.FakeMidtrans, a.FakeTripay = mt, tp, "", mt, tp
	_ = json.Unmarshal(anon.do("GET", "/api/v1/packages", "").Body.Bytes(), &pk)
	if pk.Payment.Gateway != payment.GatewayTripay || !pk.Payment.CardIntl {
		t.Fatalf("bawaan harus Tripay dan kartu internasional tersedia: %+v", pk.Payment)
	}
	w = c.do("POST", "/api/v1/orders", `{"invitation_id":"`+inv.ID+`","package":"signature","international":true}`)
	var res struct{ Order domain.Order }
	_ = json.Unmarshal(w.Body.Bytes(), &res)
	if w.Code != 201 || res.Order.Gateway != payment.GatewayMidtransCard || !mt.CardOnly(res.Order.ReferenceID) {
		t.Fatalf("order kartu internasional: %d %s", w.Code, w.Body)
	}
	n := mt.SetStatus(res.Order.ReferenceID, "settlement", "accept")
	b, _ := json.Marshal(n)
	r := httptest.NewRequest("POST", "/api/v1/webhooks/midtrans", strings.NewReader(string(b)))
	r.Header.Set("Content-Type", "application/json")
	rw := httptest.NewRecorder()
	a.Handler().ServeHTTP(rw, r)
	if rw.Code != 200 {
		t.Fatalf("notifikasi Midtrans untuk tagihan kartu harus 200, %d", rw.Code)
	}
	if got, _ := st.GetInvitation(context.Background(), inv.ID); got.Status != domain.StatusActive {
		t.Fatalf("undangan harus aktif setelah kartu lunas: %s", got.Status)
	}
}
