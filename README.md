# undangan-lirasa — Lirasa by ARVEPoS

Satu program Go: **API + website + dashboard + halaman undangan**. React di-compile lalu
di-embed ke binary Go, jadi di server cukup **satu file** `undangan-lirasa`.

| | |
|---|---|
| Backend | Go 1.23 (stdlib `net/http`), PostgreSQL/Neon (pgx), migrasi otomatis |
| Frontend | React 19 + TypeScript (esbuild), Tailwind v4 di dashboard |
| Login | Email + kata sandi (bcrypt), verifikasi kode lewat Gmail SMTP |
| Gambar | Cloudinary (foto undangan & ornamen tema) |
| Bayar | Tripay (bawaan), Midtrans Snap atau iPaymu, dipilih lewat `PAYMENT_GATEWAY`; pembeli luar negeri bayar dengan kartu internasional lewat Midtrans (mode `fake` untuk coba lokal) |

---

## 1. Install pertama kali

Butuh: **Go 1.23+** dan **Node.js 20+** (`go version`, `node -v`).

```bash
cd undangan-lirasa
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
| `super@lirasa.test` | superadmin | `123456` |
| `admin@lirasa.test` | admin | `123456` |
| `client@lirasa.test` | pelanggan | `123456` |

Akun ini hanya ada di mode lokal (tanpa `DATABASE_URL`). Akun superadmin juga meminta kode masuk, yang di lokal tercetak di terminal.

Kode verifikasi email tercetak di terminal selama SMTP belum diisi.

| URL | Isi |
|---|---|
| `/` | website |
| `/app/` | dashboard (masuk/daftar, editor, tamu, RSVP, bayar, admin) |
| `/app/pesanan` | riwayat pesanan: lanjutkan, cek, atau batalkan tagihan yang belum dibayar |
| `/demo-kawung-emas`, `/demo-mewah`, `/demo-botanikal` | contoh undangan |
| `/sitemap.xml`, `/robots.txt` | untuk Google: sitemap berisi halaman statis, semua halaman tema & blog hasil prerender, dan undangan yang memilih tampil di Google (tanpa `lastmod`) |

Opsi: `go run main.go -skip-build` (langsung jalan) · `go run main.go -build-only` (hanya build React).

## 3. Build untuk server

```bash
go run main.go -build-only                                   # build React terbaru
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o undangan-lirasa main.go
```
Hasilnya satu file `undangan-lirasa` (sekitar 15 MB) berisi semua halaman. Salin ke server bersama `.env`, lalu jalankan `./undangan-lirasa`.
Server tidak butuh Node, folder `apps/`, atau file lain.
Build untuk OS lain: `GOOS=linux GOARCH=amd64 go build …` (Windows: `GOOS=windows`, hasilnya `tandang.exe`).

Pakai ARVEDEPLOY (deploy otomatis setiap push): lihat `docs/DEPLOY.md`. Tanpa `ADDR`, server listen di `127.0.0.1:$PORT` bila `PORT` diisi.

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
| `PAYMENT_GATEWAY` | kosong | kosong = otomatis (Tripay bila kuncinya ada, lalu Midtrans, lalu iPaymu); `tripay`, `midtrans` atau `ipaymu` memaksa gateway untuk tagihan **baru** |
| `MIDTRANS_MODE` | `fake` | `sandbox` atau `production` + `MIDTRANS_SERVER_KEY` (wajib bila `PAYMENT_GATEWAY=midtrans`; juga menyalakan pilihan "Bayar dari luar negeri") |
| `TRIPAY_MODE` | `fake` | `sandbox` atau `production` + `TRIPAY_API_KEY`, `TRIPAY_PRIVATE_KEY`, `TRIPAY_MERCHANT_CODE` (wajib bila `PAYMENT_GATEWAY=tripay`), `TRIPAY_METHOD` (bawaan `QRIS`) |
| `IPAYMU_MODE` | `fake` | `production` + `IPAYMU_VA`, `IPAYMU_API_KEY` (boleh kosong di produksi bila gateway yang dipakai Tripay atau Midtrans) |
| `ARVE_AGENT_REPORT_URL`, `ARVE_AGENT_REPORT_TOKEN` | kosong = mati | opsional, ringkasan harian ke ARVE Agent (lihat bawah) |

Di mode `production`, server **menolak start** bila rahasia masih bawaan, `PUBLIC_URL` bukan https, atau SMTP kosong.

### Gateway bawaan: Tripay
`PAYMENT_GATEWAY` kosong berarti gateway dipilih otomatis untuk tagihan baru:
1. **Tripay** bila `TRIPAY_MODE` dan ketiga kunci Tripay terisi (di dev, simulator Tripay selalu ada, jadi dev memakai Tripay);
2. kalau Tripay belum siap, **Midtrans** bila `MIDTRANS_SERVER_KEY` terisi;
3. kalau keduanya belum siap, **iPaymu**.

Jadi deploy yang env Tripay-nya belum diisi tidak rusak: tetap memakai gateway yang kuncinya sudah ada (sekarang iPaymu).
Begitu kunci Tripay diisi dan redeploy, tagihan baru otomatis lewat Tripay. Isi `PAYMENT_GATEWAY=ipaymu|midtrans|tripay` untuk memaksa satu gateway.
Server menolak start di produksi bila tidak ada satu pun gateway yang siap. Baris log "PAYMENT_GATEWAY kosong: gateway dipilih otomatis"
dan "Lirasa API berjalan" menunjukkan gateway yang dipakai.

### Pembeli dari luar negeri (kartu internasional)
Bila Midtrans dikonfigurasi (`MIDTRANS_MODE=sandbox|production` + `MIDTRANS_SERVER_KEY`), halaman bayar menampilkan pilihan
**"Bayar dari luar negeri"**. Tagihannya dibuat lewat Snap Midtrans **khusus kartu** (`enabled_payments: ["credit_card"]`, 3D Secure wajib),
apa pun gateway bawaannya, dan disimpan dengan `orders.gateway = midtrans_card`. Harga tetap rupiah; bank penerbit kartu mengonversi ke mata uang pembeli.
Verifikasinya sama dengan Midtrans biasa (signature + GET Status, `capture` + `fraud_status=accept` atau `settlement`, nominal sama persis).
`GET /api/v1/packages` mengembalikan `payment.gateway` dan `payment.card_intl` untuk halaman bayar.

Mengapa lewat Midtrans: Midtrans menyebut transaksi hanya dalam IDR, kartu bank luar negeri bisa diterima dan Visa/Mastercard
mengonversi kurs ([docs.midtrans.com: IDR](https://docs.midtrans.com/docs/can-i-receive-payments-using-other-currency-than-idr),
[docs.midtrans.com: kartu bank luar negeri](https://docs.midtrans.com/docs/can-i-receive-payments-from-a-foreign-issuing-bank)).
Dokumentasi Tripay tidak menyebut dukungan kartu luar negeri, jadi pembeli luar negeri tidak diarahkan ke Tripay.
Aktifkan metode Kartu Kredit di dashboard Midtrans (perlu persetujuan Midtrans) sebelum memakai pilihan ini di produksi.

### Midtrans
Tagihan baru dibuat lewat gateway di `PAYMENT_GATEWAY`. Order yang sudah ada tetap diselesaikan lewat gateway yang membuatnya
(kolom `orders.gateway`, migrasi `00014`), jadi tagihan iPaymu lama tetap bisa lunas setelah gateway diganti, dan sebaliknya.
Tagihan pending dari gateway lain tidak dipakai ulang: pelanggan yang bayar lagi mendapat tagihan baru lewat gateway aktif.

Cara memasang:
1. Daftar di **dashboard.midtrans.com** (akun bisnis, isi data usaha dan rekening pencairan). Sambil menunggu verifikasi, mode Sandbox sudah bisa dipakai.
2. Buka **Settings > Access Keys**. Salin **Server Key** (Sandbox diawali `SB-Mid-server-`). Client Key tidak dipakai, karena pembayaran memakai halaman Snap (redirect).
3. Buka **Settings > Payment > Notification URL**, isi `https://lirasa.arvepos.com/api/v1/webhooks/midtrans`.
   Server juga mengirim URL ini per transaksi (header `X-Override-Notification`), sehingga notifikasi tetap sampai ke Lirasa.
   Pakai akun/merchant Midtrans khusus Lirasa (kunci di env Lirasa sendiri). Satu akun untuk beberapa usaha hanya bila Midtrans mengizinkannya.
   Finish/Unfinish/Error Redirect URL boleh kosong; finish URL dikirim server per transaksi ke halaman status `/app/bayar/{ref}`.
