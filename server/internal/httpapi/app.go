// Package httpapi: router REST /api/v1, halaman undangan publik, dan file statis.
// Router memakai net/http Go 1.22+ (pola method + wildcard), setara chi untuk kebutuhan ini.
package httpapi

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"net/netip"
	"runtime/debug"
	"strings"
	"time"

	"undangan-lirasa/server/internal/auth"
	"undangan-lirasa/server/internal/config"
	"undangan-lirasa/server/internal/domain"
	"undangan-lirasa/server/internal/invitation"
	"undangan-lirasa/server/internal/media"
	"undangan-lirasa/server/internal/payment"
	"undangan-lirasa/server/internal/ratelimit"
	"undangan-lirasa/server/internal/store"
)

type App struct {
	Cfg      config.Config
	Log      *slog.Logger
	Store    store.Store
	Limiter  ratelimit.Limiter
	Codes    *auth.EmailCode // kode verifikasi/reset lewat email
	Sessions *auth.Sessions
	Inv      *invitation.Service
	Pay      *payment.Service
	Fake     *payment.Fake // hanya saat IPAYMU_MODE=fake
	// FakeMidtrans hanya ada saat MIDTRANS_MODE=fake (dev).
	FakeMidtrans *payment.FakeMidtrans
	// FakeTripay hanya ada saat TRIPAY_MODE=fake (dev).
	FakeTripay *payment.FakeTripay
	Cloud      *media.Cloudinary
	Purger     payment.Purger
	Now        func() time.Time
	Started    time.Time
	// Files: frontend hasil build (embed di binary, atau folder disk saat dev). Lihat ResolveFiles.
	Files Files
}

type ctxKey int

const userKey ctxKey = 1

func (a *App) Handler() http.Handler {
	mux := http.NewServeMux()
	a.routes(mux)
	return a.recoverer(a.logger(a.securityHeaders(compress(mux))))
}

// ---------- Middleware ----------

func (a *App) recoverer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if v := recover(); v != nil {
				a.Log.Error("panic", "err", v, "stack", string(debug.Stack()))
				writeErr(w, http.StatusInternalServerError, "terjadi kesalahan di server")
			}
		}()
		next.ServeHTTP(w, r)
	})
}

type statusWriter struct {
	http.ResponseWriter
	code int
}

func (s *statusWriter) WriteHeader(c int) { s.code = c; s.ResponseWriter.WriteHeader(c) }

func (a *App) logger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		// W3C traceparent: diteruskan bila ada (OpenTelemetry di depan), dibuat bila tidak.
		tp := r.Header.Get("traceparent")
		if tp == "" {
			b := make([]byte, 24)
			_, _ = rand.Read(b)
			tp = "00-" + hex.EncodeToString(b[:16]) + "-" + hex.EncodeToString(b[16:]) + "-01"
		}
		w.Header().Set("traceparent", tp)
		sw := &statusWriter{ResponseWriter: w, code: 200}
		next.ServeHTTP(sw, r)
		if strings.HasPrefix(r.URL.Path, "/assets/") || strings.HasPrefix(r.URL.Path, "/app/assets/") {
			return
		}
		a.Log.Info("http", "method", r.Method, "path", r.URL.Path, "status", sw.code, "ms", time.Since(start).Milliseconds(), "trace", tp[3:35])
	})
}

// csp: skrip hanya dari domain sendiri, tanpa skrip inline dan atribut onclick/onload. Skrip baru di
// website harus berupa file (lihat apps/web/src/web.js). Blok JSON (type application/json) tetap boleh.
const csp = "script-src 'self'; frame-ancestors 'self'; base-uri 'self'; object-src 'none'"

func (a *App) securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		// SAMEORIGIN: website dan editor menampilkan demo undangan lewat iframe sendiri.
		h.Set("X-Frame-Options", "SAMEORIGIN")
		h.Set("Content-Security-Policy", csp)
		h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		h.Set("Permissions-Policy", "geolocation=(), camera=(), microphone=()")
		if !a.Cfg.Dev() {
			h.Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		}
		next.ServeHTTP(w, r)
	})
}

// clientIP: alamat pengunjung untuk rate limit. X-Real-IP hanya dipercaya bila koneksinya datang dari
// server ini sendiri (nginx di 127.0.0.1, yang selalu menimpa header itu). Dari alamat lain, header
// diabaikan karena bisa dipalsukan. Di belakang Cloudflare: atur real_ip di nginx (docs/DEPLOY.md).
func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	if peer, err := netip.ParseAddr(host); err == nil && peer.Unmap().IsLoopback() {
		if real, err := netip.ParseAddr(strings.TrimSpace(r.Header.Get("X-Real-IP"))); err == nil {
			return real.Unmap().WithZone("").String()
		}
	}
	return host
}

