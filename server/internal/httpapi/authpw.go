package httpapi

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"undangan-niskala/server/internal/auth"
	"undangan-niskala/server/internal/domain"
	"undangan-niskala/server/internal/store"
)

// Login email + kata sandi, verifikasi email via kode 6 digit (SMTP).
// Respons untuk email yang tidak terdaftar sengaja sama dengan yang terdaftar (anti enumerasi).

type credIn struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
	Code     string `json:"code"`
}

func (a *App) roleFor(email string) string {
	for _, sa := range a.Cfg.SuperadminEmails {
		if strings.EqualFold(sa, email) {
			return domain.RoleSuperadmin
		}
	}
	for _, ad := range a.Cfg.AdminEmails {
		if strings.EqualFold(ad, email) {
			return domain.RoleAdmin
		}
	}
	return domain.RoleCustomer
}

// limit: per IP dan per email. false = sudah menulis 429.
func (a *App) authLimit(w http.ResponseWriter, r *http.Request, kind, email string, perEmail int) bool {
	if ok, retry, _ := a.Limiter.Allow("auth:"+kind+":ip:"+clientIP(r), 30, 15*time.Minute); !ok {
		w.Header().Set("Retry-After", itoa(int(retry.Seconds())+1))
		writeErr(w, 429, "terlalu banyak percobaan, coba lagi beberapa menit lagi")
		return false
	}
	if email != "" {
		if ok, retry, _ := a.Limiter.Allow("auth:"+kind+":em:"+email, perEmail, 15*time.Minute); !ok {
			w.Header().Set("Retry-After", itoa(int(retry.Seconds())+1))
			writeErr(w, 429, "terlalu banyak percobaan untuk email ini, coba lagi nanti")
			return false
		}
	}
	return true
}

func itoa(n int) string {
	if n <= 0 {
		return "1"
	}
	s := ""
	for n > 0 {
		s = string(rune('0'+n%10)) + s
		n /= 10
	}
	return s
}

func (a *App) readCred(w http.ResponseWriter, r *http.Request) (credIn, string, bool) {
	var in credIn
	if err := readJSON(r, &in); err != nil {
		writeErr(w, 400, "format tidak valid")
		return in, "", false
	}
	email, err := auth.NormalizeEmail(in.Email)
	if err != nil {
		writeErr(w, 422, err.Error())
		return in, "", false
	}
	return in, email, true
}

// POST /auth/register {name,email,password} → kirim kode verifikasi.
func (a *App) authRegister(w http.ResponseWriter, r *http.Request) {
	in, email, ok := a.readCred(w, r)
	if !ok || !a.authLimit(w, r, "register", email, 5) {
		return
	}
	hash, err := auth.HashPassword(in.Password)
	if err != nil {
		writeErr(w, 422, err.Error())
		return
	}
	ctx := r.Context()
	u, err := a.Store.FindUser(ctx, email, "")
	switch {
	case errors.Is(err, store.ErrNotFound):
		name := strings.TrimSpace(in.Name)
		if len([]rune(name)) > 80 {
			name = string([]rune(name)[:80])
		}
		u = &domain.User{Email: email, Name: name, Role: a.roleFor(email), PasswordHash: hash}
		if err := a.Store.CreateUser(ctx, u); err != nil {
			a.fail(w, err)
			return
		}
	case err != nil:
		a.fail(w, err)
		return
	case !u.EmailVerified: // daftar ulang sebelum verifikasi: kata sandi diperbarui
		if err := a.Store.SetUserPassword(ctx, u.ID, hash); err != nil {
			a.fail(w, err)
			return
		}
	default: // sudah terdaftar & terverifikasi: respons sama, tidak kirim apa pun
		writeJSON(w, 200, map[string]string{"next": "verify", "message": "Bila email valid, kode verifikasi sudah dikirim."})
		return
	}
	if err := a.Codes.Send(ctx, "verify", email); err != nil {
		a.Log.Error("kirim email verifikasi", "err", err)
		writeErr(w, 502, "email verifikasi gagal dikirim, coba lagi")
		return
	}
	writeJSON(w, 200, map[string]string{"next": "verify", "message": "Kode verifikasi sudah dikirim ke email Anda."})
}

