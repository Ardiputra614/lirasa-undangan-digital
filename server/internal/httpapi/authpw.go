package httpapi

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"undangan-lirasa/server/internal/auth"
	"undangan-lirasa/server/internal/domain"
	"undangan-lirasa/server/internal/store"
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

// loginPerEmail: batas masuk per email dari semua alamat IP. Longgar, supaya orang lain tidak bisa mengunci
// akun dengan sengaja salah kata sandi; tebakan dari satu alamat tetap berhenti di batas per IP + email.
const loginPerEmail = 100

// limit: per IP dan per email. false = sudah menulis 429.
// Untuk login, perEmail berlaku per IP + email. Jenis lain (kirim dan cek kode) tetap ketat per email,
// karena melindungi kotak masuk dari banjir email dan kode 6 digit dari tebakan.
func (a *App) authLimit(w http.ResponseWriter, r *http.Request, kind, email string, perEmail int) bool {
	if ok, retry, _ := a.Limiter.Allow("auth:"+kind+":ip:"+clientIP(r), 30, 15*time.Minute); !ok {
		w.Header().Set("Retry-After", itoa(int(retry.Seconds())+1))
		writeErr(w, 429, "terlalu banyak percobaan, coba lagi beberapa menit lagi")
		return false
	}
	if email != "" && kind == "login" {
		if ok, retry, _ := a.Limiter.Allow("auth:login:ipem:"+clientIP(r)+":"+email, perEmail, 15*time.Minute); !ok {
			w.Header().Set("Retry-After", itoa(int(retry.Seconds())+1))
			writeErr(w, 429, "terlalu banyak percobaan untuk email ini, coba lagi nanti")
			return false
		}
		perEmail = loginPerEmail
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
	case !u.EmailVerified:
		// Daftar ulang sebelum verifikasi: kata sandi TIDAK diubah di sini, karena pendaftar bisa siapa saja.
		// Kata sandi yang berlaku ditentukan saat verifikasi, oleh orang yang memegang kode dari email.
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

// POST /auth/verify {email,code,password} → email terverifikasi, langsung masuk.
// Kata sandi akun diambil dari permintaan ini, bukan dari pendaftaran: orang yang mendaftarkan email milik
// orang lain tidak pernah tahu kata sandi akhirnya.
func (a *App) authVerify(w http.ResponseWriter, r *http.Request) {
	in, email, ok := a.readCred(w, r)
	if !ok || !a.authLimit(w, r, "verify", email, 10) {
		return
	}
	if in.Password == "" { // halaman lama yang masih terbuka sejak sebelum pembaruan
		writeErr(w, 422, "muat ulang halaman, lalu masuk lagi dengan email dan kata sandi Anda")
		return
	}
	a.setPasswordWithCode(w, r, "verify", email, in)
}

// setPasswordWithCode: kode dari email membuktikan pemilik email, lalu kata sandi diganti dan pengguna langsung
// masuk. Semua sesi lama mati (SetUserPassword menaikkan versi sesi).
func (a *App) setPasswordWithCode(w http.ResponseWriter, r *http.Request, purpose, email string, in credIn) {
	hash, err := auth.HashPassword(in.Password)
	if err != nil {
		writeErr(w, 422, err.Error())
		return
	}
	if err := a.Codes.Check(purpose, email, in.Code); err != nil {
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
	if err := a.Store.SetEmailVerified(ctx, u.ID); err != nil {
		a.fail(w, err)
		return
	}
	if u, err = a.Store.GetUser(ctx, u.ID); err != nil { // versi sesi terbaru
		a.fail(w, err)
		return
	}
	a.Sessions.Issue(w, u.ID, u.SessionVersion)
	writeJSON(w, 200, map[string]any{"user": u})
}

// sendLoginMail mengirim kode dari alur login, paling banyak 5 per 15 menit per email. Di atas itu kode
// terakhir tetap berlaku dan tidak ada email baru.
func (a *App) sendLoginMail(r *http.Request, purpose, email string) error {
	if ok, _, _ := a.Limiter.Allow("auth:loginmail:"+purpose+":"+email, 5, 15*time.Minute); !ok {
		return nil
	}
	return a.Codes.Send(r.Context(), purpose, email)
}

// POST /auth/login {email,password,code}. Super Admin: kata sandi benar tanpa code → kode dikirim ke email
// dan respons {"next":"code"}; masuk setelah permintaan kedua dengan code yang benar.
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
		if err := a.sendLoginMail(r, "verify", email); err != nil {
			a.Log.Error("kirim email verifikasi", "err", err)
		}
		writeJSON(w, 403, map[string]string{"error": auth.ErrNotVerified.Error(), "next": "verify"})
		return
	}
	if u.Role == domain.RoleSuperadmin {
		if strings.TrimSpace(in.Code) == "" {
			if err := a.sendLoginMail(r, "login", email); err != nil {
				a.Log.Error("kirim kode masuk", "err", err)
				writeErr(w, 502, "kode masuk gagal dikirim, coba lagi")
				return
			}
			writeJSON(w, 200, map[string]string{"next": "code", "message": "Kode masuk sudah dikirim ke email Anda."})
			return
		}
		if err := a.Codes.Check("login", email, in.Code); err != nil {
			writeErr(w, 422, err.Error())
			return
		}
	}
	a.Sessions.Issue(w, u.ID, u.SessionVersion)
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
	a.setPasswordWithCode(w, r, "reset", email, in)
}
