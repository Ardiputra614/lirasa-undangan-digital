# Panduan membangun Tandang dengan AI coding

Cara pakai: taruh seluruh isi folder ini di root repo baru, lalu berikan prompt di bawah ke AI coding (Claude Code, Cursor, dan sejenisnya) satu per satu. Jangan lompat fase. Setelah setiap fase selesai, jalankan aplikasinya, cek hasilnya, baru lanjut ke fase berikutnya.

## Isi folder

| File | Isi |
| --- | --- |
| `PRD.md` | Kebutuhan produk lengkap: paket, harga, sistem, fitur, arsitektur, SEO |
| `design-system/tokens.json` | Token warna (tema Kertas & Malam), tipografi, spacing, radius |
| `design-system/README.md` | Prinsip desain, gaya penulisan, daftar larangan |
| `design-system/components/` | Contoh HTML/CSS komponen: tombol, kepala bagian, kartu RSVP |
| `mockup/tandang-3-tema.html` | Mockup interaktif 3 tema (Majalah, Nusantara Kini, Arsip). Acuan tampilan wajib |

## Prompt 0 — Aturan tetap (tempel sekali di awal, atau simpan sebagai CLAUDE.md / .cursorrules)

```
Kamu membangun "Tandang", platform undangan digital. Sumber kebenaran:
- PRD.md untuk fitur, alur bisnis, dan arsitektur.
- design-system/ untuk token dan aturan visual.
- mockup/tandang-3-tema.html untuk tampilan 3 tema pertama. Tiru tampilannya persis, jangan improvisasi gaya.

Aturan:
- Stack: Go 1.23+ (chi, pgx, sqlc, goose), PostgreSQL 16, Redis + asynq, React + Vite + TypeScript, React Router v7 untuk web marketing (prerender), Tailwind v4 hanya untuk dashboard, CSS Modules untuk tema undangan.
- Pembayaran HANYA iPaymu API v2. Status order jadi "paid" hanya setelah callback diverifikasi ulang lewat API cek transaksi iPaymu. Jangan pernah percaya isi callback mentah.
- Upload gambar HANYA Cloudinary dengan signed upload. API secret hanya di server Go.
- Semua secret lewat environment variable. Buat .env.example, jangan pernah commit .env.
- Halaman undangan publik: noindex default, OG tag dirender server, tanpa data tamu di HTML.
- Teks UI dalam Bahasa Indonesia sesuai design-system/README.md. Tanpa emoji, tanpa gradien ungu, tanpa font Inter/Poppins untuk judul.
- Tulis test untuk logika pembayaran, status undangan, dan RSVP.
- Jangan tambah fitur di luar fase yang sedang dikerjakan.
```

## Prompt 1 — Fondasi repo

```
Baca PRD.md bagian 7. Buat monorepo:
- /server (Go): struktur cmd/api, internal/{http,db,auth,payment,media,invitation}, migrasi goose untuk semua tabel di PRD 7.3, query sqlc, config dari env, healthcheck.
- /apps/web (React Router v7, prerender), /apps/app (Vite SPA dashboard), /apps/invite (Vite runtime undangan).
- /packages/themes, /packages/ui, /packages/schema.
- docker-compose untuk postgres + redis, Makefile (dev, test, migrate), GitHub Actions untuk lint + test.
Ubah design-system/tokens.json menjadi CSS variables di packages/ui/tokens.css.
Selesai = `make dev` menjalankan semua service dan /healthz mengembalikan 200.
```

## Prompt 2 — Auth

```
Implementasikan login Google (OAuth) dan OTP WhatsApp sesuai PRD (US-01, bagian 8 Keamanan).
Sesi via cookie HttpOnly + SameSite=Lax, CSRF token. Provider OTP lewat interface agar mudah diganti.
Rate limit OTP: 3 request per nomor per 10 menit di Redis. Tulis test.
```

## Prompt 3 — Tiga tema undangan

```
Port mockup/tandang-3-tema.html menjadi 3 tema React di packages/themes: majalah, nusantara, arsip.
- Satu komponen per tema, data dari satu tipe TypeScript InvitationContent (mempelai, events[], gallery[], gifts[], settings).
- Tampilan harus identik dengan mockup: font, warna, spacing, urutan bagian, interaksi (buka undangan, countdown, RSVP, salin rekening, ?to=Nama).
- Setiap tema = chunk terpisah (dynamic import). Target < 250 KB JS gzip per halaman.
- Dukung prefers-reduced-motion.
Buat halaman /dev/themes untuk melihat ketiganya dengan data contoh.
```