// POST /auth/verify {email,code} → email terverifikasi, langsung masuk.
func (a *App) authVerify(w http.ResponseWriter, r *http.Request) {
	in, email, ok := a.readCred(w, r)
	if !ok || !a.authLimit(w, r, "verify", email, 10) {
		return
	}
	if err := a.Codes.Check("verify", email, in.Code); err != nil {
		writeErr(w, 422, err.Error())
		return
	}
	u, err := a.Store.FindUser(r.Context(), email, "")
	if err != nil {
		a.fail(w, err)
		return
	}
	if err := a.Store.SetEmailVerified(r.Context(), u.ID); err != nil {
		a.fail(w, err)
		return
	}
	u.EmailVerified = true
	a.Sessions.Issue(w, u.ID)
	writeJSON(w, 200, map[string]any{"user": u})
}

// POST /auth/login {email,password}
func (a *App) authLogin(w http.ResponseWriter, r *http.Request) {
	in, email, ok := a.readCred(w, r)
	if !ok || !a.authLimit(w, r, "login", email, 10) {
		return
	}
	ctx := r.Context()
	u, err := a.Store.FindUser(ctx, email, "")
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		a.fail(w, err)
		return
	}
	hash := ""
	if u != nil {
		hash = u.PasswordHash
	}
	if !auth.CheckPassword(hash, in.Password) || u == nil {
		writeErr(w, 401, auth.ErrBadLogin.Error())
		return
	}
	if !u.EmailVerified {
		if err := a.Codes.Send(ctx, "verify", email); err != nil {
			a.Log.Error("kirim email verifikasi", "err", err)
		}
		writeJSON(w, 403, map[string]string{"error": auth.ErrNotVerified.Error(), "next": "verify"})
		return
	}
	a.Sessions.Issue(w, u.ID)
	writeJSON(w, 200, map[string]any{"user": u})
}

// POST /auth/resend {email} → kirim ulang kode verifikasi.
func (a *App) authResend(w http.ResponseWriter, r *http.Request) {
	_, email, ok := a.readCred(w, r)
	if !ok || !a.authLimit(w, r, "resend", email, 3) {
		return
	}
	if u, err := a.Store.FindUser(r.Context(), email, ""); err == nil && !u.EmailVerified {
		if err := a.Codes.Send(r.Context(), "verify", email); err != nil {
			a.Log.Error("kirim ulang verifikasi", "err", err)
		}
	}
	writeJSON(w, 200, map[string]string{"message": "Bila email terdaftar dan belum terverifikasi, kode baru sudah dikirim."})
}

// POST /auth/forgot {email} → kirim kode reset kata sandi.
func (a *App) authForgot(w http.ResponseWriter, r *http.Request) {
	_, email, ok := a.readCred(w, r)
	if !ok || !a.authLimit(w, r, "forgot", email, 3) {
		return
	}
	if _, err := a.Store.FindUser(r.Context(), email, ""); err == nil {
		if err := a.Codes.Send(r.Context(), "reset", email); err != nil {
			a.Log.Error("kirim kode reset", "err", err)
		}
	}
	writeJSON(w, 200, map[string]string{"next": "reset", "message": "Bila email terdaftar, kode reset sudah dikirim."})
}

// POST /auth/reset {email,code,password} → kata sandi baru, langsung masuk.
func (a *App) authReset(w http.ResponseWriter, r *http.Request) {
	in, email, ok := a.readCred(w, r)
	if !ok || !a.authLimit(w, r, "reset", email, 10) {
		return
	}
	hash, err := auth.HashPassword(in.Password)
	if err != nil {
		writeErr(w, 422, err.Error())
		return
	}
	if err := a.Codes.Check("reset", email, in.Code); err != nil {
		writeErr(w, 422, err.Error())
		return
	}
	ctx := r.Context()
	u, err := a.Store.FindUser(ctx, email, "")
	if err != nil {
		a.fail(w, err)
		return
	}
	if err := a.Store.SetUserPassword(ctx, u.ID, hash); err != nil {
		a.fail(w, err)
		return
	}
	_ = a.Store.SetEmailVerified(ctx, u.ID) // kode lewat email = bukti kepemilikan email
	u.EmailVerified = true
	a.Sessions.Issue(w, u.ID)
	writeJSON(w, 200, map[string]any{"user": u})
}