4. Isi `.env` lalu redeploy:
   ```
   PAYMENT_GATEWAY=midtrans
   MIDTRANS_MODE=sandbox          # ganti production setelah akun Midtrans aktif
   MIDTRANS_SERVER_KEY=SB-Mid-server-xxxx
   ```
5. Aktifkan metode bayar (QRIS, VA, e-wallet, gerai retail, kartu) di dashboard Midtrans sesuai yang disetujui.

Server menolak start bila `PAYMENT_GATEWAY=midtrans` tetapi `MIDTRANS_SERVER_KEY` kosong atau `MIDTRANS_MODE=fake` di produksi.
Baris log "Lirasa API berjalan" memuat `gateway` yang aktif.

Keamanan alur Midtrans:
- Notifikasi diperiksa `signature_key` = SHA512(order_id + status_code + gross_amount + Server Key); yang salah ditolak 401 dan tidak dicatat.
- Isi notifikasi tidak pernah dipakai sebagai bukti lunas. Status selalu dicek ulang ke GET Status Midtrans (`/v2/{order_id}/status`).
  Lunas hanya bila `settlement`, atau `capture` dengan `fraud_status=accept`; `order_id` dan `gross_amount` harus sama persis dengan tagihan.
  `expire`/`cancel` mengedaluwarsakan tagihan; `pending`, `deny`, dan `capture` + `challenge` belum lunas.
