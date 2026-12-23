// Package auth: login Google (ID token) dan OTP WhatsApp, sesi cookie HttpOnly + CSRF double-submit.
package auth

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math/big"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"undangan-lirasa/server/internal/ratelimit"
)

var (
	ErrRateLimited = errors.New("terlalu banyak permintaan kode, coba lagi nanti")
	ErrInvalidCode = errors.New("kode salah atau sudah kedaluwarsa")
	ErrBadPhone    = errors.New("nomor WhatsApp tidak valid")
	ErrBadToken    = errors.New("token Google tidak valid")
)

// ---------- KV (Redis di produksi) ----------

type KV interface {
	Set(key, val string, ttl time.Duration) error
	Get(key string) (string, error)
	Del(key string) error
}

type MemKV struct {
	mu  sync.Mutex
	m   map[string]memItem
	Now func() time.Time
}
type memItem struct {
	v   string
	exp time.Time
}

func NewMemKV() *MemKV { return &MemKV{m: map[string]memItem{}, Now: time.Now} }
func (k *MemKV) Set(key, v string, ttl time.Duration) error {
	k.mu.Lock()
	defer k.mu.Unlock()
	k.m[key] = memItem{v, k.Now().Add(ttl)}
	return nil
}
func (k *MemKV) Get(key string) (string, error) {
	k.mu.Lock()
	defer k.mu.Unlock()
	it, ok := k.m[key]
	if !ok || k.Now().After(it.exp) {
		return "", errors.New("nil")
	}
	return it.v, nil
}
func (k *MemKV) Del(key string) error { k.mu.Lock(); defer k.mu.Unlock(); delete(k.m, key); return nil }

// ---------- OTP WhatsApp ----------

// OTPSender adalah interface provider (Fonnte, Qontak, WhatsApp Cloud API, ...) agar mudah diganti.
type OTPSender interface {
	Send(ctx context.Context, phone, code string) error
}

type LogSender struct {
	Log  *slog.Logger
	Last sync.Map
}

func (l *LogSender) Send(_ context.Context, phone, code string) error {
	l.Last.Store(phone, code)
	l.Log.Info("OTP (dev, tidak dikirim)", "phone", phone, "code", code)
	return nil
}

// NormalizePhone mengubah 0812-xxx / +62812xxx / 62812xxx menjadi 62812xxx.
func NormalizePhone(p string) (string, error) {
	var b strings.Builder
	for _, r := range p {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	s := b.String()
	switch {
	case strings.HasPrefix(s, "0"):
		s = "62" + s[1:]
	case strings.HasPrefix(s, "8"):
		s = "62" + s
	}
	if !strings.HasPrefix(s, "628") || len(s) < 10 || len(s) > 15 {
		return "", ErrBadPhone
	}
	return s, nil
}

type OTP struct {
	KV      KV
	Limiter ratelimit.Limiter
	Sender  OTPSender
	Secret  []byte
}

const (
	OTPPerWindow  = 3
	OTPWindow     = 10 * time.Minute
	OTPTTL        = 5 * time.Minute
	OTPMaxAttempt = 5
)

func (o *OTP) hash(phone, code string) string {
	m := hmac.New(sha256.New, o.Secret)
	m.Write([]byte(phone + ":" + code))
	return hex.EncodeToString(m.Sum(nil))
}

func (o *OTP) Request(ctx context.Context, rawPhone string) (string, error) {
	phone, err := NormalizePhone(rawPhone)
	if err != nil {
		return "", err
	}
	ok, _, err := o.Limiter.Allow("otp:"+phone, OTPPerWindow, OTPWindow)
	if err == nil && !ok {
		return "", ErrRateLimited
	}
	n, _ := rand.Int(rand.Reader, big.NewInt(1000000))
	code := fmt.Sprintf("%06d", n.Int64())
	if err := o.KV.Set("otp:code:"+phone, o.hash(phone, code), OTPTTL); err != nil {
		return "", err
	}
	_ = o.KV.Del("otp:try:" + phone)
	if err := o.Sender.Send(ctx, phone, code); err != nil {
		return "", err
	}
	return phone, nil
}

func (o *OTP) Verify(rawPhone, code string) (string, error) {
	phone, err := NormalizePhone(rawPhone)
	if err != nil {
		return "", err
	}
	if ok, _, _ := o.Limiter.Allow("otp:try:"+phone, OTPMaxAttempt, OTPTTL); !ok {
		_ = o.KV.Del("otp:code:" + phone)
		return "", ErrInvalidCode
	}
	want, err := o.KV.Get("otp:code:" + phone)
	if err != nil || subtle.ConstantTimeCompare([]byte(want), []byte(o.hash(phone, strings.TrimSpace(code)))) != 1 {
		return "", ErrInvalidCode
	}
	_ = o.KV.Del("otp:code:" + phone)
	return phone, nil
}

// ---------- Google ----------

type GoogleIdentity struct {
	Subject, Email, Name string
}

type GoogleVerifier interface {
	Verify(ctx context.Context, idToken string) (*GoogleIdentity, error)
}

// GoogleTokenInfo memverifikasi ID token lewat endpoint tokeninfo Google
// (cukup untuk MVP; versi berikutnya bisa verifikasi JWKS lokal).
type GoogleTokenInfo struct {
	ClientID string
	HTTP     *http.Client
}

func (g *GoogleTokenInfo) Verify(ctx context.Context, idToken string) (*GoogleIdentity, error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, "https://oauth2.googleapis.com/tokeninfo?id_token="+url.QueryEscape(idToken), nil)
	res, err := g.HTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	var ti struct {
		Aud, Sub, Email, EmailVerified, Name, Exp string
	}
	var raw map[string]string
	if err := json.NewDecoder(res.Body).Decode(&raw); err != nil || res.StatusCode != 200 {
		return nil, ErrBadToken
	}
	ti.Aud, ti.Sub, ti.Email, ti.EmailVerified, ti.Name, ti.Exp = raw["aud"], raw["sub"], raw["email"], raw["email_verified"], raw["name"], raw["exp"]
	exp, _ := strconv.ParseInt(ti.Exp, 10, 64)
	if ti.Aud != g.ClientID || ti.EmailVerified != "true" || time.Unix(exp, 0).Before(time.Now()) {
		return nil, ErrBadToken
	}
	return &GoogleIdentity{Subject: ti.Sub, Email: strings.ToLower(ti.Email), Name: ti.Name}, nil
}

