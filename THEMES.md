# Mengelola tema Tandang

Tema terdiri dari dua lapis:

| Lapis | Apa | Diubah di mana | Perlu deploy? |
| --- | --- | --- | --- |
| **Layout** | Komponen React yang menentukan struktur & ornamen (Botanikal, Mewah, Pawiwahan) | `packages/themes/src/layouts/` | Ya |
| **Tema** | Entri registry: nama, koleksi, tier, layout, palet warna, deskripsi, aktif/nonaktif, urutan | Panel admin → tab **Tema** (`/app/#/admin?tab=Tema`) | Tidak |

Satu layout bisa dipakai banyak tema. Contoh: tema *Majalah*, *Surat*, dan *Koran* sama-sama memakai layout `majalah` dengan palet berbeda.

## Menambah tema (tanpa kode)
1. Masuk sebagai admin atau superadmin, buka **Admin → Tema → Tambah tema**.
2. Isi slug (permanen), nama, koleksi, pilih layout.
3. Susun 1 sampai 8 palet. Setiap palet berisi variabel CSS milik layout, misalnya `--accent`, `--paper`, `--rose`. Kosongkan variabel untuk memakai warna bawaan layout.
4. Simpan. Tema langsung muncul di galeri dashboard dan bisa dipakai pelanggan.
5. Halaman SEO `/tema/{slug}` ikut dibuat saat web marketing di-build ulang (`make web`). Build mengambil daftar tema dari `GET /api/v1/themes`. Di produksi, pasang deploy hook setelah menyimpan tema. Sitemap sudah dinamis dari database.

## Mengedit tema
- Semua kolom kecuali slug bisa diubah. Undangan yang memakai tema itu langsung ikut berubah, dan cache Cloudflare di-purge otomatis per undangan.
- Server memvalidasi palet: hanya variabel CSS (`--nama`) dengan nilai warna hex/rgb yang diterima, untuk mencegah injeksi CSS.

## Menonaktifkan & menghapus tema
- **Nonaktifkan** (admin): tema hilang dari katalog dan tidak bisa dipilih untuk undangan baru. Undangan lama tetap tampil normal.
- **Hapus permanen** (khusus superadmin): hanya bisa bila tidak ada undangan yang memakainya. Bila masih dipakai, API menjawab `409` dan tema cukup dinonaktifkan.
- Semua perubahan tercatat di **Admin → Audit**.

## Menambah layout baru (perlu kode)
1. Buat `packages/themes/src/layouts/NamaLayout.tsx` (default export komponen `ThemeProps`) dan `NamaLayout.module.css`. Contoh ada di `Botanikal.tsx`.
2. Pakai hook bersama di `shared.tsx` (`useOpen`, `useRSVP`, `useCountdown`, `useReveal`, `useMusic`, `Photo`) agar RSVP, hitung mundur, musik, dan `prefers-reduced-motion` langsung jalan.
3. Ornamen SVG siap pakai ada di `Ornaments.tsx`: `Melati`, `Kenanga`, `Rose`, `Peony`, `SprigMelati`, `RoseArch`, `Garland`, `Corner`, `Stamp`, `Postmark`, `Padi`, `Seal`, `WaxSeal`.
4. Terapkan palet dengan `style={data.vars}` di elemen root, dan definisikan warna bawaan di `.root` CSS module.
5. Jalankan `make invite`. Build menemukan layout baru secara otomatis (`layouts.gen.ts` + `manifest.json`) dan melaporkan ukuran JS gzip (batas 250 KB).
6. (Opsional) Tambahkan font Google untuk layout di `themeFonts` (`server/internal/httpapi/public.go`) dan daftar variabelnya di `LAYOUT_VARS` (`apps/app/src/pages/ThemesAdmin.tsx`).
7. Deploy. Layout langsung bisa dipilih di Admin → Tema.

Menghapus layout: pastikan dulu tidak ada tema yang memakainya (ubah tema itu ke layout lain di admin), lalu hapus file layout dan build ulang. Undangan dengan layout yang tidak lagi ada akan jatuh ke layout `botanikal`, sehingga tidak pernah tampil kosong.

## Ornamen foto 3D
Setiap tema punya 4 slot ornamen foto (bunga asli berlatar transparan). Lihat **ORNAMEN.md** untuk sumber, lisensi CC0, cara edit di Cloudinary, dan cara menambah bunga baru.

## API
| Method | Endpoint | Role |
| --- | --- | --- |
| GET | `/api/v1/themes` | publik (hanya tema aktif) |
| GET | `/api/v1/admin/themes` | admin, superadmin |
| POST | `/api/v1/admin/themes` | admin, superadmin |
| PUT | `/api/v1/admin/themes/{slug}` | admin, superadmin |
| DELETE | `/api/v1/admin/themes/{slug}` | superadmin |

## Koleksi Klasik (Botanikal · Mewah · Kawung Emas)

Tiga layout yang mengikuti paket template referensi (`klasik-botanikal`, `modern-mewah`, `navy-emas-kawung`).

| Tema (slug) | Layout | Ciri |
|---|---|---|
| `botanikal` | `botanikal` | Krem & sage, bunga cat air di 4 sudut, kelopak berjatuhan, kartu mempelai berbentuk lengkung |
| `mewah` | `mewah` | Tirai marmer terbelah, bingkai emas ganda, Bodoni, tanggal raksasa, blok acara hitam-emas, kisah bernomor |
| `kawung-emas` | `pawiwahan` | Navy & emas, pola kawung, gunungan membuka panggung, sudut ukir emas, bingkai nama di penutup |

- Isi & logika semua bagian ada di `packages/themes/src/klasik.tsx` (`KlasikBody`); tiap layout hanya memberi sampul, CSS module, dan dekorasi (`Deco`). Menambah varian Klasik baru = 1 file `.tsx` + 1 `.module.css`.
- Ornamen di Cloudinary (`tandang/klasik/*`, file asli di `assets/ornamen-klasik/`), dikirim dengan `f_auto,q_auto` (AVIF/WebP otomatis). Base URL bisa diganti lewat `ORNAMENT_BASE`.
- Urutan: sampul → salam & ayat → mempelai → kisah (bila `story` diisi) → acara + hitung mundur + .ics → galeri → info tamu (dress code) → RSVP + ucapan → tanda kasih → penutup.
- Migrasi: `00005_theme_klasik.sql` (dibuat dengan `go run ./cmd/themesql -add botanikal,mewah,kawung-emas`).
