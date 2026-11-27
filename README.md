# undangan-niskala — Niskala by ARVEPoS

Satu program Go: **API + website + dashboard + halaman undangan**. React di-compile lalu
di-embed ke binary Go, jadi di server cukup **satu file** `undangan-niskala`.

| | |
|---|---|
| Backend | Go 1.23 (stdlib `net/http`), PostgreSQL/Neon (pgx), migrasi otomatis |
| Frontend | React 19 + TypeScript (esbuild), Tailwind v4 di dashboard |
| Login | Email + kata sandi (bcrypt), verifikasi kode lewat Gmail SMTP |
| Gambar | Cloudinary (foto undangan & ornamen tema) |
| Bayar | iPaymu (mode `fake` untuk coba lokal) |

---

## 1. Install pertama kali

Butuh: **Go 1.23+** dan **Node.js 20+** (`go version`, `node -v`).

```bash
cd undangan-niskala
go mod tidy          # sekali saja: unduh library Go + buat go.sum
cp .env.example .env # boleh dibiarkan apa adanya untuk coba lokal
```
`npm install` tidak perlu dijalankan manual. `go run main.go` melakukannya sendiri saat pertama kali.

## 2. Jalankan (lokal)

```bash
go run main.go
```
Buka **http://localhost:8080**. Perintah ini:
1. build React bila ada file yang berubah (sekitar 1–5 detik),
2. menjalankan server di port 8080.

Tanpa `DATABASE_URL`, data disimpan di memori dan sudah berisi data contoh (hilang saat server dimatikan).

| Akun contoh | Peran | Kata sandi |
|---|---|---|
| `super@niskala.test` | superadmin | `123456` |
| `admin@niskala.test` | admin | `123456` |
| `client@niskala.test` | pelanggan | `123456` |

Akun ini hanya ada di mode lokal (tanpa `DATABASE_URL`).

Kode verifikasi email tercetak di terminal selama SMTP belum diisi.

| URL | Isi |
|---|---|
| `/` | website |
| `/app/` | dashboard (masuk/daftar, editor, tamu, RSVP, bayar, admin) |
| `/demo-kawung-emas`, `/demo-mewah`, `/demo-botanikal` | contoh undangan |

Opsi: `go run main.go -skip-build` (langsung jalan) · `go run main.go -build-only` (hanya build React).

## 3. Build untuk server

```bash
go run main.go -build-only                                   # build React terbaru
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o undangan-niskala main.go
```
Hasilnya satu file `undangan-niskala` (sekitar 15 MB) berisi semua halaman. Salin ke server bersama `.env`, lalu jalankan `./undangan-niskala`.
Server tidak butuh Node, folder `apps/`, atau file lain.
Build untuk OS lain: `GOOS=linux GOARCH=amd64 go build …` (Windows: `GOOS=windows`, hasilnya `tandang.exe`).

Pakai Docker: `docker build -t tandang . && docker run --env-file .env -p 8080:8080 tandang`.

## 4. Isi `.env`

| Variabel | Lokal | Produksi |
|---|---|---|
| `APP_ENV` | `development` | `production` |
| `PUBLIC_URL` | `http://localhost:8080` | `https://domainmu.id` (wajib https) |
| `DATABASE_URL` | kosong = memori | Neon **pooled** (host `-pooler`, `sslmode=require`) |
| `DATABASE_URL_DIRECT` | kosong | Neon **direct** (tanpa `-pooler`), dipakai untuk migrasi |
| `AUTO_MIGRATE` | `true` | `true` = migrasi otomatis saat start; `false` = manual |
| `SESSION_SECRET`, `PHONE_ENC_KEY`, `INTERNAL_TOKEN` | boleh bawaan | **wajib** acak: `openssl rand -hex 32` |
| `SMTP_USER`, `SMTP_PASS` | kosong = kode di terminal | Gmail + App Password (lihat bawah) |
| `REDIS_URL` | kosong | opsional, perlu bila server lebih dari satu |
| `CLOUDINARY_*` | kosong | wajib untuk upload foto pasangan |
| `IPAYMU_MODE` | `fake` | `production` + `IPAYMU_VA`, `IPAYMU_API_KEY` |

Di mode `production`, server **menolak start** bila rahasia masih bawaan, `PUBLIC_URL` bukan https, atau SMTP kosong.

### Gmail SMTP (kode verifikasi)
1. Aktifkan **2-Step Verification** di akun Google pengirim.
2. Buka **myaccount.google.com/apppasswords**, buat App Password (16 huruf).
3. Isi `.env`:
   ```
   SMTP_USER=emailmu@gmail.com
   SMTP_PASS=abcd efgh ijkl mnop
   ```
   Host dan port sudah bawaan (`smtp.gmail.com:587`, wajib TLS). Gmail gratis bisa mengirim sekitar 500 email per hari.

### Neon PostgreSQL
Buat project di neon.tech, salin dua connection string (pooled dan direct) ke `.env`, biarkan `AUTO_MIGRATE=true`, lalu jalankan `go run main.go`.
Tabel dibuat otomatis. Migrasi memakai tabel `goose_db_version` (kompatibel dengan `goose`) dan dikunci,
jadi aman dijalankan berulang kali dan dari beberapa server sekaligus.

## 5. Keamanan

- Kata sandi disimpan dengan **bcrypt** (cost 12), minimal 8 karakter, dan tidak pernah dikirim ke browser.
- Kode email 6 digit: disimpan sebagai HMAC, berlaku 15 menit, sekali pakai, maksimal 5 kali salah.
- Login, daftar, dan reset dibatasi per IP dan per email (rate limit), dengan respons yang sama untuk email terdaftar maupun tidak.
- Sesi memakai cookie HttpOnly bertanda tangan + CSRF token. Nomor HP tamu dienkripsi AES-GCM.
- Image Docker: distroless, non-root, tanpa shell.

## 6. Struktur

```
main.go                 titik masuk (go run / go build)
server/app/             wiring server, data contoh
server/internal/        auth, httpapi, store (memori & Postgres), payment, invitation, media
server/db/migrations/   SQL (ikut ter-embed untuk AUTO_MIGRATE)
server/web/files/       hasil build React → di-embed ke binary
apps/web  apps/app  apps/invite   React: website, dashboard, runtime undangan
packages/themes         tema undangan (Botanikal, Mewah, Kawung Emas)
assets/ornamen-klasik/  file asli ornamen (sudah di Cloudinary tandang/klasik/)
```
Panduan tema: `THEMES.md` · lisensi ornamen: `ORNAMEN.md`.

Tes: `go test ./...` (tambahkan `TANDANG_TEST_PG=postgres://…` untuk menguji store Postgres sungguhan).
