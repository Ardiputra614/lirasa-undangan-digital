package httpapi

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"sync"
	"testing"

	"golang.org/x/crypto/bcrypt"
	"undangan-lirasa/server/internal/auth"
	"undangan-lirasa/server/internal/domain"
	"undangan-lirasa/server/internal/store"
)

// mailbox menangkap email agar kode bisa dibaca test.
type fakeMail struct {
	mu   sync.Mutex
	last map[string]string
}

func (f *fakeMail) Send(_ context.Context, to, _, body string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.last == nil {
		f.last = map[string]string{}
	}
	f.last[to] = regexp.MustCompile(`\d{6}`).FindString(body)
	return nil
}
func (f *fakeMail) code(to string) string { f.mu.Lock(); defer f.mu.Unlock(); return f.last[to] }

var mailbox = &fakeMail{}

func init() { auth.BcryptCost = bcrypt.MinCost }

func post(h http.Handler, path, body string) *httptest.ResponseRecorder {
	return postFrom(h, "203.0.113.9", path, body)
}

// postFrom: permintaan lewat nginx di server yang sama, dari pengunjung beralamat ip.
func postFrom(h http.Handler, ip, path, body string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	r := httptest.NewRequest("POST", path, strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	r.RemoteAddr = "127.0.0.1:1234"
	r.Header.Set("X-Real-IP", ip)
	h.ServeHTTP(w, r)
	return w
}

func TestEmailPasswordFlow(t *testing.T) {
	a, _, _ := newApp(t)
	h := a.Handler()
	email := "Sari@Contoh.ID"

	if w := post(h, "/api/v1/auth/register", `{"name":"Sari","email":"`+email+`","password":"pendek"}`); w.Code != 422 {
		t.Fatalf("kata sandi pendek harus 422: %d", w.Code)
	}
	if w := post(h, "/api/v1/auth/register", `{"name":"Sari","email":"bukan-email","password":"rahasia-panjang"}`); w.Code != 422 {
		t.Fatalf("email tidak valid harus 422: %d", w.Code)
	}
	if w := post(h, "/api/v1/auth/register", `{"name":"Sari","email":"`+email+`","password":"rahasia-panjang"}`); w.Code != 200 {
		t.Fatalf("daftar: %d %s", w.Code, w.Body)
	}
	code := mailbox.code("sari@contoh.id")
	if len(code) != 6 {
		t.Fatalf("kode tidak terkirim: %q", code)
	}
	// Belum verifikasi: login ditolak 403 + next=verify.
	if w := post(h, "/api/v1/auth/login", `{"email":"sari@contoh.id","password":"rahasia-panjang"}`); w.Code != 403 || !strings.Contains(w.Body.String(), "verify") {
		t.Fatalf("login sebelum verifikasi: %d %s", w.Code, w.Body)
	}
	code = mailbox.code("sari@contoh.id") // login mengirim kode baru, kode lama tidak berlaku
	if w := post(h, "/api/v1/auth/verify", `{"email":"sari@contoh.id","code":"000000","password":"rahasia-panjang"}`); w.Code != 422 {
		t.Fatalf("kode salah harus 422: %d", w.Code)
	}
	w := post(h, "/api/v1/auth/verify", `{"email":"sari@contoh.id","code":"`+code+`","password":"rahasia-panjang"}`)
	if w.Code != 200 || len(w.Result().Cookies()) == 0 {
		t.Fatalf("verifikasi: %d %s", w.Code, w.Body)
	}
	if strings.Contains(w.Body.String(), "password") || strings.Contains(w.Body.String(), "$2a$") {
		t.Fatal("hash kata sandi bocor ke respons")
	}
	// Kode sekali pakai.
	if w := post(h, "/api/v1/auth/verify", `{"email":"sari@contoh.id","code":"`+code+`","password":"rahasia-panjang"}`); w.Code != 422 {
		t.Fatalf("kode dipakai ulang harus ditolak: %d", w.Code)
	}
	if w := post(h, "/api/v1/auth/login", `{"email":"sari@contoh.id","password":"salah-sandi"}`); w.Code != 401 {
		t.Fatalf("sandi salah: %d", w.Code)
	}
	// Email tak terdaftar: pesan sama persis dengan sandi salah (anti enumerasi).
	w1 := post(h, "/api/v1/auth/login", `{"email":"sari@contoh.id","password":"salah-sandi"}`)
	w2 := post(h, "/api/v1/auth/login", `{"email":"tidakada@contoh.id","password":"salah-sandi"}`)
	if w1.Code != w2.Code || w1.Body.String() != w2.Body.String() {
		t.Fatalf("respons berbeda: %s vs %s", w1.Body, w2.Body)
	}
	if w := post(h, "/api/v1/auth/login", `{"email":"SARI@contoh.id","password":"rahasia-panjang"}`); w.Code != 200 {
		t.Fatalf("login: %d %s", w.Code, w.Body)
	}
	// Lupa sandi → reset → login dengan sandi baru.
	post(h, "/api/v1/auth/forgot", `{"email":"sari@contoh.id"}`)
	rc := mailbox.code("sari@contoh.id")
	if w := post(h, "/api/v1/auth/reset", `{"email":"sari@contoh.id","code":"`+rc+`","password":"sandi-baru-123"}`); w.Code != 200 {
		t.Fatalf("reset: %d %s", w.Code, w.Body)
	}
	if w := post(h, "/api/v1/auth/login", `{"email":"sari@contoh.id","password":"rahasia-panjang"}`); w.Code != 401 {
		t.Fatalf("sandi lama harus ditolak: %d", w.Code)
	}
	var out struct{ User struct{ Role string } }
	w = post(h, "/api/v1/auth/login", `{"email":"sari@contoh.id","password":"sandi-baru-123"}`)
	_ = json.Unmarshal(w.Body.Bytes(), &out)
	if w.Code != 200 || out.User.Role != "customer" {
		t.Fatalf("login sandi baru: %d %s", w.Code, w.Body)
	}
}

func TestLoginBruteForceLimited(t *testing.T) {
	a, _, _ := newApp(t)
	h := a.Handler()
	got429 := false
	for i := 0; i < 15; i++ {
		if w := post(h, "/api/v1/auth/login", `{"email":"x@contoh.id","password":"tebak-tebak"}`); w.Code == 429 {
			got429 = true
			break
		}
	}
	if !got429 {
		t.Fatal("percobaan login beruntun harus dibatasi (429)")
	}
}

// LIR-1: satu pengunjung yang iseng tidak boleh memblokir pengunjung lain.
func TestLimitsArePerVisitor(t *testing.T) {
	a, st, _ := newApp(t)
	h := a.Handler()
	for i := 0; i < 40; i++ {
		postFrom(h, "198.51.100.1", "/api/v1/auth/login", fmt.Sprintf(`{"email":"x%d@contoh.id","password":"tebak-tebak"}`, i))
	}
	if w := postFrom(h, "198.51.100.1", "/api/v1/auth/login", `{"email":"y@contoh.id","password":"tebak-tebak"}`); w.Code != 429 {
		t.Fatalf("pelaku harus dibatasi: %d", w.Code)
	}
	if w := postFrom(h, "198.51.100.2", "/api/v1/auth/login", `{"email":"y@contoh.id","password":"tebak-tebak"}`); w.Code != 401 {
		t.Fatalf("pengunjung lain ikut terblokir: %d", w.Code)
	}

	for _, slug := range []string{"satu", "dua"} {
		if err := st.CreateInvitation(context.Background(), &domain.Invitation{Slug: slug, Theme: "botanikal", Status: domain.StatusActive, Package: domain.PkgSignature, Content: json.RawMessage(`{}`)}); err != nil {
			t.Fatal(err)
		}
	}
	rsvp := func(ip, slug string) int {
		return postFrom(h, ip, "/api/v1/public/"+slug+"/rsvp", `{"name":"Tamu","status":"hadir","pax":1}`).Code
	}
	for i := 0; i < 10; i++ {
		if c := rsvp("198.51.100.1", "satu"); c != 200 {
			t.Fatalf("RSVP ke-%d: %d", i+1, c)
		}
	}
	if c := rsvp("198.51.100.1", "satu"); c != 429 {
		t.Fatalf("RSVP ke-11 dari alamat sama: %d", c)
	}
	if c := rsvp("198.51.100.1", "dua"); c != 200 {
		t.Fatalf("undangan lain dari alamat sama: %d", c)
	}
	if c := rsvp("198.51.100.2", "satu"); c != 200 {
		t.Fatalf("tamu lain ikut terblokir: %d", c)
	}
}

// LIR-2: kata sandi dari orang yang mendaftarkan email korban tidak boleh pernah berlaku.
func TestRegisterCannotHijackUnverifiedAccount(t *testing.T) {
	for _, order := range [][]string{{"sandi-korban", "sandi-penyerang"}, {"sandi-penyerang", "sandi-korban"}} {
		a, _, _ := newApp(t)
		h := a.Handler()
		for _, pw := range order {
			if w := post(h, "/api/v1/auth/register", `{"email":"korban@contoh.id","password":"`+pw+`"}`); w.Code != 200 {
				t.Fatalf("daftar: %d", w.Code)
			}
		}
		code := mailbox.code("korban@contoh.id")
		if w := post(h, "/api/v1/auth/verify", `{"email":"korban@contoh.id","code":"`+code+`"}`); w.Code != 422 {
			t.Fatalf("verifikasi tanpa kata sandi harus ditolak: %d", w.Code)
		}
		if w := post(h, "/api/v1/auth/verify", `{"email":"korban@contoh.id","code":"`+code+`","password":"sandi-korban"}`); w.Code != 200 {
			t.Fatalf("verifikasi: %d %s", w.Code, w.Body)
		}
		if w := post(h, "/api/v1/auth/login", `{"email":"korban@contoh.id","password":"sandi-penyerang"}`); w.Code != 401 {
			t.Fatalf("urutan %v: kata sandi penyerang berlaku: %d", order, w.Code)
		}
		if w := post(h, "/api/v1/auth/login", `{"email":"korban@contoh.id","password":"sandi-korban"}`); w.Code != 200 {
			t.Fatalf("urutan %v: kata sandi korban ditolak: %d", order, w.Code)
		}
	}
}

func addUser(t *testing.T, st *store.Memory, email, role string) {
	t.Helper()
	hash, _ := auth.HashPassword("rahasia-panjang")
	if err := st.CreateUser(context.Background(), &domain.User{Email: email, Role: role, PasswordHash: hash, EmailVerified: true}); err != nil {
		t.Fatal(err)
	}
}

// LIR-3: cookie yang disalin mati setelah logout dan setelah ganti kata sandi.
func TestOldSessionsDie(t *testing.T) {
	a, st, _ := newApp(t)
	h := a.Handler()
	addUser(t, st, "sari@contoh.id", domain.RoleCustomer)
	login := func(pw string) []*http.Cookie {
		w := post(h, "/api/v1/auth/login", `{"email":"sari@contoh.id","password":"`+pw+`"}`)
		if w.Code != 200 {
			t.Fatalf("login: %d %s", w.Code, w.Body)
		}
		return w.Result().Cookies()
	}
	send := func(method, path string, cs []*http.Cookie) int {
		r := httptest.NewRequest(method, path, nil)
		for _, c := range cs {
			r.AddCookie(c)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w.Code
	}
	stolen := login("rahasia-panjang")
	if c := send("GET", "/api/v1/me", stolen); c != 200 {
		t.Fatalf("sesi baru: %d", c)
	}
	send("POST", "/api/v1/auth/logout", stolen)
	if c := send("GET", "/api/v1/me", stolen); c != 401 {
		t.Fatalf("cookie lama masih berlaku setelah logout: %d", c)
	}
	fresh := login("rahasia-panjang")
	send("POST", "/api/v1/auth/logout", stolen) // cookie mati tidak boleh mengeluarkan sesi baru
	if c := send("GET", "/api/v1/me", fresh); c != 200 {
		t.Fatalf("sesi baru ikut mati: %d", c)
	}
	post(h, "/api/v1/auth/forgot", `{"email":"sari@contoh.id"}`)
	w := post(h, "/api/v1/auth/reset", `{"email":"sari@contoh.id","code":"`+mailbox.code("sari@contoh.id")+`","password":"sandi-baru-123"}`)
	if c := send("GET", "/api/v1/me", fresh); c != 401 {
		t.Fatalf("cookie lama masih berlaku setelah ganti kata sandi: %d", c)
	}
	if c := send("GET", "/api/v1/me", w.Result().Cookies()); c != 200 {
		t.Fatalf("sesi setelah reset: %d", c)
	}
}

// LIR-4: orang lain yang sengaja salah kata sandi tidak boleh mengunci pemilik akun.
func TestLoginLockoutByStranger(t *testing.T) {
	a, st, _ := newApp(t)
	h := a.Handler()
	addUser(t, st, "sari@contoh.id", domain.RoleCustomer)
	for i := 0; i < 25; i++ {
		postFrom(h, "198.51.100.1", "/api/v1/auth/login", `{"email":"sari@contoh.id","password":"salah-sandi"}`)
	}
	if w := postFrom(h, "198.51.100.2", "/api/v1/auth/login", `{"email":"sari@contoh.id","password":"rahasia-panjang"}`); w.Code != 200 {
		t.Fatalf("pemilik terkunci: %d", w.Code)
	}
}

// LIR-6: Super Admin wajib memasukkan kode dari email setelah kata sandi benar.
func TestSuperadminNeedsCode(t *testing.T) {
	a, st, _ := newApp(t)
	h := a.Handler()
	addUser(t, st, "owner@contoh.id", domain.RoleSuperadmin)
	w := post(h, "/api/v1/auth/login", `{"email":"owner@contoh.id","password":"rahasia-panjang"}`)
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"next":"code"`) || len(w.Result().Cookies()) != 0 {
		t.Fatalf("kata sandi saja tidak boleh cukup: %d %s", w.Code, w.Body)
	}
	code := mailbox.code("owner@contoh.id")
	if w := post(h, "/api/v1/auth/login", `{"email":"owner@contoh.id","password":"salah-sandi","code":"`+code+`"}`); w.Code != 401 {
		t.Fatalf("kode tanpa kata sandi benar: %d", w.Code)
	}
	wrong := "000000"
	if code == wrong {
		wrong = "000001"
	}
	if w := post(h, "/api/v1/auth/login", `{"email":"owner@contoh.id","password":"rahasia-panjang","code":"`+wrong+`"}`); w.Code != 422 {
		t.Fatalf("kode salah: %d", w.Code)
	}
	if w := post(h, "/api/v1/auth/login", `{"email":"owner@contoh.id","password":"rahasia-panjang","code":"`+code+`"}`); w.Code != 200 || len(w.Result().Cookies()) == 0 {
		t.Fatalf("kode benar: %d %s", w.Code, w.Body)
	}
}

func TestCSPBlocksInlineScripts(t *testing.T) {
	a, _, _ := newApp(t)
	w := httptest.NewRecorder()
	a.Handler().ServeHTTP(w, httptest.NewRequest("GET", "/healthz", nil))
	if p := w.Header().Get("Content-Security-Policy"); !strings.Contains(p, "script-src 'self';") {
		t.Fatal("CSP tidak membatasi skrip:", p)
	}
}
