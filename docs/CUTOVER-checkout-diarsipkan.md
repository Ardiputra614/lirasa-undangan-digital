# Cutover: perbaikan checkout undangan diarsipkan

Dokumen ini untuk agen atau operator yang menjalankan rilis ini. Ikuti urutannya. Setiap langkah punya pemeriksaan "lanjut jika".

## 1. Apa yang berubah

| Berkas | Perubahan |
|---|---|
| `server/internal/payment/service.go` | `ErrArchived`: checkout untuk undangan `archived` ditolak sebelum logika lain. `ErrPaidButClosed`: callback lunas untuk undangan yang tidak bisa lagi diaktifkan tidak lagi menghilangkan jejak. Order tetap `paid`, undangan tidak berubah, dicatat di `audit_logs` dengan action `order.paid_invitation_closed`, dan log error `perlu refund`. |
| `server/internal/httpapi/routes.go` | Hapus undangan: tagihan `pending` dibatalkan. Undangan yang belum pernah dibayar kembali ke `draft` (bisa diaktifkan lagi lewat checkout). Yang pernah dibayar tetap diarsipkan dan slug dibebaskan. |
| `server/internal/httpapi/app.go` | Dua error baru dipetakan ke HTTP 422 dengan pesan Bahasa Indonesia. |
| `apps/app/src/pages/Checkout.tsx` | Untuk undangan diarsipkan, tombol "Bayar sekarang" diganti pesan bahwa undangan tidak bisa dibayar. |
| `server/internal/payment/service_test.go` | Tes baru: `TestArchivedInvitationCannotCheckout`, `TestPaidOrderForClosedInvitationIsRecordedNotActivated`. |
| `server/internal/httpapi/httpapi_test.go` | Tes hapus undangan (`TestDeleteNeverPaidInvitationReturnsToDraft`, `TestDeletePaidInvitationIsArchived`). `TestWebhookEndToEnd` sekarang mengirim header `X-Signature` yang valid. Tes ini sebelumnya gagal di `main` karena tidak mengirim tanda tangan, sementara handler (benar) menolak callback tanpa tanda tangan dengan 401. |

Fitur tambahan di rilis yang sama:

| Berkas | Perubahan |
|---|---|
| `server/internal/payment/service.go` | Checkout memakai ulang tagihan pending yang masih berlaku; `CancelOrder`. |
| `server/internal/httpapi/routes.go` | `GET /api/v1/orders`, `POST /api/v1/orders/{ref}/cancel`, `GET /api/v1/admin/refund-queue`. |
| `server/internal/store/*` | `ListOrdersByInvitation`, `ListOrdersByUser` (memori dan Postgres). |
| `apps/app/src/pages/Orders.tsx`, `main.tsx`, `ui.tsx`, `Checkout.tsx`, `Home.tsx` | Halaman "Pesanan", tautan navigasi, catatan tagihan belum dibayar di checkout, peringatan hapus undangan. |

Batasan: pembatalan tagihan hanya di database, belum memanggil iPaymu. Pembayaran yang tetap masuk ke tagihan yang dibatalkan masuk antrean refund. Pengingat tagihan belum dibuat.

Verifikasi tambahan: buka `/app/pesanan`; buat tagihan lalu klik "Bayar sekarang" dua kali, harus tetap satu tagihan; batalkan tagihan, undangan kembali draft; `GET /api/v1/admin/refund-queue` sebagai admin harus 200.

Tidak ada migrasi database. Tidak ada perubahan konfigurasi atau env.

## 2. Pemeriksaan sebelum rilis

Jalankan di mesin yang bisa mengunduh modul Go dan npm:

```bash
go vet ./server/...
go test -count=1 ./server/...
```

Harus lolos semua. Dua tes baru harus `PASS`. Di sandbox pengembangan, modul Go tidak bisa diunduh, jadi hasil yang sudah diverifikasi dijalankan pada salinan dengan `replace` ke mirror GitHub. Pemeriksaan ulang di mesin Anda tetap wajib.

Frontend belum diperiksa tipenya. Jalankan:

