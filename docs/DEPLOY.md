# Deploy ke VPS (Ubuntu/Debian, x86_64)

## Build di komputer sendiri
```
go run main.go -build-only
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o dist-vps/undangan-niskala main.go
```
Matikan server lokal di port 8080 sebelum build: build website mengambil daftar tema dari server tersebut.
Isi `CONTACT` di `apps/web/src/prerender.tsx` sebelum build.

## Yang diunggah
Hanya isi folder `dist-vps/`: `undangan-niskala`, `env.contoh`, `niskala.service`, `nginx-niskala.conf`.
Kode sumber, `node_modules`, Go, dan Node tidak perlu ada di server.

## Pasang pertama kali
Arahkan DNS A `niskala.arvepos.com` ke IP VPS, lalu:
```
# di komputer sendiri
scp dist-vps/* user@IP_VPS:/tmp/

# di VPS
sudo apt update && sudo apt install -y nginx certbot python3-certbot-nginx
sudo useradd --system --no-create-home niskala
sudo mkdir -p /opt/niskala
sudo mv /tmp/undangan-niskala /opt/niskala/
sudo mv /tmp/env.contoh /opt/niskala/.env
sudo chmod 755 /opt/niskala/undangan-niskala
sudo nano /opt/niskala/.env
sudo chown niskala:niskala /opt/niskala/.env && sudo chmod 600 /opt/niskala/.env
sudo mv /tmp/niskala.service /etc/systemd/system/
sudo systemctl daemon-reload && sudo systemctl enable --now niskala
sudo mv /tmp/nginx-niskala.conf /etc/nginx/sites-available/niskala
sudo ln -s /etc/nginx/sites-available/niskala /etc/nginx/sites-enabled/
sudo nginx -t && sudo systemctl reload nginx
sudo certbot --nginx -d niskala.arvepos.com
sudo ufw allow OpenSSH && sudo ufw allow 'Nginx Full' && sudo ufw enable
```

## Cek
```
curl -s https://niskala.arvepos.com/healthz
sudo journalctl -u niskala -n 50
```

## Update
```
scp dist-vps/undangan-niskala user@IP_VPS:/tmp/
# di VPS
sudo cp /opt/niskala/undangan-niskala /opt/niskala/undangan-niskala.lama
sudo install -m 755 /tmp/undangan-niskala /opt/niskala/undangan-niskala
sudo systemctl restart niskala
```
