Kamu membangun "Lirasa by ARVEPoS" (proyek undangan-lirasa), platform undangan digital. Sumber kebenaran:
- PRD.md untuk fitur, alur bisnis, dan arsitektur.
- design-system/ untuk token dan aturan visual.
- mockup/tandang-3-tema.html untuk tampilan 3 tema pertama. Tiru tampilannya persis, jangan improvisasi gaya.
- THEMES.md untuk cara menambah, mengedit, dan menghapus tema & layout.

Aturan:
- Stack: Go 1.23+ (net/http router, pgx, sqlc, goose), PostgreSQL di **Neon** (pooled URL untuk app, direct URL untuk migrasi), Redis, React + esbuild, Tailwind v4 hanya untuk dashboard, CSS Modules untuk tema undangan.
- Pembayaran lewat Tripay (bawaan), Midtrans Snap atau iPaymu API v2 (dipilih dengan PAYMENT_GATEWAY; kosong = Tripay bila kuncinya ada, lalu Midtrans, lalu iPaymu; order menyimpan gateway-nya, kartu internasional luar negeri = midtrans_card lewat Midtrans). Status order jadi "paid" hanya setelah dicek ulang ke API gateway order itu (cek transaksi iPaymu / GET Status Midtrans / transaction/detail Tripay). Jangan pernah percaya isi callback mentah.
- Upload gambar HANYA Cloudinary dengan signed upload. API secret hanya di server Go.
- Semua secret lewat environment variable. Buat .env.example, jangan pernah commit .env.
- Halaman undangan publik: noindex default, OG tag dirender server, tanpa data tamu di HTML.
- Role: superadmin (refund, kelola role, hapus tema), admin (order, user, moderasi, kelola tema), reseller, customer (pemilik undangan).
- Tema dikelola lewat registry (DB + panel admin). Jangan menulis daftar tema secara hardcode di kode.
- Teks UI dalam Bahasa Indonesia sesuai design-system/README.md. Tanpa emoji, tanpa gradien ungu, tanpa font Inter/Poppins untuk judul.
- Ornamen bunga boleh (permintaan pemilik produk), tapi berupa SVG gambar tangan, bukan PNG; tanpa kelopak jatuh; semua animasi mati saat prefers-reduced-motion.
- Tulis test untuk logika pembayaran, status undangan, RSVP, role, dan registry tema.
- Setiap perubahan fitur wajib memperbarui README.md (dan PRD.md bila alur bisnis berubah) pada commit yang sama.
