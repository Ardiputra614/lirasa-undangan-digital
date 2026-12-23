# PRD — Platform Undangan Digital (Go + React)

25 November 2026 · Nama kerja produk: **Tandang**

## 1. Ringkasan produk

**Tandang** (nama kerja) adalah platform self-service untuk membuat undangan digital berbasis web: pernikahan dulu, lalu khitanan, aqiqah, ulang tahun, dan acara kantor. Pengguna memilih tema, mengisi data, membayar, lalu undangannya langsung aktif dalam waktu kurang dari 15 menit, tanpa chat admin.

**Masalah yang diselesaikan**

- Pasar dipenuhi template yang mirip satu sama lain: ornamen bunga emas, musik autoplay, dan animasi berlebihan. Pasangan yang ingin tampil beda harus memesan desain custom dengan harga mahal dan menunggu lama.
- Banyak jasa masih manual lewat WhatsApp. Pengerjaan butuh 1–3 hari dan setiap revisi harus melewati admin.
- Biaya tersembunyi seperti tambahan untuk tamu tanpa batas atau revisi membuat pembeli tidak percaya.
- Data tamu dan foto pasangan mudah ditemukan publik karena halaman undangan ikut terindeks Google.

**Positioning:** undangan digital dengan kualitas editorial, seperti majalah atau buku, bukan seperti template marketplace. Harga transparan, editornya bisa diisi sendiri, dan privasi tamu terjaga sejak awal.

**Tujuan 12 bulan pertama**

1. 1.500 undangan berbayar, dengan rata-rata harga transaksi di atas Rp250.000.
2. 40% traffic akuisisi datang dari pencarian organik, bukan iklan.
3. Waktu dari daftar sampai undangan aktif di bawah 15 menit (median).

## 2. Pasar & kompetitor

Pasarnya ramai tapi seragam: harga jasa undangan digital di Indonesia berkisar dari Rp100 ribu sampai lebih dari Rp2 juta, dan hampir semua pemain menjual fitur yang sama. Ruang yang masih kosong ada di kualitas desain dan pengalaman self-service.

