package auth

import (
	"errors"
	"net/mail"
	"strings"
	"sync"
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"
)

var (
	ErrBadEmail    = errors.New("format email tidak valid")
	ErrWeakPass    = errors.New("kata sandi minimal 8 karakter")
	ErrLongPass    = errors.New("kata sandi maksimal 72 karakter")
	ErrBadLogin    = errors.New("email atau kata sandi salah")
	ErrNotVerified = errors.New("email belum diverifikasi, kode baru sudah dikirim ke email Anda")
)

// BcryptCost 12: ~250 ms per cek, cukup lambat untuk brute force, cukup cepat untuk login.
// (Test boleh menurunkannya ke bcrypt.MinCost.)
var BcryptCost = 12

// dummyHash dipakai saat email tidak ada, agar waktu respons sama (tidak bisa menebak email terdaftar).
var (
	dummyOnce sync.Once
	dummyHash []byte
)

func dummy() []byte {
	dummyOnce.Do(func() { dummyHash, _ = bcrypt.GenerateFromPassword([]byte("tandang-dummy-password"), BcryptCost) })
	return dummyHash
}

// NormalizeEmail: huruf kecil, tanpa spasi, format RFC 5322 sederhana.
func NormalizeEmail(s string) (string, error) {
	s = strings.ToLower(strings.TrimSpace(s))
	a, err := mail.ParseAddress(s)
	if err != nil || a.Address != s || len(s) > 254 || !strings.Contains(s[strings.LastIndex(s, "@"):], ".") {
		return "", ErrBadEmail
	}
	return s, nil
}

func HashPassword(p string) (string, error) {
	if utf8.RuneCountInString(p) < 8 {
		return "", ErrWeakPass
	}
	if len(p) > 72 { // batas bcrypt (byte)
		return "", ErrLongPass
	}
	b, err := bcrypt.GenerateFromPassword([]byte(p), BcryptCost)
	return string(b), err
}

// CheckPassword membandingkan dalam waktu konstan; hash kosong tetap memakan waktu yang sama.
func CheckPassword(hash, p string) bool {
	if hash == "" {
		_ = bcrypt.CompareHashAndPassword(dummy(), []byte(p))
		return false
	}
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(p)) == nil
}
