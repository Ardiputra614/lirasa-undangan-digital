package app

import (
	"context"
	"encoding/hex"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"runtime/debug"
	"syscall"
	"time"

	"undangan-lirasa/server/internal/agentreport"
	"undangan-lirasa/server/internal/auth"
	"undangan-lirasa/server/internal/config"
	"undangan-lirasa/server/internal/httpapi"
	"undangan-lirasa/server/internal/invitation"
	"undangan-lirasa/server/internal/jobs"
	"undangan-lirasa/server/internal/media"
	"undangan-lirasa/server/internal/payment"
	"undangan-lirasa/server/internal/ratelimit"
	"undangan-lirasa/server/internal/redisx"
	"undangan-lirasa/server/internal/store"
)

type redisLock struct{ c *redisx.Client }

func (l redisLock) TryLock(name string, ttl time.Duration) bool {
	v, err := l.c.Do("SET", "lock:"+name, "1", "NX", "PX", itoa(ttl.Milliseconds()-500))
	return err == nil && v == "OK"
}

func itoa(n int64) string {
	return string([]byte(func() []byte {
		b := []byte{}
		for n > 0 || len(b) == 0 {
			b = append([]byte{byte('0' + n%10)}, b...)
			n /= 10
		}
		return b
	}()))
}

// Run menjalankan server Lirasa (API + web + dashboard + undangan) sampai menerima SIGINT/SIGTERM.
func Run() {
	cfg := config.Load()
	log := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	if cfg.Dev() {
		log = slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	}
	if err := cfg.CheckProduction(); err != nil {
		log.Error(err.Error())
		os.Exit(1)
	}

	// Store: Postgres (Neon) bila DATABASE_URL diisi, selain itu memori + data contoh.
	st, err := openStore(cfg, log)
	if err != nil {
		log.Error("database", "err", err)
		os.Exit(1)
	}

	var limiter ratelimit.Limiter = ratelimit.NewMemory()
	var kv auth.KV = auth.NewMemKV()
	var locker jobs.Locker = jobs.NoLock{}
	if cfg.RedisURL != "" {
		rc, err := redisx.New(cfg.RedisURL)
		if err != nil {
			log.Error("redis", "err", err)
			os.Exit(1)
		}
		limiter, kv, locker = ratelimit.Redis{C: rc, Fallback: ratelimit.NewMemory()}, rc, redisLock{rc}
		log.Info("redis terhubung")
	} else {
		log.Warn("REDIS_URL kosong: rate limit & kode email memakai memori (cukup untuk 1 server)")
	}

	phoneKey, err := hex.DecodeString(cfg.PhoneKey)
	if err != nil || len(phoneKey) != 32 {
		log.Error("PHONE_ENC_KEY harus 64 karakter hex (32 byte)")
		os.Exit(1)
	}

	switch cfg.PaymentGateway {
	case "", payment.GatewayIPaymu, payment.GatewayMidtrans, payment.GatewayTripay:
	default:
		log.Error("PAYMENT_GATEWAY harus kosong (otomatis), ipaymu, midtrans atau tripay", "nilai", cfg.PaymentGateway)
		os.Exit(1)
	}
	var gw payment.Gateway
	var fake *payment.Fake
	ipaymuReady := true
	switch cfg.IPaymuMode {
	case "sandbox", "production":
		gw = payment.NewIPaymu(cfg.IPaymuVA, cfg.IPaymuAPIKey, cfg.IPaymuMode == "sandbox")
	default:
		if !cfg.Dev() {
			if cfg.PaymentGateway == payment.GatewayIPaymu {
				log.Error("IPAYMU_MODE=fake dilarang di produksi")
				os.Exit(1)
			}
			// Gateway lain dipakai dan iPaymu belum dikonfigurasi: klien iPaymu tetap ada untuk order iPaymu lama
			// (bila ada), tetapi panggilannya akan gagal sampai IPAYMU_MODE/IPAYMU_VA/IPAYMU_API_KEY diisi.
			// Bila ternyata tidak ada gateway lain yang siap, server berhenti di bawah.
			ipaymuReady = false
			gw = payment.NewIPaymu(cfg.IPaymuVA, cfg.IPaymuAPIKey, false)
		} else {
			fake = payment.NewFake(cfg.PublicURL)
			gw = fake
		}
	}

	var mt payment.Midtrans
	var fakeMT *payment.FakeMidtrans
	switch cfg.MidtransMode {
	case "sandbox", "production":
		if cfg.MidtransServerKey == "" {
			if cfg.PaymentGateway == payment.GatewayMidtrans {
				log.Error("MIDTRANS_SERVER_KEY wajib diisi bila PAYMENT_GATEWAY=midtrans")
				os.Exit(1)
			}
			log.Warn("MIDTRANS_SERVER_KEY kosong, Midtrans tidak dipakai")
		} else {
			mt = payment.NewMidtrans(cfg.MidtransServerKey, cfg.MidtransMode == "production")
		}
	default:
		if cfg.Dev() {
			fakeMT = payment.NewFakeMidtrans(cfg.PublicURL)
			mt = fakeMT
		} else if cfg.PaymentGateway == payment.GatewayMidtrans {
			log.Error("MIDTRANS_MODE=fake dilarang di produksi; isi MIDTRANS_MODE=sandbox atau production")
			os.Exit(1)
		}
	}

	httpc := &http.Client{Timeout: 10 * time.Second}
	cloud := &media.Cloudinary{CloudName: cfg.CloudName, APIKey: cfg.CloudAPIKey, APISecret: cfg.CloudSecret, UploadPreset: cfg.CloudPreset, HTTP: httpc, Now: time.Now}
	purger := &httpapi.CloudflarePurger{ZoneID: cfg.CFZoneID, Token: cfg.CFAPIToken, PublicURL: cfg.PublicURL, HTTP: httpc, Log: log}
	// Email (kode verifikasi & reset kata sandi): SMTP Gmail + App Password. Kosong = kode dicetak di log (dev).
	var mailer auth.Mailer = auth.LogMailer{Log: log}
	if cfg.SMTPHost != "" && cfg.SMTPUser != "" && cfg.SMTPPass != "" {
		mailer = auth.SMTPMailer{Host: cfg.SMTPHost, Port: cfg.SMTPPort, User: cfg.SMTPUser, Pass: cfg.SMTPPass, From: cfg.SMTPFrom}
		log.Info("SMTP aktif", "host", cfg.SMTPHost, "user", cfg.SMTPUser)
	} else if !cfg.Dev() {
		log.Error("SMTP_HOST/SMTP_USER/SMTP_PASS wajib diisi di produksi (kode verifikasi email)")
		os.Exit(1)
	}

	invSvc := &invitation.Service{Store: st, Limiter: limiter, Captcha: &httpapi.Turnstile{Secret: cfg.TurnstileSecret, HTTP: httpc}, PhoneKey: phoneKey, Now: time.Now}
	var tp payment.Tripay
	var fakeTP *payment.FakeTripay
	switch cfg.TripayMode {
	case "sandbox", "production":
		if cfg.TripayAPIKey == "" || cfg.TripayPrivateKey == "" || cfg.TripayMerchant == "" {
			if cfg.PaymentGateway == payment.GatewayTripay {
				log.Error("TRIPAY_API_KEY, TRIPAY_PRIVATE_KEY dan TRIPAY_MERCHANT_CODE wajib diisi bila PAYMENT_GATEWAY=tripay")
				os.Exit(1)
			}
			log.Warn("kunci Tripay belum lengkap, Tripay tidak dipakai")
		} else {
			tp = payment.NewTripay(cfg.TripayAPIKey, cfg.TripayPrivateKey, cfg.TripayMerchant, cfg.TripayMethod, cfg.TripayMode == "production")
		}
	default:
		if cfg.Dev() {
			fakeTP = payment.NewFakeTripay(cfg.PublicURL)
			tp = fakeTP
		} else if cfg.PaymentGateway == payment.GatewayTripay {
			log.Error("TRIPAY_MODE=fake dilarang di produksi; isi TRIPAY_MODE=sandbox atau production")
			os.Exit(1)
		}
	}

	paySvc := &payment.Service{Store: st, Gateway: gw, Midtrans: mt, Tripay: tp, Active: cfg.PaymentGateway, Notify: httpapi.LogNotifier{Log: log}, Purge: purger, Media: cloud,
		PublicURL: cfg.PublicURL, APIURL: cfg.APIURL, Now: time.Now, Log: log}
	active := paySvc.ActiveGateway()
	if active == payment.GatewayIPaymu && !ipaymuReady {
		log.Error("tidak ada gateway pembayaran yang siap: isi kunci Tripay, Midtrans, atau iPaymu (IPAYMU_MODE=fake dilarang di produksi)")
		os.Exit(1)
	}
	if !ipaymuReady {
		log.Warn("iPaymu belum dikonfigurasi; tagihan baru memakai " + active)
	}
	if cfg.PaymentGateway == "" {
		log.Info("PAYMENT_GATEWAY kosong: gateway dipilih otomatis", "gateway", active)
	}

	app := &httpapi.App{
		Cfg: cfg, Log: log, Store: st, Limiter: limiter,
		Codes:    &auth.EmailCode{KV: kv, Mailer: mailer, Secret: []byte(cfg.SessionSecret)},
		Sessions: &auth.Sessions{Secret: []byte(cfg.SessionSecret), Secure: !cfg.Dev(), CookieDomain: cfg.CookieDomain, Now: time.Now},
		Inv:      invSvc, Pay: paySvc, Fake: fake, FakeMidtrans: fakeMT, FakeTripay: fakeTP, Cloud: cloud, Purger: purger, Now: time.Now, Started: time.Now(),
		Files: httpapi.ResolveFiles(cfg),
	}
	log.Info("frontend", "web", app.Files.Source["web"], "app", app.Files.Source["app"], "invite", app.Files.Source["invite"])
	if cfg.Dev() && cfg.DatabaseURL == "" && os.Getenv("SEED") != "0" {
		seed(context.Background(), app)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	runner := &jobs.Runner{Pay: paySvc, Log: log, Lock: locker}
	if rc := agentreport.FromEnv(); rc.Enabled() {
		if err := rc.Valid(); err != nil {
			log.Error("laporan ARVE Agent tidak aktif", "err", err)
		} else {
			runner.Report = (&agentreport.Sender{Store: st, Config: rc, Now: time.Now}).Run
			log.Info("laporan harian ke ARVE Agent aktif")
		}
	}
	runner.Start(ctx)
	if os.Getenv("PINDAH_NAMA_FOTO") == "1" && cfg.CloudSecret != "" {
		go func() {
			if locker.TryLock("pindah-nama-foto", 10*time.Minute) {
				PindahNamaFoto(ctx, st, cloud, purger, log)
			}
		}()
	}

	srv := &http.Server{Addr: cfg.Addr, Handler: app.Handler(), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 30 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: 120 * time.Second}
	go func() {
		log.Info("Lirasa API berjalan", "addr", cfg.Addr, "env", cfg.Env, "ipaymu", cfg.IPaymuMode, "midtrans", cfg.MidtransMode, "tripay", cfg.TripayMode, "gateway", paySvc.ActiveGateway(), "revisi", buildRevision())
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Error("server", "err", err)
			os.Exit(1)
		}
	}()
	<-ctx.Done()
	sctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(sctx)
}

var _ = store.ErrNotFound

// buildRevision: commit git yang tertanam saat build, supaya jelas versi mana yang sedang berjalan.
func buildRevision() string {
	bi, ok := debug.ReadBuildInfo()
	if !ok {
		return "tidak diketahui"
	}
	rev, dirty := "tidak diketahui", ""
	for _, kv := range bi.Settings {
		switch kv.Key {
		case "vcs.revision":
			if len(kv.Value) > 8 {
				rev = kv.Value[:8]
			} else {
				rev = kv.Value
			}
		case "vcs.modified":
			if kv.Value == "true" {
				dirty = "+lokal"
			}
		}
	}
	return rev + dirty
}
