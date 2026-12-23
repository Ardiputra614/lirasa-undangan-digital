# Deploy ke VPS (Ubuntu/Debian, x86_64)

## Build di komputer sendiri
```
go run main.go -build-only
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o dist-vps/undangan-lirasa main.go
```
Matikan server lokal di port 8080 sebelum build: build website mengambil daftar tema dari server tersebut.
Setelah online, isi kontak di Admin > Pengaturan situs (dipakai halaman `/kontak`).

## Yang diunggah
Hanya isi folder `dist-vps/`: `undangan-lirasa`, `env.contoh`, `lirasa.service`, `nginx-lirasa.conf`.
Kode sumber, `node_modules`, Go, dan Node tidak perlu ada di server.

## Pasang pertama kali
Arahkan DNS A `lirasa.arvepos.com` ke IP VPS, lalu:
```
# di komputer sendiri
scp dist-vps/* user@IP_VPS:/tmp/

# di VPS
sudo apt update && sudo apt install -y nginx certbot python3-certbot-nginx
sudo useradd --system --no-create-home lirasa
sudo mkdir -p /opt/lirasa
sudo mv /tmp/undangan-lirasa /opt/lirasa/
sudo mv /tmp/env.contoh /opt/lirasa/.env
sudo chmod 755 /opt/lirasa/undangan-lirasa
sudo nano /opt/lirasa/.env
sudo chown lirasa:lirasa /opt/lirasa/.env && sudo chmod 600 /opt/lirasa/.env
sudo mv /tmp/lirasa.service /etc/systemd/system/
sudo systemctl daemon-reload && sudo systemctl enable --now lirasa
sudo mv /tmp/nginx-lirasa.conf /etc/nginx/sites-available/lirasa
sudo ln -s /etc/nginx/sites-available/lirasa /etc/nginx/sites-enabled/
sudo nginx -t && sudo systemctl reload nginx
sudo certbot --nginx -d lirasa.arvepos.com
sudo ufw allow OpenSSH && sudo ufw allow 'Nginx Full' && sudo ufw enable
```

## Cek
```
curl -s https://lirasa.arvepos.com/healthz
sudo journalctl -u lirasa -n 50
```

## Update
```
scp dist-vps/undangan-lirasa user@IP_VPS:/tmp/
# di VPS
sudo cp /opt/lirasa/undangan-lirasa /opt/lirasa/undangan-lirasa.lama
sudo install -m 755 /tmp/undangan-lirasa /opt/lirasa/undangan-lirasa
sudo systemctl restart lirasa
```

# Deploy lewat ARVEDEPLOY (otomatis setiap push ke main)
Di panel ARVEDEPLOY, buat project dari repo ini:
- Jenis: **Go**, Package Go: `.`
- Output frontend: `apps/web/dist` (ARVEDEPLOY menjalankan `npm run build` di `apps/web`, yang membangun seluruh React lalu `go build` menanamnya ke binary)
- Health check: `/healthz`
- Database project: **jangan** pilih; Lirasa memakai Neon lewat `DATABASE_URL`.
- Environment: salin isi `.env` produksi (`APP_ENV=production`, `PUBLIC_URL=https://lirasa.arvepos.com`, `DATABASE_URL`, `DATABASE_URL_DIRECT`, rahasia, SMTP, kunci Tripay, Midtrans dan/atau iPaymu, Cloudinary; `PAYMENT_GATEWAY` boleh kosong: Tripay dipakai begitu kuncinya terisi, sebelum itu gateway yang kuncinya ada). `ADDR` tidak perlu diisi: server otomatis listen di `127.0.0.1:$PORT` dari ARVEDEPLOY.
- Domain: `lirasa.arvepos.com`, lalu Buat HTTPS.

Bila sebelumnya dipasang manual (systemd + nginx di atas), matikan dulu situs nginx manual untuk domain yang sama supaya tidak bentrok.

# IP pengunjung (wajib untuk rate limit)
Batas RSVP, login, dan lainnya dihitung per alamat IP pengunjung. Lirasa membacanya dari header `X-Real-IP`, dan hanya percaya bila koneksi datang dari server yang sama (`127.0.0.1`).
- **ARVEDEPLOY**: nginx sudah mengirim header ini, tidak perlu diatur.
- **nginx manual**: di blok `location /` harus ada `proxy_set_header X-Real-IP $remote_addr;`.
- **Memakai Cloudflare di depan**: tambahkan `set_real_ip_from` untuk semua rentang IP Cloudflare dan `real_ip_header CF-Connecting-IP;` di nginx, supaya `$remote_addr` berisi IP pengunjung, bukan IP Cloudflare. Variabel `TRUST_CLOUDFLARE` sudah dihapus karena tidak pernah dipakai.

# Migrasi 00015
Kolom `users.session_version` ditambahkan otomatis saat start (`AUTO_MIGRATE=true`). Bila `AUTO_MIGRATE=false`, jalankan `make migrate` **sebelum** deploy, karena versi baru membaca kolom ini di setiap login.
