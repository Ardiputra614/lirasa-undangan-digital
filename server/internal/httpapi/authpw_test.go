package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"sync"
	"testing"

	"golang.org/x/crypto/bcrypt"
	"undangan-niskala/server/internal/auth"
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
	w := httptest.NewRecorder()
	r := httptest.NewRequest("POST", path, strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	r.RemoteAddr = "203.0.113.9:1234"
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
	if w := post(h, "/api/v1/auth/verify", `{"email":"sari@contoh.id","code":"000000"}`); w.Code != 422 {
		t.Fatalf("kode salah harus 422: %d", w.Code)
	}
	w := post(h, "/api/v1/auth/verify", `{"email":"sari@contoh.id","code":"`+code+`"}`)
	if w.Code != 200 || len(w.Result().Cookies()) == 0 {
		t.Fatalf("verifikasi: %d %s", w.Code, w.Body)
	}
	if strings.Contains(w.Body.String(), "password") || strings.Contains(w.Body.String(), "$2a$") {
		t.Fatal("hash kata sandi bocor ke respons")
	}
	// Kode sekali pakai.
	if w := post(h, "/api/v1/auth/verify", `{"email":"sari@contoh.id","code":"`+code+`"}`); w.Code != 422 {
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