// withUser memuat user dari cookie sesi. Untuk method yang mengubah data, CSRF wajib valid.
func (a *App) withUser(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if sess, ok := a.Sessions.Read(r); ok {
			if r.Method != http.MethodGet && r.Method != http.MethodHead && !a.Sessions.CheckCSRF(r, sess) {
				writeErr(w, http.StatusForbidden, "token CSRF tidak valid, muat ulang halaman")
				return
			}
			// Versi sesi naik saat logout atau ganti kata sandi, jadi cookie lama (termasuk yang dicuri) mati.
			if u, err := a.Store.GetUser(r.Context(), sess.UserID); err == nil && u.SessionVersion == sess.Version {
				r = r.WithContext(context.WithValue(r.Context(), userKey, u))
			}
		}
		h(w, r)
	}
}

func (a *App) requireUser(h http.HandlerFunc) http.HandlerFunc {
	return a.withUser(func(w http.ResponseWriter, r *http.Request) {
		if currentUser(r) == nil {
			writeErr(w, http.StatusUnauthorized, "silakan masuk terlebih dahulu")
			return
		}
		h(w, r)
	})
}

func (a *App) requireAdmin(h http.HandlerFunc) http.HandlerFunc {
	return a.requireUser(func(w http.ResponseWriter, r *http.Request) {
		if !domain.IsStaff(currentUser(r).Role) {
			writeErr(w, http.StatusForbidden, "khusus admin")
			return
		}
		h(w, r)
	})
}

// requireSuperadmin: refund dan pengaturan role hanya untuk superadmin.
func (a *App) requireSuperadmin(h http.HandlerFunc) http.HandlerFunc {
	return a.requireUser(func(w http.ResponseWriter, r *http.Request) {
		if currentUser(r).Role != domain.RoleSuperadmin {
			writeErr(w, http.StatusForbidden, "khusus superadmin")
			return
		}
		h(w, r)
	})
}

func currentUser(r *http.Request) *domain.User {
	u, _ := r.Context().Value(userKey).(*domain.User)
	return u
}

// ---------- JSON helpers ----------

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]string{"error": msg})
}

func readJSON(r *http.Request, v any) error {
	dec := json.NewDecoder(http.MaxBytesReader(nil, r.Body, 1<<20))
	return dec.Decode(v)
}

// errCode memetakan error domain ke status HTTP + pesan yang ramah.
func (a *App) fail(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, store.ErrNotFound):
		writeErr(w, 404, "data tidak ditemukan")
	case errors.Is(err, store.ErrConflict):
		writeErr(w, 409, "data sudah ada")
	case errors.Is(err, invitation.ErrRateLimited), errors.Is(err, auth.ErrRateLimited):
		writeErr(w, 429, err.Error())
	case errors.Is(err, domain.ErrPaxQuota), errors.Is(err, domain.ErrRSVPStatus), errors.Is(err, domain.ErrNameEmpty),
		errors.Is(err, domain.ErrTooLong), errors.Is(err, domain.ErrPromoInvalid), errors.Is(err, domain.ErrNotUpgrade),
		errors.Is(err, invitation.ErrFeature), errors.Is(err, invitation.ErrUnknownTheme), errors.Is(err, payment.ErrBadPackage), errors.Is(err, payment.ErrCardIntlUnavailable),
		errors.Is(err, auth.ErrBadPhone), errors.Is(err, auth.ErrInvalidCode), errors.Is(err, auth.ErrBadEmail), errors.Is(err, auth.ErrBadToken),
		errors.Is(err, payment.ErrRefundDenied), errors.Is(err, payment.ErrArchived), errors.Is(err, payment.ErrPaidButClosed), errors.Is(err, payment.ErrOrderClosed), errors.Is(err, domain.ErrInvalidTransition), errors.Is(err, domain.ErrTheme):
		writeErr(w, 422, err.Error())
	case errors.Is(err, payment.ErrGateway):
		writeErr(w, 502, err.Error())
	case errors.Is(err, invitation.ErrNeedLink), errors.Is(err, invitation.ErrCaptcha), errors.Is(err, invitation.ErrNotOpen):
		writeErr(w, 403, err.Error())
	default:
		a.Log.Error("request gagal", "err", err)
		writeErr(w, 500, "terjadi kesalahan, coba lagi")
	}
}