**Kisaran harga pasar 2025–2026** ([sumber](https://www.romisaputra.com/2026/05/cara-memilih-jasa-undangan-digital-pernikahan-terpercaya-di-2026.html))

| Tier pasar | Harga | Fitur umum |
| --- | --- | --- |
| Basic | Rp100–200 rb | Template siap pakai, RSVP, peta |
| Standard | Rp250–500 rb | + foto prewedding, musik, ucapan |
| Premium | Rp600 rb–1,5 jt | + animasi, video, domain custom |
| Eksklusif | Rp2 jt ke atas | Desain full custom |

**Peta kompetitor**

| Tipe pemain | Contoh | Kekuatan | Celah yang bisa kita isi |
| --- | --- | --- | --- |
| Platform terintegrasi | [Viding](https://viding.co/en/faq/undangan-digital) | Link personal per tamu, blast WhatsApp, buku tamu QR, manajemen meja | Desainnya generik dan harga untuk fitur lengkap tinggi |
| Builder gratis/murah | akanikah, sebarundangan, Menica | Murah dan cepat | Template terlihat murah, ada branding platform, iklan |
| Builder global | Canva Websites | Editor kuat dan gratis | Tidak punya RSVP, amplop digital, atau fitur khas budaya Indonesia |
| Jasa WA / marketplace | Seller Tokopedia/Lazada mulai Rp30 rb | Harga sangat murah | Manual, lambat, kualitas tidak konsisten |

**Kesimpulan:** jangan bersaing di harga paling murah. Bersaing di desain yang terlihat "mahal", proses yang selesai dalam beberapa menit, dan harga tanpa biaya tersembunyi. Transparansi harga bisa langsung jadi senjata marketing.

## 3. Target user & journey

Target utama adalah pasangan berusia 24–32 tahun di kota besar dan kota tier-2 yang menyiapkan pernikahan sendiri lewat HP. Tamu undangan adalah user kedua, dan jumlah mereka 200–800 kali lipat dari jumlah pembeli.

| Persona | Siapa | Butuh apa | Ukuran keberhasilan |
| --- | --- | --- | --- |
| Pasangan (pembeli) | Usia 24–32, peduli estetika, aktif di Instagram/Pinterest | Undangan yang terlihat beda, cepat jadi, dan mudah dibagikan ke banyak tamu | Selesai di bawah 15 menit dan tidak malu saat membagikannya |
| Keluarga (co-editor) | Orang tua atau kakak, kurang terbiasa dengan teknologi | Menambah daftar tamu dari pihak keluarga | Bisa input lewat HP tanpa perlu diajari |
| Tamu | Semua umur, kebanyakan membuka link dari WhatsApp di Android kelas menengah | Info waktu dan lokasi, RSVP, kirim hadiah | Halaman tampil di bawah 2 detik di jaringan 4G |
| Reseller / WO | Wedding organizer, MUA, percetakan | Menjual undangan ke klien dengan margin | Dashboard untuk banyak klien dan komisi |

**Journey pembeli (MVP)**

1. Masuk dari Google/Instagram ke halaman galeri tema, lalu buka live demo.
2. Klik "Pakai tema ini", daftar dengan Google atau nomor WhatsApp (OTP).
3. Isi wizard 5 langkah: mempelai, acara, foto, cerita (opsional), musik. Preview tampil langsung di samping (desktop) atau lewat toggle (mobile).
4. Pilih paket, lalu bayar dengan QRIS, e-wallet, atau VA.
5. Undangan aktif dan pembeli langsung masuk ke dashboard tamu: impor kontak, buat link personal, kirim via WhatsApp.
6. Pantau RSVP dan ucapan. Setelah hari H, undangan berubah menjadi halaman kenangan (arsip).

## 4. Model bisnis, paket & sistem

Modelnya bayar sekali per acara, bukan langganan. Yang dibeli adalah **paket**. Semua tema boleh dipakai dan diganti di paket mana pun.

### 4.1 Paket

| | Coba | Hemat | Essentials | Signature |
| --- | --- | --- | --- | --- |
| Harga | Gratis | Rp75.000 | Rp129.000 | Rp249.000 |
| Status link | Preview watermark, 3 hari | Sampai 3 bulan setelah acara | Sama | Sama |
| Link nama tamu | – | 100 | 300 | Tanpa batas |
| Link umum (tanpa nama) | Ya | **Tidak**, isi terkunci | Ya | Ya |
| Galeri foto | bebas | 3 | 5 | 10 |
| Amplop digital | – | 3 rekening | 3 rekening | 3 rekening |
| Sesi acara | – | 2 | 2 | 3 |
| Impor CSV | – | – | Ya | Ya |
| Export RSVP ke Excel | – | – | – | Ya |
| Branding platform di footer | Ada | Kecil | Kecil | Bisa dihapus |

- Upgrade ke paket lebih tinggi cukup bayar selisih.
- Nama tamu bisa diubah atau dihapus selama link-nya belum dibuka.
- Isi atau daftar tamu yang melebihi batas ditolak saat checkout, dan halaman publik hanya menampilkan sebanyak batasnya.
- Masa aktif: 3 bulan setelah acara terakhir; paling cepat 3 bulan dan paling lama 12 bulan sejak bayar. Bila tanggal acara diundur, masa aktif ikut mundur.
- Belum dijual (belum dibangun): paket Atelier, buku tamu QR, dua bahasa, domain custom, co-editor.

### 4.2 Add-on

Tidak ada add-on. Pembeli hanya membayar paket.

### 4.3 Cara kerja sistem

Siklus status undangan:

```
draft --checkout--> pending_payment --callback iPaymu + cek ulang lunas--> active --masa habis--> expired --90 hari--> data dihapus
pending_payment --tagihan kedaluwarsa 24 jam--> draft
active --upgrade (bayar selisih)--> active
expired --perpanjang Rp49 rb--> active
```

Hanya callback yang terverifikasi yang bisa mengubah status undangan menjadi `active`. Tombol "saya sudah bayar" di sisi frontend tidak pernah mengubah status.

1. **Draft gratis.** Semua orang bisa membuat dan mengedit undangan tanpa membayar. Status: `draft`. Link preview diberi watermark dan `noindex`, aktif selama 3 hari.
2. **Checkout.** Sistem membuat `order` dengan harga yang dikunci, lalu memanggil gateway aktif (`PAYMENT_GATEWAY`, bawaan Tripay closed payment satu metode; atau Midtrans Snap, atau iPaymu Redirect Payment; kosong = Tripay bila kuncinya ada, lalu Midtrans, lalu iPaymu) untuk QRIS, VA, e-wallet, retail (Alfamart/Indomaret), atau kartu. Pembeli luar negeri bisa memilih "Bayar dari luar negeri": tagihan dibuat lewat Snap Midtrans khusus kartu internasional (3D Secure, harga rupiah). Status: `pending_payment`. Tagihan kedaluwarsa dalam 24 jam; tagihan Tripay mengikuti batas channel (QRIS 60 menit).
3. **Callback pembayaran.** iPaymu memanggil `notifyUrl` (atau Midtrans mengirim HTTP notification bertanda tangan SHA512, atau Tripay mengirim callback bertanda tangan HMAC-SHA256) ke backend Go. Order menyimpan gateway yang membuatnya, jadi order lama tetap dicek ke gateway asalnya. Untuk Midtrans, status dicek ulang lewat GET Status dan nominal harus sama persis. Backend tidak langsung percaya isi callback: status dicek ulang lewat API cek transaksi iPaymu (request bertanda tangan HMAC-SHA256), nominal dan `reference_id` dicocokkan, lalu idempotency key diperiksa, lalu order ditandai `paid`. Status undangan berubah menjadi `active`, `expires_at` diisi sesuai paket, dan watermark hilang. Invoice dikirim via email dan WhatsApp.
4. **Upgrade.** Pindah ke paket yang lebih tinggi cukup membayar selisihnya. Masa aktif mengikuti paket baru dan dihitung dari tanggal pembayaran pertama.
4a. **Riwayat pesanan.** Halaman "Pesanan" di dashboard menampilkan semua tagihan pelanggan. Tagihan yang belum dibayar bisa dilanjutkan atau dibatalkan; tagihan kedaluwarsa menawarkan "Buat tagihan baru". Checkout memakai ulang tagihan pending yang masih berlaku untuk paket dan promo yang sama.
4b. **Hapus undangan.** Undangan hilang dari daftar pengguna (status `archived`), data pembayaran belum lunas (pending, kedaluwarsa, gagal) ikut dihapus; order lunas dan refund tetap disimpan. Membuat undangan dari tema wajib login; tidak ada draft anonim. "Bayar lagi" membuat ulang tagihan dengan paket yang sama dan langsung ke iPaymu.
4c. **Pembayaran untuk undangan yang sudah tidak bisa diaktifkan.** Order tetap tercatat lunas, undangan tidak berubah, kejadian dicatat sebagai `order.paid_invitation_closed` dan muncul di antrean refund admin.
5. **Masa aktif habis.** H-14 dan H-3 pengingat dikirim. Setelah lewat, status menjadi `expired` dan halaman berubah menjadi kartu "Terima kasih" sederhana. Data disimpan 90 hari sebelum foto dihapus, kecuali diperpanjang.
6. **Refund.** Uang dikembalikan penuh dalam 7 hari jika undangan belum pernah dibuka oleh lebih dari 20 tamu unik. Aturan ini tertulis jelas di halaman harga.

### 4.4 Mesin pertumbuhan

- **Footer undangan** berisi baris kecil "Dibuat dengan Tandang". Tamu yang mengkliknya mendapat diskon 10%. Setiap undangan dibuka ratusan tamu, jadi ini menjadi saluran akuisisi termurah.
- **Referral pasangan:** pemilik undangan mendapat cashback Rp25.000 untuk setiap pasangan yang membeli lewat kode mereka.
- **Reseller (WO, MUA, percetakan):** membeli kredit di muka dengan diskon 30% untuk 10 kredit atau 40% untuk 50 kredit. Mereka mendapat dashboard multi-klien dan bisa memasang logo sendiri (white-label) mulai v2.
- **Kode promo:** persen atau nominal, dengan kuota dan tanggal berlaku, untuk kerja sama dengan vendor dan pameran wedding.

### 4.5 Unit economics (perkiraan awal, validasi setelah 3 bulan)

Skenario bulan ke-12 dengan 250 order: 15% Esensial, 65% Signature, 20% Atelier. Rata-rata nilai order sekitar Rp290.000 sebelum add-on, sehingga omzet sekitar Rp72 juta per bulan. Biaya variabel terbesar adalah fee payment gateway (sekitar 0,7–2% tergantung metode), kuota Cloudinary, dan domain untuk paket Atelier. Untuk soal pajak (PPh final UMKM, kapan wajib PKP), konsultasikan dengan konsultan pajak sebelum mulai berjualan.

## 5. Fitur & ruang lingkup

MVP hanya berisi fitur yang dibutuhkan agar pasangan bisa membeli, membagikan, dan menerima RSVP. Semua fitur lain menunggu sampai ada 100 order berbayar.

### 5.1 Daftar fitur per fase

| Area | MVP (minggu 1–10) | v2 (bulan 4–6) | v3 (bulan 7–12) |
| --- | --- | --- | --- |
| Akun | Login Google + OTP WhatsApp | Co-editor keluarga | Dashboard reseller multi-klien |
| Editor | Wizard 5 langkah dengan live preview, reorder bagian | Kustom warna & font (Atelier), dua bahasa | Editor blok bebas (drag & drop) |
| Tema | 8 tema di 3 koleksi | 20 tema, tema acara non-pernikahan | Marketplace tema dari desainer luar (bagi hasil 50%) |
| Halaman undangan | Cover "buka undangan", mempelai, acara, peta, countdown, galeri, cerita, musik, amplop | Video, live streaming link, dress code | Halaman kenangan setelah acara dengan foto dari tamu |
| Tamu | Link personal `?to=Nama`, impor CSV, kirim lewat `wa.me` | Impor kontak HP, grup tamu, kuota orang per tamu | Penempatan meja |
| RSVP & ucapan | RSVP 3 status + jumlah orang, ucapan dengan moderasi | Export Excel, notifikasi RSVP real-time | Analitik siapa yang sudah membuka undangan |
| Pembayaran | iPaymu, 3 paket, kode promo | Add-on, upgrade, perpanjang | Kredit reseller, invoice B2B |
| Hari H | – | Buku tamu QR check-in | Layar ucapan live untuk proyektor venue |
| Admin | Panel order, user, moderasi, refund manual | Laporan omzet harian | Dashboard cohort & funnel |

### 5.2 User stories inti (MVP)

**US-01 — Membuat undangan dari tema.** Sebagai pasangan, saya ingin memilih tema dan langsung melihat nama kami di dalamnya.

- Klik "Pakai tema" meminta daftar atau masuk dulu, lalu draft dengan tema itu langsung dibuat dan editor terbuka. Tema yang diklik tidak hilang selama proses daftar.
- Setiap perubahan di form tampil di preview dalam waktu kurang dari 300 ms tanpa reload.
- Autosave setiap 2 detik setelah berhenti mengetik. Jika jaringan putus, data disimpan di local dan disinkronkan ulang.

**US-02 — Upload foto.** Sebagai pasangan, saya ingin mengunggah foto dari HP tanpa harus mengecilkannya dulu.

- Menerima JPG/PNG/HEIC sampai 20 MB, di-upload langsung dari browser ke Cloudinary dengan signed upload (signature dibuat oleh Go, API secret tidak pernah dikirim ke frontend).
- Varian dibuat lewat URL transformasi Cloudinary (`f_auto`, `q_auto`, lebar 480/960/1600 px). Crop memakai `g_auto`, dengan focal point manual sebagai pengganti.

**US-03 — Membagikan ke tamu.** Sebagai pasangan, saya ingin mengirim undangan dengan nama setiap tamu.

- Impor CSV dengan kolom nama dan nomor (opsional) menghasilkan link unik per tamu.
- Tombol "Kirim" membuka WhatsApp berisi template pesan yang bisa diedit, dengan nama tamu dan link sudah terisi.
- Preview link di WhatsApp menampilkan foto cover, judul "Undangan Pernikahan A & B", dan tanggal acara.

**US-04 — RSVP.** Sebagai tamu, saya ingin konfirmasi kehadiran dalam satu layar tanpa mendaftar.

- Form berisi hadir/tidak/ragu, jumlah orang (dibatasi kuota), dan ucapan opsional.
- Dilindungi rate limit per pengunjung per undangan dan Cloudflare Turnstile tanpa captcha yang mengganggu.
- Tamu dengan link personal bisa mengubah jawabannya. Pasangan melihat hasilnya langsung di dashboard.

**US-05 — Membayar.** Sebagai pasangan, saya ingin bayar dengan QRIS dan undangan langsung aktif.

- Undangan aktif kurang dari 10 detik setelah callback terverifikasi, dengan halaman sukses yang terbarui otomatis.
- Jika callback terlambat, sistem melakukan polling status ke gateway order (iPaymu atau Midtrans) setiap 30 detik hingga 30 menit.

## 6. Arah desain (anti AI-slop)

Desainnya harus terasa disusun oleh seorang art director, bukan dihasilkan dari template default. Caranya: satu keputusan tegas di setiap tema, tipografi yang menjadi pusat perhatian, dan aturan larangan yang tertulis. Token dan komponen ada di folder `design-system/`, contoh 3 tema ada di `mockup/tandang-3-tema.html`.

### 6.1 Prinsip

1. **Tipografi dulu, ornamen terakhir.** Nama mempelai adalah "gambar" utama. Ukuran display di cover minimal 15% tinggi layar.
2. **Satu ide per tema.** Setiap tema punya satu konsep kuat (misalnya "halaman koran 1998" atau "kartu pos dari Bandung") dan seluruh elemen tunduk pada konsep itu.
3. **Grid yang bernapas, tidak semuanya rata tengah.** Gunakan komposisi asimetris, margin lebar, dan nomor bagian ala editorial (01 — Mempelai).
4. **Lokal, bukan klise.** Motif batik, aksara Jawa/Bali, atau songket diterjemahkan secara geometris dan minimal, tidak ditempel sebagai PNG bunga emas.
5. **Foto pasangan adalah aset utama.** Layout menyesuaikan foto (focal point, duotone opsional), bukan sebaliknya.

### 6.2 Daftar larangan (wajib dicek saat review desain)

- Gradien ungu-biru, glassmorphism, glow neon, blob abstrak.
- Font default Inter/Poppins/Montserrat untuk judul, atau Great Vibes dan script "wedding" generik.
- Grid 3 kolom berisi ikon + judul + 2 baris teks di landing page.
- Emoji dan ikon sparkle sebagai dekorasi, juga copy seperti "Wujudkan momen tak terlupakan".
- Musik autoplay sebelum ada interaksi, animasi lebih dari 600 ms, parallax berat, atau partikel bunga jatuh.
- Bayangan tebal dan rounded-2xl di semua elemen. Pilih satu bahasa sudut per tema.

### 6.3 Koleksi tema MVP (8 tema, 3 koleksi)

| Koleksi | Konsep | Tipografi (gratis/Google Fonts) | Palet | Tema |
| --- | --- | --- | --- | --- |
| Kertas | Editorial dan majalah, banyak ruang putih | Instrument Serif (display) + Geist (teks) | Kertas #F4EFE6, tinta #1D1B18, satu aksen terakota | Majalah, Surat, Koran |
| Nusantara Kini | Motif lokal yang digeometrikan | Gloock + Literata, monogram aksara Jawa (Noto Sans Javanese) | Indigo tua, krem, emas pucat | Parang, Kawung, Tenun |
| Arsip | Swiss/modernis, grid tegas | Schibsted Grotesk + IBM Plex Mono | Hitam, putih, satu warna kartu pos | Tiket, Kartu Pos |

Setiap tema punya 3 varian palet yang sudah dikurasi. Pengguna tidak bisa memilih warna bebas kecuali paket Atelier, untuk menjaga kualitas tampilan.

### 6.4 Motion & interaksi

- Cover "Buka undangan" memakai satu transisi khas per tema (amplop terbuka, halaman dibalik, atau tirai bergeser) selama 500–600 ms. Musik mulai setelah tap ini.
- Reveal saat scroll cukup sekali per bagian: opacity + translate 12 px selama 300 ms dengan easing `cubic-bezier(.2,.7,.2,1)`.
- Mendukung `prefers-reduced-motion`. Semua animasi dinonaktifkan dan musik tidak diputar otomatis.
- Target: Lighthouse Performance minimal 90 di Moto G Power (profil Lighthouse), dan setiap halaman undangan kurang dari 250 KB JS (gzip).

### 6.5 Landing page & dashboard

- Hero berisi undangan asli yang bisa di-scroll di dalam bingkai HP, bukan ilustrasi 3D atau foto stok.
- Harga tampil di landing tanpa harus klik "Hubungi kami".
- Dashboard memakai design system netral (satu font sans, abu-abu hangat, satu aksen) agar tema undangan tetap menjadi bintangnya.

## 7. Arsitektur teknis & SEO

Keputusan kuncinya: React tidak dipakai sebagai satu SPA besar. Ada tiga frontend dengan cara render yang berbeda. Halaman yang perlu ranking di Google di-prerender menjadi HTML statis. Halaman undangan dilayani oleh Go dengan meta tag sudah terisi, dan secara default `noindex` demi privasi.

### 7.1 Stack

| Lapisan | Pilihan | Alasan |
| --- | --- | --- |
| API & server | Go 1.23+, router `chi`, `pgx` + `sqlc`, migrasi `goose` | Query bertipe tanpa ORM, satu binary, hemat RAM |
| Database | PostgreSQL 16 (konten tema di kolom JSONB) | Relasional untuk order/tamu, fleksibel untuk isi tema |
| Cache & antrian | Redis + `asynq` | Rate limit, sesi, pengecekan ulang status bayar, pengingat, email/WA, hapus aset kedaluwarsa |
| Gambar | Cloudinary: signed upload langsung dari browser, upload preset (batas tipe & ukuran), folder per undangan, transformasi `f_auto,q_auto,w_*`, `g_auto` untuk crop | Tidak perlu server pengolah gambar dan CDN gambar sudah termasuk. Kuota credit (storage + bandwidth + transformasi) harus dipantau |
| Web marketing | React Router v7 (framework mode) dengan `prerender` | Galeri tema, harga, blog, dan landing keyword menjadi HTML statis |
| Dashboard & editor | React + Vite SPA, TanStack Query, Zustand | Di belakang login, tidak perlu SEO |
| Runtime undangan | React + Vite, satu chunk per tema, di-hydrate dari JSON yang di-inline Go | JS kecil, preview WhatsApp tetap muncul |
| Styling | CSS variables sebagai token + Tailwind v4 untuk dashboard, CSS Modules untuk tema | Tema tidak tercemar utilitas dan tidak terlihat seragam |
| Pembayaran | Tripay (closed payment, bawaan), Midtrans Snap, atau iPaymu API v2 (Redirect Payment), dipilih lewat `PAYMENT_GATEWAY`: QRIS, VA, e-wallet, retail, kartu; kartu internasional untuk pembeli luar negeri lewat Midtrans | Metode lokal lengkap. Request ditandatangani HMAC-SHA256, callback ke `notifyUrl` |
| Infra | Docker, 1 VPS region Jakarta/Singapura, Cloudflare di depan, Cloudflare for SaaS untuk domain custom | Murah di awal, SSL domain pelanggan otomatis |
| Observability | OpenTelemetry, Sentry, uptime check | Tahu ada error sebelum pembeli komplain |

Struktur repo berupa monorepo (pnpm + Turborepo untuk frontend, `/server` untuk Go). Paket bersama berisi `themes`, `ui`, dan `schema`, dengan tipe TypeScript yang di-generate dari spesifikasi OpenAPI milik Go.

### 7.2 Strategi SEO

**Halaman yang dikejar untuk ranking** (semuanya di-prerender, diindeks, dan masuk sitemap):

- `/` dan landing per keyword utama: `/undangan-pernikahan-digital`, `/undangan-khitanan-online`, `/undangan-aqiqah-digital`, `/undangan-ulang-tahun-online`.
- `/tema` dan `/tema/{slug}`: setiap tema punya halaman sendiri berisi demo dengan pasangan fiktif, deskripsi unik, dan screenshot.
- `/harga`, `/blog/{slug}`, plus tool gratis sebagai link magnet: generator kata-kata undangan dan kalkulator budget nikah.
- Cluster konten blog: kata-kata undangan (formal, islami, Jawa, Sunda), adat pernikahan per daerah, checklist dan budget, etika amplop digital.

**Teknis:**

- HTML lengkap saat pertama dimuat (prerender), satu `<h1>` per halaman, `title` maksimal 60 karakter, meta description 150–160 karakter, dan `canonical` di setiap halaman.
- `sitemap.xml` dibuat oleh Go dari database (tema + blog) dan diperbarui otomatis saat publish. `robots.txt` memblokir `/app`, `/api`, dan parameter `?to=`.
- JSON-LD: `Organization`, `WebSite`, `Product` + `Offer` per paket, `BreadcrumbList`, `Article` untuk blog. `AggregateRating` hanya dipasang jika ulasannya asli.
- OG image per tema dan per artikel dibuat otomatis (template SVG yang dirender menjadi PNG oleh worker).
- Core Web Vitals: LCP di bawah 2,5 detik, INP di bawah 200 ms, CLS di bawah 0,1, dipantau dengan RUM (`web-vitals`) per halaman.
- Siap untuk jawaban AI search: halaman harga dan FAQ ditulis dalam kalimat faktual yang jelas, plus `llms.txt` berisi ringkasan produk.

**Halaman undangan (`/{slug}` atau domain custom):**

- Go merender shell HTML berisi `og:title`, `og:image` (cover), dan `og:description` agar preview WhatsApp, Instagram, dan Telegram tampil sempurna tanpa JavaScript.
- Default `X-Robots-Tag: noindex, nofollow`. Pasangan bisa mengaktifkan "tampilkan di Google" secara sukarela. Data tamu tidak pernah ada di HTML publik.
- Cover foto di-`preload` dengan `fetchpriority=high`. Data undangan di-inline sebagai JSON sehingga tidak ada round-trip API sebelum tampil.

### 7.3 Model data inti

| Tabel | Kolom penting |
| --- | --- |
| `users`, `auth_identities` | email, phone, provider (google/otp), role (user/reseller/admin) |
| `themes` | slug, collection, tier, version, schema_version, is_active |
| `invitations` | user_id, slug (unik), theme_id, palette, status (draft/pending_payment/active/expired/archived), package, content JSONB, settings JSONB, indexable, expires_at |
| `events` | invitation_id, nama sesi, start_at, timezone, venue, alamat, lat/lng, maps_url |
| `media` | invitation_id, cloudinary_public_id, width, height, focal_x/y, variants |
| `guests` | invitation_id, name, phone, group, pax_quota, token (unik), opened_at |
| `rsvps`, `wishes` | guest_id (nullable), status, pax, pesan, is_hidden, ip_hash |
| `gift_accounts` | invitation_id, bank/e-wallet, nomor, atas nama, qris_media_id |
| `orders`, `payment_events` | amount, discount, promo_id, status, gateway_ref, paid_at; payload callback + idempotency_key |
| `promo_codes`, `referrals`, `reseller_credits` | kuota, masa berlaku, komisi, saldo kredit |
| `audit_logs` | actor, action, target, diff |

### 7.4 API utama (REST, JSON, `/api/v1`)

- `POST /auth/google`, `POST /auth/otp/request`, `POST /auth/otp/verify`
- `POST /invitations` (dari tema), `GET/PATCH /invitations/{id}`, `POST /invitations/{id}/publish`
- `POST /media/sign`, `POST /webhooks/cloudinary`
- `GET/POST /invitations/{id}/guests`, `POST /invitations/{id}/guests/import`
- `POST /public/{slug}/rsvp`, `POST /public/{slug}/wishes` (rate limit + Turnstile)
- `POST /orders`, `POST /orders/{id}/upgrade`, `POST /webhooks/ipaymu`, `POST /webhooks/midtrans`, `POST /webhooks/tripay`
- `GET /orders` (riwayat pesanan pemilik), `POST /orders/{ref}/cancel` (batalkan tagihan pending), `GET /admin/refund-queue` (pembayaran masuk yang undangannya tidak bisa diaktifkan)
- `GET /admin/orders`, `POST /admin/orders/{id}/refund`

## 8. Kebutuhan non-fungsional

Titik paling rawan adalah lonjakan traffic: satu undangan bisa dibuka 500 tamu dalam 10 menit setelah dikirim. Halaman undangan harus disajikan dari cache CDN, bukan dari database.

| Area | Target / aturan |
| --- | --- |
| Performa undangan | TTFB di bawah 200 ms dari cache Cloudflare. JS per tema di bawah 250 KB gzip. Cover di bawah 120 KB (AVIF). Cache di-purge per slug saat konten diubah |
| Kapasitas | 1 VPS 4 vCPU / 8 GB menangani 300 RPS API. Lonjakan undangan ditanggung CDN. Postgres di-backup otomatis setiap hari dengan retensi 14 hari dan point-in-time recovery |
| Ketersediaan | 99,5% per bulan. Hari H acara adalah momen kritis, jadi status halaman undangan dipantau dengan uptime check setiap 1 menit |
| Keamanan | Sesi lewat cookie `HttpOnly` + `SameSite=Lax`, CSRF token, login email + kata sandi (bcrypt) dengan verifikasi kode email, kode email wajib untuk Super Admin, logout dan ganti kata sandi mematikan semua sesi. Callback pembayaran diverifikasi ulang dan idempoten. Upload dibatasi tipe dan ukuran lewat upload preset Cloudinary, metadata EXIF (lokasi GPS) dihapus saat delivery, dan aset Cloudinary ikut dihapus saat data undangan dihapus |
| Anti-spam | Rate limit per IP dan per undangan di Redis, Cloudflare Turnstile di RSVP/ucapan, filter kata kasar, moderasi oleh pemilik |
| Privasi (UU PDP No. 27/2022) | Kebijakan privasi dan persetujuan saat impor kontak. Nomor tamu dienkripsi at-rest. Data dihapus 90 hari setelah undangan kedaluwarsa. Tersedia tombol "hapus semua data saya" |
| Aksesibilitas | Kontras teks minimal 4.5:1 (cek per varian palet), semua kontrol bisa diakses keyboard, teks alternatif foto, tombol musik selalu terlihat |
| Kompatibilitas | Chrome Android 2 versi terakhir, Safari iOS 16+, in-app browser WhatsApp/Instagram (wajib diuji, sering bermasalah dengan audio dan `100vh`) |
| Lokalisasi | Default Bahasa Indonesia. Format tanggal "Sabtu, 13 Februari 2027" dan zona WIB/WITA/WIT tampil di setiap acara |

## 9. Metrik, roadmap & risiko

MVP bisa diluncurkan dalam sekitar 10 minggu oleh 1 developer fullstack dan 1 desainer paruh waktu. Ukuran keberhasilan pertama adalah konversi dari draft ke bayar, bukan jumlah pendaftar.

### 9.1 Metrik

| Metrik | Target bulan ke-3 | Target bulan ke-12 |
| --- | --- | --- |
| Konversi draft ke bayar | 12% | 20% |
| Rata-rata nilai order | Rp220.000 | Rp290.000 |
| Median waktu daftar sampai aktif | 20 menit | 12 menit |
| Share traffic organik | 15% | 40% |
| Order dari footer/referral | 10% | 30% |
| Tamu yang membuka per undangan (median) | 150 | 250 |
| Rasio refund | di bawah 3% | di bawah 2% |

### 9.2 Roadmap

1. **Minggu 1–2 — Fondasi:** design system (sudah ada draf), skema DB, auth, setup repo dan CI/CD.
2. **Minggu 3–6 — Inti:** editor wizard + preview, runtime undangan, upload foto, manajemen tamu, RSVP/ucapan, 8 tema.
3. **Minggu 7–8 — Uang:** checkout iPaymu, callback + cek ulang status, paket, kode promo, panel admin.
4. **Minggu 9–10 — Peluncuran:** landing dan halaman tema yang di-prerender, 10 artikel blog, beta tertutup untuk 20 pasangan (gratis paket Signature dengan imbalan testimoni asli dan izin portofolio), lalu rilis publik.
5. **Bulan 4–6 — v2:** add-on, buku tamu QR, co-editor, 20 tema, acara non-pernikahan.
6. **Bulan 7–12 — v3:** dashboard reseller, marketplace tema, editor blok, analitik.

### 9.3 Risiko

| Risiko | Dampak | Mitigasi |
| --- | --- | --- |
| Tema mudah ditiru kompetitor | Diferensiasi hilang | Rilis 2 tema baru setiap bulan, bangun brand lewat konten dan desainer sebagai kolaborator |
| Perang harga dengan seller Rp30 ribuan | Tekanan margin | Jangan ikut perang harga. Paket Esensial menjadi batas bawah, dan nilai jual ditekankan pada desain dan kecepatan |
| Lonjakan traffic di hari H membuat situs down | Reputasi rusak di depan ratusan tamu | Undangan disajikan dari CDN, ada fallback halaman statis di cache Cloudflare, uji beban 1.000 RPS sebelum launch |
| Penyalahgunaan (undangan palsu, phishing amplop digital) | Masalah hukum dan kepercayaan | Verifikasi nomor via OTP, nomor rekening disamarkan sebagian di dashboard, tombol lapor di setiap undangan |
| Pemblokiran WhatsApp saat blast | Fitur blast tidak berjalan | MVP memakai `wa.me` dari HP pengguna. Blast hanya lewat API resmi |
| Ketergantungan pada developer tunggal | Pengembangan berhenti | Dokumentasi, infrastruktur sebagai kode, dan stack yang umum (Go + React) agar mudah merekrut |

### 9.4 Pertanyaan terbuka

- Nama brand final dan ketersediaan domain `.com`/`.id`.
- Fee iPaymu per metode (QRIS, VA, e-wallet, retail) dan jadwal pencairan dana, untuk dimasukkan ke hitungan margin. Plan Cloudinary yang dibutuhkan: hitung credit untuk sekitar 1.500 undangan × 30 foto per tahun.
- Apakah perlu legalitas PT Perorangan sebelum launch untuk merchant account payment gateway.
