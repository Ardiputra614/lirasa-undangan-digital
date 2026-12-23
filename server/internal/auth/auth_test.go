package auth

import (
	"context"
	"encoding/base64"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"undangan-lirasa/server/internal/ratelimit"
)

func newOTP() (*OTP, *LogSender) {
	s := &LogSender{Log: slog.New(slog.NewTextHandler(io.Discard, nil))}
	return &OTP{KV: NewMemKV(), Limiter: ratelimit.NewMemory(), Sender: s, Secret: []byte("x")}, s
}

func TestNormalizePhone(t *testing.T) {
	for in, want := range map[string]string{"0812-3456-7890": "6281234567890", "+62 812 3456 7890": "6281234567890", "81234567890": "6281234567890"} {
		if got, err := NormalizePhone(in); err != nil || got != want {
			t.Fatalf("%s -> %s %v", in, got, err)
		}
	}
	if _, err := NormalizePhone("021555"); err == nil {
		t.Fatal("nomor rumah harus ditolak")
	}
}

func TestOTPFlowAndRateLimit(t *testing.T) {
	o, s := newOTP()
	ctx := context.Background()
	for i := 0; i < 3; i++ {
		if _, err := o.Request(ctx, "081234567890"); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := o.Request(ctx, "081234567890"); !errors.Is(err, ErrRateLimited) {
		t.Fatalf("request ke-4 harus kena rate limit: %v", err)
	}
	code, _ := s.Last.Load("6281234567890")
	if _, err := o.Verify("081234567890", "000000x"); !errors.Is(err, ErrInvalidCode) {
		t.Fatal("kode salah")
	}
	if p, err := o.Verify("+6281234567890", code.(string)); err != nil || p != "6281234567890" {
		t.Fatalf("verifikasi gagal: %v", err)
	}
	if _, err := o.Verify("081234567890", code.(string)); err == nil {
		t.Fatal("kode hanya boleh dipakai sekali")
	}
}

func TestOTPBruteForceLocks(t *testing.T) {
	o, s := newOTP()
	_, _ = o.Request(context.Background(), "081111111111")
	code, _ := s.Last.Load("6281111111111")
	for i := 0; i < OTPMaxAttempt; i++ {
		_, _ = o.Verify("081111111111", "999999")
	}
	if _, err := o.Verify("081111111111", code.(string)); err == nil {
		t.Fatal("setelah 5 percobaan salah, kode harus hangus")
	}
}

func TestSessionAndCSRF(t *testing.T) {
	s := &Sessions{Secret: []byte("k"), Now: time.Now}
	w := httptest.NewRecorder()
	s.Issue(w, "user-1", 3)
	r := httptest.NewRequest("POST", "/", nil)
	var csrf string
	for _, c := range w.Result().Cookies() {
		r.AddCookie(c)
		if c.Name == CSRFCookie {
			csrf = c.Value
		}
		if c.Name == SessionCookie && (!c.HttpOnly || c.SameSite != 2) {
			t.Fatal("cookie sesi harus HttpOnly + SameSite=Lax")
		}
	}
	sess, ok := s.Read(r)
	if !ok || sess.UserID != "user-1" {
		t.Fatal("sesi tidak terbaca")
	}
	if s.CheckCSRF(r, sess) {
		t.Fatal("tanpa header CSRF harus ditolak")
	}
	r.Header.Set(CSRFHeader, csrf)
	if !s.CheckCSRF(r, sess) {
		t.Fatal("CSRF valid ditolak")
	}
	r2 := httptest.NewRequest("GET", "/", nil)
	r2.Header.Set("Cookie", SessionCookie+"=dXNlci0yfGF8OTk5OTk5OTk5OQ.palsu")
	if _, ok := s.Read(r2); ok {
		t.Fatal("cookie palsu diterima")
	}
}

func TestClearMatchesIssueCookieAttributes(t *testing.T) {
	s := &Sessions{Secret: []byte("rahasia-uji-rahasia-uji-rahasia!"), Secure: true, CookieDomain: "lirasa.arvepos.com", Now: time.Now}
	issued := httptest.NewRecorder()
	s.Issue(issued, "u1", 0)
	cleared := httptest.NewRecorder()
	s.Clear(cleared)
	for _, ic := range issued.Result().Cookies() {
		found := false
		for _, cc := range cleared.Result().Cookies() {
			if cc.Name == ic.Name && cc.Domain == ic.Domain && cc.Path == ic.Path && cc.MaxAge < 0 {
				found = true
			}
		}
		if !found {
			t.Fatalf("cookie %s (domain %q) tidak terhapus oleh Clear", ic.Name, ic.Domain)
		}
	}
}

func TestSessionVersion(t *testing.T) {
	s := &Sessions{Secret: []byte("k"), Now: time.Now}
	read := func(val string) (*Session, bool) {
		r := httptest.NewRequest("GET", "/", nil)
		r.AddCookie(&http.Cookie{Name: SessionCookie, Value: val})
		return s.Read(r)
	}
	w := httptest.NewRecorder()
	s.Issue(w, "user-1", 7)
	if sess, ok := read(w.Result().Cookies()[0].Value); !ok || sess.Version != 7 {
		t.Fatalf("versi sesi tidak terbaca: %+v", sess)
	}
	// Cookie dari sebelum pembaruan (tanpa versi) dibaca sebagai versi 0.
	old := "user-1|nonce|" + strconv.FormatInt(time.Now().Add(time.Minute).Unix(), 10)
	if sess, ok := read(base64.RawURLEncoding.EncodeToString([]byte(old)) + "." + s.sign(old)); !ok || sess.Version != 0 {
		t.Fatalf("cookie lama: %+v", sess)
	}
}
