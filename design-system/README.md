# Tandang — Design System

Tandang adalah platform undangan digital yang terasa disusun oleh art director, bukan dirakit dari template. Sistem ini memuat fondasi koleksi tema **Kertas** (editorial, banyak ruang putih) dan UI dashboard. Koleksi Nusantara Kini dan Arsip nanti dibangun di atas token yang sama, dengan palet dan tipografinya sendiri.

## Prinsip

1. **Tipografi dulu, ornamen terakhir.** Nama mempelai adalah gambar utama: `name-hero` (Instrument Serif 72px, leading 0.95) di cover, minimal 15% tinggi layar.
2. **Satu aksen.** `terracotta` dipakai untuk satu hal per layar: tombol utama, nomor bagian, atau tautan. Ornamen memakai `brass`. Tidak ada warna ketiga.
3. **Garis, bukan bayangan.** Pemisah dan kartu memakai hairline 1px warna `line`. Tidak ada drop shadow dan tidak ada gradien.
4. **Ruang kosong adalah desain.** Antar bagian undangan berjarak `space-16`. Margin sisi `space-6` di mobile.
5. **Sudut tegas.** Undangan memakai `radius-none` dan `radius-sm`. `radius-md` hanya untuk dashboard. `radius-pill` hanya untuk tombol musik.

## Suara & penulisan

- Bahasa Indonesia yang hangat dan rapi, kalimat pendek. Contoh: "Kami mengundang Anda untuk hadir." Bukan "Wujudkan momen tak terlupakan bersama kami!"
- Tanpa emoji, tanpa tanda seru beruntun, tanpa kata superlatif.
- Tanggal ditulis lengkap: "Sabtu, 14 Februari 2026 · 10.00 WIB".
- Tombol diawali kata kerja: "Konfirmasi kehadiran", "Salin nomor rekening", "Buka undangan".

## Fondasi visual

- **Warna:** latar `paper` (warna kertas, bukan putih murni), teks `ink` dan `ink-muted`, aksen `terracotta`, ornamen `brass`, status `sage` (hadir) dan `danger` (error). Tema Malam membalik terang-gelap dengan aturan pemakaian yang sama.
- **Tipe:** display Instrument Serif hanya untuk nama, judul bagian, dan kutipan. Teks Geist. Nomor bagian dan jam memakai Geist Mono (`section-number`) dengan format "01 — Mempelai".
- **Grid:** satu kolom di mobile. Di desktop konten maksimal 560px dengan komposisi asimetris: nomor bagian di kiri, isi bergeser ke kanan.
- **Foto:** diletakkan tanpa bingkai dan tanpa sudut membulat. Crop mengikuti focal point. Pada palet monokrom, duotone `ink` ke `paper` boleh dipakai.
- **Motion:** satu transisi khas di cover (halaman dibalik) selama 500–600 ms. Reveal per bagian 300 ms, translate 12px, hanya sekali. Patuhi `prefers-reduced-motion`.

## Yang dilarang

Gradien ungu-biru, glassmorphism, emoji sebagai dekorasi, kartu dengan border kiri berwarna, grid 3 ikon fitur, font script "wedding" generik, bunga jatuh, musik autoplay sebelum ada tap.

## Ikon & logo

Belum ada logo. Untuk sementara pakai wordmark teks "Tandang" dalam Instrument Serif. Ikon: set garis 1.5px dengan ujung membulat (misalnya Lucide) di ukuran 20px, warna `currentColor`. Jangan pakai ikon terisi penuh.

## Menggunakan sistem ini

Token dipakai sebagai CSS variables (`--paper`, `--terracotta`, `--space-6`, `--font-display`). Font dimuat dari Google Fonts: Instrument Serif, Geist, Geist Mono. Komponen di sini berupa contoh HTML/CSS (`components/bundle.css`, prefix `tg-`), bukan library React. Di kode produksi, port ke komponen React dengan nama kelas dan token yang sama.