```bash
pnpm install
pnpm -r exec tsc --noEmit   # atau perintah typecheck yang dipakai proyek
go run main.go -build-only
```

Lanjut jika build dan typecheck lolos. Jika gagal, berhenti dan laporkan.

Opsional, jika ada database uji: `TANDANG_TEST_PG=postgres://... go test ./server/internal/store/...`

## 3. Rilis

Ikuti bagian "Update" di `docs/DEPLOY.md`:

```bash
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o dist-vps/undangan-lirasa main.go
scp dist-vps/undangan-lirasa user@IP_VPS:/tmp/
# di VPS
sudo cp /opt/lirasa/undangan-lirasa /opt/lirasa/undangan-lirasa.lama
sudo install -m 755 /tmp/undangan-lirasa /opt/lirasa/undangan-lirasa
sudo systemctl restart lirasa
```

Sebelum build, matikan server lokal di port 8080. Kontak diisi setelah online di Admin > Pengaturan situs (lihat `docs/DEPLOY.md`).

## 4. Verifikasi setelah rilis

1. `curl -s https://lirasa.arvepos.com/healthz` harus sukses.
2. `sudo journalctl -u lirasa -n 50` tidak boleh berisi panic atau error baru.
3. Masuk sebagai pelanggan dengan undangan diarsipkan, buka `/paket/<id>`. Tombol bayar harus diganti pesan "tidak bisa dibayar". Kalau tombol masih muncul, build lama masih berjalan. Cek ulang langkah 3.
4. Di API, `POST /api/v1/orders` untuk undangan diarsipkan harus mengembalikan HTTP 422 dengan pesan "undangan sudah diarsipkan dan tidak bisa dibayar; buat undangan baru". Pesan lama "transisi status tidak diizinkan" tidak boleh muncul lagi untuk kasus ini.
5. Hapus undangan yang belum pernah dibayar: statusnya harus `draft`, bukan `archived`. Hapus undangan yang pernah dibayar: statusnya tetap `archived`.
6. Pembayaran normal (undangan draft atau kedaluwarsa, lalu bayar) harus tetap aktif seperti sebelumnya. Coba di mode `IPAYMU_MODE=fake` atau dengan transaksi uji.

## 5. Jika rilis bermasalah: rollback

```bash
sudo install -m 755 /opt/lirasa/undangan-lirasa.lama /opt/lirasa/undangan-lirasa
sudo systemctl restart lirasa
curl -s https://lirasa.arvepos.com/healthz
```

Rollback aman karena tidak ada migrasi database. Order yang sudah tercatat dengan `order.paid_invitation_closed` tetap ada dan harus ditangani manual.

## 6. Setelah rilis: tindak lanjut pembayaran yang tidak bisa diaktifkan

Kasus ini terjadi kalau tagihan dibayar setelah undangan diarsipkan. Pelanggan sudah membayar tetapi undangan tidak aktif. Tim harus memproses refund.

Cari kasusnya di tabel `audit_logs`:

```sql
SELECT created_at, target AS reference_id, diff
FROM audit_logs
WHERE action = 'order.paid_invitation_closed'
ORDER BY created_at DESC;
```

Cocokkan `target` (reference_id) dengan tabel `orders`, lalu proses refund sesuai kebijakan: refund penuh dalam 7 hari bila undangan belum dibuka lebih dari 20 tamu (lihat `apps/app/src/pages/Checkout.tsx`). Refund dilakukan oleh superadmin sesuai aturan role di `CLAUDE.md`. Setelah refund, catat keputusannya di tiket operasional.

Log aplikasi juga mencatat kasus ini dengan pesan "pembayaran diterima tetapi undangan tidak bisa diaktifkan, perlu refund". Cari di `journalctl -u lirasa`.

## 7. Yang belum diputuskan

- Apakah undangan diarsipkan boleh diaktifkan kembali lewat pembayaran? PRD menyatakan arsip adalah status akhir, jadi dokumen ini tidak mengubah aturan itu.
- Apakah kasus `order.paid_invitation_closed` perlu refund otomatis? Saat ini tidak. Refund dilakukan manual.
