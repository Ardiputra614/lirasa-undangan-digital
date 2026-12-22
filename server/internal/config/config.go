// Package config membaca semua konfigurasi dari environment variable. Tidak ada secret di kode.
package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	Addr      string
	Env       string // development | production
	PublicURL string // https://tandang.id
	APIURL    string
	// Neon PostgreSQL: DATABASE_URL = koneksi pooled (host -pooler, sslmode=require) untuk aplikasi,
	// DATABASE_URL_DIRECT = koneksi langsung untuk migrasi goose.
	DatabaseURL       string
	DatabaseURLDirect string
	RedisURL          string
	AutoMigrate       bool
	SessionSecret     string
	PhoneKey          string // kunci AES-256 (hex) untuk enkripsi nomor tamu
	SMTPHost          string
	SMTPPort          int
	SMTPUser          string
	SMTPPass          string
	SMTPFrom          string
	OrnamentBase      string
	IPaymuMode        string // fake | sandbox | production
	IPaymuVA          string
	IPaymuAPIKey      string
	PaymentGateway    string // "" (otomatis: tripay > midtrans > ipaymu menurut kunci yang ada) | ipaymu | midtrans | tripay
	MidtransMode      string // fake | sandbox | production
	MidtransServerKey string
	TripayMode        string // fake | sandbox | production
	TripayAPIKey      string
	TripayPrivateKey  string
	TripayMerchant    string
	TripayMethod      string // kode channel Tripay, mis. QRIS
	CloudName         string
	CloudAPIKey       string
	CloudSecret       string
	CloudPreset       string
	TurnstileSecret   string
	CFZoneID          string
	CFAPIToken        string
	InternalToken     string
	CookieDomain      string // domain untuk cookie sesi & CSRF (mis. lirasa.arvepos.com)
	TrustCloudflare   bool // true hanya bila server hanya bisa diakses lewat Cloudflare
	AdminEmails       []string
	SuperadminEmails  []string
	WebDist           string
	AppDist           string
	InviteDist        string
	SentryDSN         string
	OTLPEndpoint      string
}

// listenAddr: ADDR bila diisi; bila tidak, PORT dari ARVEDEPLOY (hanya localhost, nginx di depannya); bawaan :8080.
func listenAddr() string {
	if v := get("ADDR", ""); v != "" {
		return v
	}
	if p := get("PORT", ""); p != "" {
		return "127.0.0.1:" + p
	}
	return ":8080"
}

func get(k, def string) string {
	if v := strings.TrimSpace(os.Getenv(k)); v != "" {
		return v
	}
	return def
}

// loadDotEnv membaca file .env (folder kerja, lalu folder induk) agar binary bisa dijalankan
// langsung tanpa make. Variabel yang sudah ada di environment tidak ditimpa.
// Format: KEY=nilai, komentar diawali "#" (baris penuh atau setelah spasi).
func loadDotEnv(paths ...string) {
	for _, p := range paths {
		b, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		for _, line := range strings.Split(string(b), "\n") {
			line = strings.TrimSpace(strings.TrimSuffix(line, "\r"))
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			k, v, ok := strings.Cut(line, "=")
			if !ok {
				continue
			}
			k = strings.TrimSpace(strings.TrimPrefix(k, "export "))
			v = strings.TrimSpace(v)
			if len(v) >= 2 && (v[0] == '"' || v[0] == '\'') && v[len(v)-1] == v[0] {
				v = v[1 : len(v)-1]
			} else if i := strings.Index(v, " #"); i >= 0 {
				v = strings.TrimSpace(v[:i])
			} else if strings.HasPrefix(v, "#") {
				v = ""
			}
			if _, exists := os.LookupEnv(k); !exists && k != "" {
				os.Setenv(k, v)
			}
		}
		return
	}
}

func atoiDef(s string, def int) int {
	if n, err := strconv.Atoi(s); err == nil && n > 0 {
		return n
	}
	return def
}

func parseBool(s string) bool {
	switch strings.ToLower(s) {
	case "1", "true", "yes", "ya", "on":
		return true
	}
	return false
}