## Prompt 4 — Halaman undangan publik (Go)

```
Implementasikan GET /{slug} di Go sesuai PRD 7.2 "Halaman undangan":
- Render shell HTML dengan og:title, og:description, og:image (URL Cloudinary cover), preload cover, JSON data inline, lalu load chunk tema.
- Header X-Robots-Tag: noindex, nofollow kecuali invitation.indexable = true.
- Parameter ?to= di-resolve ke guest token di server. Nama tamu hanya muncul jika token valid.
- Cache-Control agar Cloudflare bisa cache per slug. Ada endpoint internal untuk purge saat konten berubah.
- Status expired menampilkan kartu "Terima kasih".
```

## Prompt 5 — Editor & upload foto

```
Bangun dashboard /apps/app: wizard 5 langkah (PRD 3, US-01) dengan live preview memakai komponen tema yang sama.
Autosave setiap 2 detik dengan debounce dan simpan offline di localStorage.
Upload foto (US-02): Go membuat signature Cloudinary di POST /api/v1/media/sign, browser upload langsung ke Cloudinary, lalu simpan public_id. Tampilkan gambar via URL transformasi f_auto,q_auto,w_480/960/1600.
```

## Prompt 6 — Tamu, RSVP, ucapan

```
Implementasikan US-03 dan US-04:
- Impor CSV tamu, generate token unik per tamu, tombol kirim via wa.me dengan template pesan yang bisa diedit.
- POST /public/{slug}/rsvp dan /wishes dengan rate limit Redis + Cloudflare Turnstile, kuota pax per tamu.
- Dashboard RSVP dengan badge Hadir/Tidak/Ragu dan export Excel.
```

## Prompt 7 — Pembayaran iPaymu

```
Implementasikan PRD 4.3 lengkap:
- POST /orders membuat order dengan harga paket yang dikunci (paket & harga dari PRD 4.1), lalu panggil iPaymu Redirect Payment (request ditandatangani HMAC-SHA256 sesuai dokumentasi iPaymu v2).
- POST /webhooks/ipaymu: simpan payload ke payment_events, cek ulang status via API cek transaksi iPaymu, cocokkan nominal + reference_id, idempoten, lalu set order paid dan invitation active + expires_at.
- Job asynq: polling status setiap 30 detik sampai 30 menit untuk order pending, kedaluwarsa tagihan 24 jam, pengingat H-14 dan H-3, hapus data + aset Cloudinary 90 hari setelah expired.
- Upgrade = bayar selisih. Kode promo persen/nominal dengan kuota.
- Mode sandbox iPaymu lewat env. Test untuk semua transisi status.
```

## Prompt 8 — Web marketing & SEO

```
Bangun /apps/web dengan React Router v7 prerender sesuai PRD 7.2:
- Halaman: /, /harga, /tema, /tema/{slug}, /blog/{slug}, dan 4 landing keyword.
- Hero landing menampilkan undangan asli dalam bingkai HP (pakai komponen tema).
- Harga diambil dari PRD 4.1, tampil jelas tanpa "hubungi kami".
- Meta title/description unik, canonical, JSON-LD (Organization, WebSite, Product+Offer, BreadcrumbList, Article), sitemap.xml dari Go, robots.txt, llms.txt.
- Lighthouse SEO 100 dan Performance >= 90 di mobile.
```

## Prompt 9 — Admin & persiapan launch

```
Buat panel admin (PRD 5.1 baris Admin): daftar order, user, moderasi ucapan, refund manual.
Tambahkan Sentry, OpenTelemetry, uptime check halaman undangan, backup Postgres harian.
Buat checklist launch: uji di in-app browser WhatsApp dan Instagram, uji beban 1.000 RPS ke halaman undangan via CDN, kebijakan privasi sesuai UU PDP.
```

## Tips

- Kalau hasil AI mulai "generik" (gradien, emoji, font Inter), tempel ulang bagian 6.2 PRD dan minta perbaikan.
- Minta AI menulis test dulu untuk pembayaran sebelum menulis kodenya.
- Simpan kredensial iPaymu dan Cloudinary sendiri. Jangan pernah tempel API key ke chat AI.