- Notifikasi ganda dicatat sekali (idempotency key `midtrans:{transaction_id}:{status}:{fraud}`); kiriman ulang untuk order yang masih pending dicek ulang.
- Gagal menghubungi Midtrans dijawab 503 supaya Midtrans mengulang; order tidak dikenal (tombol tes di dashboard) dijawab 200.
- Polling cadangan dan halaman status `/app/bayar/{ref}` juga mengecek ulang ke Midtrans.
- Mode `fake` (dev) memakai simulator `/dev/midtrans/{ref}` yang mengirim notifikasi bertanda tangan.

### Tripay (gateway bawaan)
Tripay memakai closed payment: satu metode per tagihan (`TRIPAY_METHOD`, bawaan `QRIS`; contoh lain `BRIVA`, `BCAVA`, `MANDIRIVA`,
`ALFAMART`), lalu pelanggan diarahkan ke halaman checkout Tripay.

Batas bayar mengikuti rentang tiap channel di tabel "Daftar Channel & Biaya" [dokumentasi Tripay](https://tripay.co.id/developer):
**QRIS paling lama 60 menit** (juga DANA, ShopeePay, QRIS ShopeePay), BSIVA/MUAMALATVA 3 jam, VA lain dan gerai 24 jam.
Channel yang tidak ada di tabel (mis. `BRIVA`) memakai 24 jam, bawaan Tripay. Order ikut batas yang sama (`orders.expires_at`),
jadi link QRIS yang sudah lewat 60 menit tidak dipakai ulang; "Bayar sekarang" membuat tagihan baru.

Cara memasang:
1. Daftar di **tripay.co.id** sebagai merchant, pakai merchant khusus Lirasa (satu merchant per usaha; satu merchant untuk beberapa usaha hanya bila Tripay mengizinkannya).
2. Di menu **Merchant > Detail** (mode Sandbox dulu), salin **API Key**, **Private Key** dan **Kode Merchant**.
3. Isi **URL Callback** merchant dengan `https://lirasa.arvepos.com/api/v1/webhooks/tripay`. Server juga mengirim URL ini per transaksi (`callback_url`).
4. Isi `.env` lalu redeploy:
   ```
   PAYMENT_GATEWAY=tripay
   TRIPAY_MODE=sandbox            # ganti production setelah merchant aktif
   TRIPAY_API_KEY=DEV-xxxx
   TRIPAY_PRIVATE_KEY=xxxxx-xxxxx-xxxxx-xxxxx-xxxxx
   TRIPAY_MERCHANT_CODE=T0000
   TRIPAY_METHOD=QRIS
   ```

Keamanan alur Tripay: callback wajib `X-Callback-Signature` = HMAC-SHA256(body mentah, Private Key) (salah = 401), event selain
`payment_status` diabaikan, dan status selalu dicek ulang lewat `transaction/detail` dengan reference milik order itu.
Lunas hanya bila `PAID`, `merchant_ref` sama dan nominal sama dengan tagihan (boleh ditambah biaya yang dibebankan ke pembeli).
`EXPIRED`/`FAILED` mengedaluwarsakan tagihan. Callback ganda dicatat sekali; polling dan halaman status ikut mengecek ulang.
Mode `fake` memakai simulator `/dev/tripay/{reference}`.

### Cek kredensial iPaymu
Bila bayar gagal dengan log `iPaymu gagal membuat tagihan ... 401 unauthorized signature`, jalankan di server:
```bash
scripts/cek-ipaymu.sh /path/ke/.env production
```
Catatan: body permintaan ke iPaymu dikirim tanpa escape HTML (`&` tetap `&`, bukan `\u0026`); escape itu membuat iPaymu menolak tanda tangan bila nama pasangan memuat "&".

Klien iPaymu mengikuti implementasi `arvepos` yang sudah berjalan di produksi: urutan field body tetap, `qty` dan `price` berupa angka, header `timestamp` dalam WIB (UTC+7).

Tambahkan argumen ketiga `payment` untuk juga mengirim permintaan pembayaran dengan bentuk body yang sama seperti aplikasi (membuat satu tagihan uji Rp10.000 yang tidak perlu dibayar). Baris "Lirasa API berjalan" di log memuat `revisi` (commit build) untuk memastikan versi yang berjalan.

Skrip mengirim permintaan cek saldo bertanda tangan memakai VA dan API key dari `.env` (kunci tidak dicetak). HTTP 200 berarti kredensial benar; 401 berarti VA atau API key salah, atau akun belum aktif untuk API.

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

### Perilaku pembayaran dan status undangan
- **Bayar sekarang** memakai ulang tagihan pending yang masih berlaku (paket, jenis, dan promo sama), jadi tidak ada tagihan menggantung. Tagihan berlaku 24 jam, kecuali Tripay yang mengikuti batas channel (QRIS 60 menit).
- **Gateway gagal** (iPaymu atau Midtrans) saat membuat tagihan: pelanggan melihat HTTP 502 "layanan pembayaran sedang bermasalah, coba lagi sebentar"; order dibatalkan otomatis dan penyebab asli ada di log server (`gateway gagal membuat tagihan`).
- **Batalkan tagihan** (`POST /api/v1/orders/{ref}/cancel`): hanya di database, belum membatalkan di iPaymu atau Midtrans. Undangan yang belum pernah lunas kembali ke `draft`.
- **Hapus undangan**: undangan hilang dari daftar (status `archived`, slug dibebaskan). Tamu, RSVP, dan ucapan ikut terhapus; data pembayaran yang belum lunas (pending, kedaluwarsa, gagal) ikut dihapus, sedangkan order lunas dan refund tetap disimpan. Undangan yang pernah dibayar atau sudah dibersihkan sistem juga tidak tampil di daftar.
- Migrasi `00012` mengarsipkan draft lama yang kontennya sudah kosong (sisa hapus versi sebelumnya) supaya tidak tampil lagi.
- Halaman `/app/masuk` otomatis mengarahkan pengguna yang sudah login ke beranda dashboard.
- **Membuat undangan wajib login.** Draft anonim dan penyimpanan draft di browser sudah dihapus; `POST /api/v1/invitations` mengembalikan 401 bila belum masuk. Tema yang diklik ("Pakai tema ini") dan paket yang dipilih di halaman harga disimpan di tab itu: setelah daftar/masuk, draft tema tersebut langsung dibuat dan paketnya sudah terpilih saat membayar.
- **Halaman `/kontak`** diisi dari Admin > Pengaturan situs (email, WhatsApp, alamat), tanpa build ulang. Isi sebelum menerima pembayaran; selama kosong halamannya menulis "Alamat kontak sedang disiapkan".
- **Bayar lagi**: dari halaman Pesanan atau status pembayaran, tagihan dibuat ulang dengan paket yang sama dan langsung diarahkan ke halaman pembayaran gateway aktif (tanpa memilih paket lagi).
- **Pembayaran terlambat** (tagihan sudah kedaluwarsa, dibatalkan, atau ordernya sudah dihapus tetapi pelanggan tetap membayar): callback dicek ulang ke gateway order itu; bila lunas, kasus masuk antrean refund. Undangan tidak diaktifkan.
- **Pembayaran untuk undangan yang tidak bisa diaktifkan** (mis. sudah diarsipkan): order tetap tercatat lunas, undangan tidak berubah, dan kasus muncul di `GET /api/v1/admin/refund-queue` untuk refund manual.
- **Bayar manual** (superadmin, `POST /api/v1/admin/orders/{ref}/pay`): lewat jalur yang sama dengan pembayaran gateway, undangan ikut aktif. Hanya untuk order pending.

### Laporan harian ke ARVE Agent
Bila `ARVE_AGENT_REPORT_URL` (mis. `https://agent.domainmu/api/v1/reports/ingest`) dan `ARVE_AGENT_REPORT_TOKEN`
(token `arvr_...` dari `arve laporan add lirasa "Lirasa"`) diisi, server mengirim ringkasan hari kemarin dan
lusa (WIB) sekali sehari, dengan Bearer token dan tanda tangan HMAC. Tugasnya berjalan tiap 30 menit lewat lock
yang sama dengan tugas latar lain dan mencoba lagi bila gagal; penerima menimpa laporan bertanggal sama.

Isinya (`kind` = `daily_summary`, skema `lirasa.daily.v1`) hanya angka: order dibuat per status, order lunas dan
pendapatannya per paket dan jenis (new/upgrade/extend), diskon, refund, undangan dibuat dan terbit per tema,
jumlah undangan per status, dan pengguna baru. Tidak ada nama, email, nomor HP, slug undangan, data tamu, RSVP,
atau ucapan. Alamat harus https (http hanya untuk localhost). Kode: `server/internal/agentreport`. Panduan
penerima ada di repo arve-agent: `docs/REPORT_INGEST.md`.

## 5. Keamanan

- Kata sandi disimpan dengan **bcrypt** (cost 12), minimal 8 karakter, dan tidak pernah dikirim ke browser.
- Kode email 6 digit: disimpan sebagai HMAC, berlaku 15 menit, sekali pakai, maksimal 5 kali salah.
- **Super Admin masuk dua langkah:** setelah kata sandi benar, kode 6 digit dikirim ke emailnya dan wajib diisi setiap kali masuk. Jadi SMTP harus hidup agar Super Admin bisa masuk.
- Kata sandi akun baru ditetapkan saat **verifikasi**, oleh pemegang kode dari email. Orang yang mendaftarkan email milik orang lain tidak bisa menentukan kata sandinya.
- Login, daftar, dan reset dibatasi per IP dan per email (rate limit), dengan respons yang sama untuk email terdaftar maupun tidak. Login: 30 per IP, 10 per IP + email, dan 100 per email dari semua alamat, per 15 menit, supaya orang lain tidak bisa mengunci akun Anda.
- RSVP dan ucapan: 10 per 10 menit per alamat IP untuk satu undangan, 60 per alamat IP untuk semua undangan, dan 600 per undangan.
- Alamat pengunjung diambil dari header `X-Real-IP`, hanya bila koneksi datang dari server sendiri (`127.0.0.1`, yaitu nginx). Lihat `docs/DEPLOY.md`.
- Bila Redis bermasalah, batas percobaan pindah ke memori server, tidak mati.
- Logout dan ganti kata sandi mematikan **semua sesi akun itu di semua perangkat** (kolom `users.session_version`, migrasi `00015`), jadi cookie yang dicuri tidak berlaku lagi.
- Logout selalu menghapus cookie sesi dan CSRF (termasuk bila `COOKIE_DOMAIN` diisi, dan tanpa pemeriksaan CSRF).
- CSP hanya mengizinkan skrip dari domain sendiri (`script-src 'self'`), tanpa skrip inline dan atribut `onclick`/`onload`. Skrip website ada di `apps/web/src/web.js`.
- Link peta di undangan hanya menerima `https://`.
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

Rilis perbaikan checkout: lihat `docs/CUTOVER-checkout-diarsipkan.md`.

Tes: `go test ./...` (tambahkan `TANDANG_TEST_PG=postgres://…` untuk menguji store Postgres sungguhan).