func Load() Config {
	loadDotEnv(".env", "../.env")
	c := Config{
		Addr:              listenAddr(),
		TrustCloudflare:   parseBool(get("TRUST_CLOUDFLARE", "false")),
		Env:               get("APP_ENV", "development"),
		PublicURL:         strings.TrimRight(get("PUBLIC_URL", "http://localhost:8080"), "/"),
		DatabaseURL:       get("DATABASE_URL", ""),
		DatabaseURLDirect: get("DATABASE_URL_DIRECT", ""),
		RedisURL:          get("REDIS_URL", ""),
		AutoMigrate:       parseBool(get("AUTO_MIGRATE", "false")),
		SessionSecret:     get("SESSION_SECRET", "dev-only-session-secret-ganti-di-produksi"),
		PhoneKey:          get("PHONE_ENC_KEY", "000102030405060708090a0b0c0d0e0f101112131415161718191a1b1c1d1e1f"),
		SMTPHost:          get("SMTP_HOST", "smtp.gmail.com"),
		SMTPPort:          atoiDef(get("SMTP_PORT", "587"), 587),
		SMTPUser:          get("SMTP_USER", ""),
		SMTPPass:          strings.ReplaceAll(get("SMTP_PASS", ""), " ", ""), // App Password Google ditulis berspasi
		SMTPFrom:          get("SMTP_FROM", ""),
		OrnamentBase:      get("ORNAMENT_BASE", ""),
		IPaymuMode:        get("IPAYMU_MODE", "fake"),
		IPaymuVA:          get("IPAYMU_VA", ""),
		IPaymuAPIKey:      get("IPAYMU_API_KEY", ""),
		PaymentGateway:    strings.ToLower(strings.TrimSpace(get("PAYMENT_GATEWAY", ""))),
		MidtransMode:      get("MIDTRANS_MODE", "fake"),
		MidtransServerKey: strings.TrimSpace(get("MIDTRANS_SERVER_KEY", "")),
		TripayMode:        get("TRIPAY_MODE", "fake"),
		TripayAPIKey:      strings.TrimSpace(get("TRIPAY_API_KEY", "")),
		TripayPrivateKey:  strings.TrimSpace(get("TRIPAY_PRIVATE_KEY", "")),
		TripayMerchant:    strings.TrimSpace(get("TRIPAY_MERCHANT_CODE", "")),
		TripayMethod:      strings.ToUpper(strings.TrimSpace(get("TRIPAY_METHOD", "QRIS"))),
		CloudName:         get("CLOUDINARY_CLOUD_NAME", "demo"),
		CloudAPIKey:       get("CLOUDINARY_API_KEY", ""),
		CloudSecret:       get("CLOUDINARY_API_SECRET", ""),
		CloudPreset:       get("CLOUDINARY_UPLOAD_PRESET", "tandang_signed"),
		TurnstileSecret:   get("TURNSTILE_SECRET", ""),
		CFZoneID:          get("CLOUDFLARE_ZONE_ID", ""),
		CFAPIToken:        get("CLOUDFLARE_API_TOKEN", ""),
		InternalToken:     get("INTERNAL_TOKEN", "dev-internal"),
		CookieDomain:      get("COOKIE_DOMAIN", ""),
		WebDist:           get("WEB_DIST", ""),
		AppDist:           get("APP_DIST", ""),
		InviteDist:        get("INVITE_DIST", ""),
		SentryDSN:         get("SENTRY_DSN", ""),
		OTLPEndpoint:      get("OTEL_EXPORTER_OTLP_ENDPOINT", ""),
	}
	c.APIURL = strings.TrimRight(get("API_URL", c.PublicURL), "/")
	for _, e := range strings.Split(get("ADMIN_EMAILS", ""), ",") {
		if e = strings.TrimSpace(e); e != "" {
			c.AdminEmails = append(c.AdminEmails, strings.ToLower(e))
		}
	}
	for _, e := range strings.Split(get("SUPERADMIN_EMAILS", ""), ",") {
		if e = strings.TrimSpace(e); e != "" {
			c.SuperadminEmails = append(c.SuperadminEmails, strings.ToLower(e))
		}
	}
	return c
}

func (c Config) Dev() bool { return c.Env != "production" }

func Atoi(s string, def int) int {
	if n, err := strconv.Atoi(s); err == nil {
		return n
	}
	return def
}

// CheckProduction menolak start di produksi bila rahasia masih bawaan/lemah.
func (c Config) CheckProduction() error {
	if c.Dev() {
		return nil
	}
	var bad []string
	if len(c.SessionSecret) < 32 || strings.Contains(c.SessionSecret, "dev-only") || strings.Contains(c.SessionSecret, "ganti") {
		bad = append(bad, "SESSION_SECRET (min. 32 karakter acak: openssl rand -hex 32)")
	}
	if c.PhoneKey == "000102030405060708090a0b0c0d0e0f101112131415161718191a1b1c1d1e1f" {
		bad = append(bad, "PHONE_ENC_KEY (openssl rand -hex 32)")
	}
	if c.DatabaseURL == "" {
		bad = append(bad, "DATABASE_URL")
	}
	if len(c.InternalToken) < 24 || strings.Contains(c.InternalToken, "ganti") || c.InternalToken == "dev-internal" {
		bad = append(bad, "INTERNAL_TOKEN (min. 24 karakter acak)")
	}
	if !strings.HasPrefix(c.PublicURL, "https://") {
		bad = append(bad, "PUBLIC_URL harus https://")
	}
	if len(bad) > 0 {
		return fmt.Errorf("konfigurasi produksi belum aman: %s", strings.Join(bad, ", "))
	}
	return nil
}
