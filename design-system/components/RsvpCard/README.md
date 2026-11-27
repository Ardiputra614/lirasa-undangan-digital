# Kartu RSVP

Form konfirmasi kehadiran dalam satu layar, tanpa perlu mendaftar. Isinya tiga pilihan (Hadir, Tidak hadir, Masih ragu), jumlah orang yang dibatasi kuota per tamu, dan ucapan opsional.

- Pilihan terpilih ditandai garis `sage` (Hadir) dan teks tebal, bukan isian warna penuh.
- Input 16px agar iOS tidak melakukan zoom otomatis.
- Satu tombol primary: "Kirim konfirmasi".
- Badge status di dashboard memakai `tg-badge-hadir`, `tg-badge-tidak`, dan `tg-badge-ragu`. Selalu ada teks, jangan hanya mengandalkan warna.