// DevGoogle menerima token "dev:email@contoh.com" — hanya aktif saat APP_ENV=development.
type DevGoogle struct{}

func (DevGoogle) Verify(_ context.Context, tok string) (*GoogleIdentity, error) {
	if e, ok := strings.CutPrefix(tok, "dev:"); ok && strings.Contains(e, "@") {
		return &GoogleIdentity{Subject: "dev-" + e, Email: strings.ToLower(e), Name: strings.Split(e, "@")[0]}, nil
	}
	return nil, ErrBadToken
}

// ---------- Sesi & CSRF ----------

const (
	SessionCookie = "tg_session"
	CSRFCookie    = "tg_csrf"
	CSRFHeader    = "X-CSRF-Token"
	SessionTTL    = 60 * time.Minute
)

type Sessions struct {
	Secret   []byte
	Secure   bool
	CookieDomain string
	Now      func() time.Time
}

type Session struct {
	UserID  string
	Nonce   string
	Exp     time.Time
	Version int // harus sama dengan domain.User.SessionVersion
}

func (s *Sessions) sign(v string) string {
	m := hmac.New(sha256.New, s.Secret)
	m.Write([]byte(v))
	return base64.RawURLEncoding.EncodeToString(m.Sum(nil))
}

func (s *Sessions) CSRFFor(nonce string) string { return s.sign("csrf:" + nonce)[:32] }

// Issue menulis cookie sesi (HttpOnly, SameSite=Lax) dan cookie CSRF (terbaca JS untuk double-submit).
func (s *Sessions) Issue(w http.ResponseWriter, userID string, version int) {
	nb := make([]byte, 12)
	_, _ = rand.Read(nb)
	nonce := base64.RawURLEncoding.EncodeToString(nb)
	exp := s.Now().Add(SessionTTL)
	v := userID + "|" + nonce + "|" + strconv.FormatInt(exp.Unix(), 10) + "|" + strconv.Itoa(version)
	val := base64.RawURLEncoding.EncodeToString([]byte(v)) + "." + s.sign(v)
	sc := http.Cookie{Name: SessionCookie, Value: val, Path: "/", HttpOnly: true, Secure: s.Secure, SameSite: http.SameSiteLaxMode, Expires: exp}
	cc := http.Cookie{Name: CSRFCookie, Value: s.CSRFFor(nonce), Path: "/", Secure: s.Secure, SameSite: http.SameSiteLaxMode, Expires: exp}
	if s.CookieDomain != "" {
		sc.Domain = s.CookieDomain
		cc.Domain = s.CookieDomain
	}
	http.SetCookie(w, &sc)
	http.SetCookie(w, &cc)
}

// Clear menghapus cookie sesi dan CSRF. Atribut Domain dan Secure harus sama dengan saat Issue,
// kalau tidak browser menganggapnya cookie lain dan cookie lama tidak terhapus.
func (s *Sessions) Clear(w http.ResponseWriter) {
	for _, n := range []string{SessionCookie, CSRFCookie} {
		c := http.Cookie{Name: n, Value: "", Path: "/", MaxAge: -1, Expires: time.Unix(0, 0), HttpOnly: n == SessionCookie, Secure: s.Secure, SameSite: http.SameSiteLaxMode}
		http.SetCookie(w, &c)
		if s.CookieDomain != "" {
			cd := c
			cd.Domain = s.CookieDomain
			http.SetCookie(w, &cd)
		}
	}
}

func (s *Sessions) Read(r *http.Request) (*Session, bool) {
	c, err := r.Cookie(SessionCookie)
	if err != nil {
		return nil, false
	}
	b64, sig, ok := strings.Cut(c.Value, ".")
	if !ok {
		return nil, false
	}
	raw, err := base64.RawURLEncoding.DecodeString(b64)
	if err != nil || !hmac.Equal([]byte(sig), []byte(s.sign(string(raw)))) {
		return nil, false
	}
	parts := strings.Split(string(raw), "|")
	if len(parts) == 3 { // cookie sebelum ada versi sesi (paling lama 60 menit setelah deploy)
		parts = append(parts, "0")
	}
	if len(parts) != 4 {
		return nil, false
	}
	ver, err := strconv.Atoi(parts[3])
	if err != nil {
		return nil, false
	}
	exp, _ := strconv.ParseInt(parts[2], 10, 64)
	if s.Now().Unix() > exp {
		return nil, false
	}
	return &Session{UserID: parts[0], Nonce: parts[1], Exp: time.Unix(exp, 0), Version: ver}, true
}

// CheckCSRF: header X-CSRF-Token harus sama dengan turunan nonce sesi.
func (s *Sessions) CheckCSRF(r *http.Request, sess *Session) bool {
	h := r.Header.Get(CSRFHeader)
	return h != "" && hmac.Equal([]byte(h), []byte(s.CSRFFor(sess.Nonce)))
}
