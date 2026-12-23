# Checklist peluncuran (Prompt 9)

## Infrastruktur
- [ ] Neon: project region `aws-ap-southeast-1` (Singapura), branch `main` untuk produksi, branch `staging` untuk uji.
- [ ] `DATABASE_URL` memakai host **-pooler** + `sslmode=require`; `DATABASE_URL_DIRECT` untuk `make migrate`.
- [ ] Backup: Neon point-in-time restore aktif (plan berbayar, history retention ≥ 14 hari). Tambahan: job harian `pg_dump` ke object storage dengan retensi 14 hari.
- [ ] Uji restore dari backup ke branch Neon baru, minimal sekali sebelum launch.
- [ ] Redis dengan AOF untuk rate limit, OTP, dan lock job.
- [ ] nginx mengirim `X-Real-IP $remote_addr` ke Lirasa (ARVEDEPLOY sudah). Tanpa itu semua pengunjung berbagi satu rate limit. Bila memakai Cloudflare, atur juga `real_ip` di nginx (`docs/DEPLOY.md`).
- [ ] Cloudflare di depan: cache halaman `/{slug}` (menghormati `s-maxage`), bypass untuk `?to=`, `/app`, `/api`. Token API purge disimpan di `CLOUDFLARE_API_TOKEN`.
- [ ] Cloudflare Turnstile site key dipasang di form RSVP, secret di `TURNSTILE_SECRET`.

## Observability
- [ ] Sentry DSN di `SENTRY_DSN` (Go + frontend).
- [ ] OpenTelemetry: kirim trace ke `OTEL_EXPORTER_OTLP_ENDPOINT`. Server sudah meneruskan/membuat header `traceparent` di setiap request.
- [ ] Uptime check setiap 1 menit ke `/healthz` dan ke 3 halaman undangan aktif (`/demo-majalah` dsb.).
- [ ] Alert bila callback pembayaran gagal diverifikasi lebih dari 3 kali per jam (log `callback pembayaran`, `notifikasi Midtrans`).
- [ ] Midtrans: Notification URL `https://lirasa.arvepos.com/api/v1/webhooks/midtrans` diisi di dashboard, `MIDTRANS_MODE=production` setelah akun aktif.
- [ ] Tripay (gateway bawaan): URL Callback merchant `https://lirasa.arvepos.com/api/v1/webhooks/tripay`, `TRIPAY_MODE=production` setelah merchant aktif. Log "gateway" harus `tripay` setelah kunci diisi.
- [ ] Pembeli luar negeri: metode Kartu Kredit aktif di dashboard Midtrans; coba "Bayar dari luar negeri" di sandbox dengan kartu uji 3D Secure.

## Pembayaran
- [ ] `IPAYMU_MODE=sandbox`: uji QRIS, VA, e-wallet, retail. Pastikan callback ganda tidak menggandakan invoice.
- [ ] Uji tagihan kedaluwarsa 24 jam dan polling saat callback terlambat. Tripay QRIS: tagihan kedaluwarsa setelah 60 menit, lalu "Bayar sekarang" membuat tagihan baru.
- [ ] Ganti ke `production`, isi VA & API key produksi, uji 1 transaksi nyata lalu refund manual.

## Uji kompatibilitas
- [ ] In-app browser WhatsApp (Android & iOS): tombol buka, audio setelah tap, tinggi `100svh`, salin rekening.
- [ ] In-app browser Instagram.
- [ ] Safari iOS 16+, Chrome Android 2 versi terakhir.
- [ ] Preview link di WhatsApp/Telegram menampilkan foto sampul, judul, dan tanggal.
- [ ] `prefers-reduced-motion`: semua animasi & ornamen bergerak berhenti, musik tidak diputar.

## Beban
- [ ] Uji 1.000 RPS ke satu halaman undangan lewat CDN (mis. `k6 run` dengan 500 VU, 2 menit). Target: TTFB < 200 ms dari cache, error 0%.
- [ ] Uji 300 RPS ke `/api/v1/public/{slug}/rsvp` langsung ke origin: rate limit menolak dengan 429, server tetap stabil.

## Legal & privasi (UU PDP No. 27/2022)
- [ ] Halaman kebijakan privasi: data yang dikumpulkan, tujuan, retensi 90 hari setelah kedaluwarsa, hak hapus data.
- [ ] Persetujuan saat impor kontak (sudah ada teks di halaman Tamu).
- [ ] Tombol "hapus semua data saya" di dashboard.
- [ ] Konsultasi pajak (PPh final UMKM / PKP) dan legalitas merchant iPaymu.
