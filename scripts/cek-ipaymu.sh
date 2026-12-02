#!/usr/bin/env bash
# Cek kredensial iPaymu secara terpisah dari aplikasi.
# Pakai: scripts/cek-ipaymu.sh /path/ke/.env [production|sandbox] [payment]
# Mengirim permintaan cek saldo bertanda tangan (tidak membuat tagihan). API key tidak dicetak.
set -euo pipefail
ENV_FILE="${1:-.env}"; MODE="${2:-production}"
val() { grep -E "^$1=" "$ENV_FILE" | head -1 | cut -d= -f2- | sed -e 's/[[:space:]]#.*$//' -e 's/^["'\'']//' -e 's/["'\'']$//' | tr -d '\r' | sed -e 's/^[[:space:]]*//' -e 's/[[:space:]]*$//'; }
VA="$(val IPAYMU_VA)"; KEY="$(val IPAYMU_API_KEY)"
[ -n "$VA" ] && [ -n "$KEY" ] || { echo "IPAYMU_VA atau IPAYMU_API_KEY kosong di $ENV_FILE"; exit 1; }
BASE="https://my.ipaymu.com"; [ "$MODE" = "sandbox" ] && BASE="https://sandbox.ipaymu.com"
echo "VA: ${VA:0:4}...${VA: -4} (panjang ${#VA}), API key panjang ${#KEY}, mode $MODE"
BODY="{\"account\":\"$VA\"}"
HASH="$(printf '%s' "$BODY" | openssl dgst -sha256 -hex | awk '{print $NF}')"
SIG="$(printf 'POST:%s:%s:%s' "$VA" "$HASH" "$KEY" | openssl dgst -sha256 -hmac "$KEY" -hex | awk '{print $NF}')"
TS="$(date +%Y%m%d%H%M%S)"
curl -sS -o /tmp/ipaymu-cek.json -w "HTTP %{http_code}\n" -X POST "$BASE/api/v2/balance" \
  -H "Content-Type: application/json" -H "va: $VA" -H "signature: $SIG" -H "timestamp: $TS" -d "$BODY"
cat /tmp/ipaymu-cek.json; echo
if [ "${3:-}" = "payment" ]; then
  # Mengirim permintaan pembayaran dengan bentuk body yang sama persis seperti aplikasi. Membuat satu tagihan uji
  # yang tidak perlu dibayar dan kedaluwarsa sendiri dalam 1 jam.
  APP="$(val PUBLIC_URL)"; APP="${APP%/}"; [ -n "$APP" ] || APP="https://example.com"
  REF="CEK-$(date +%s)"
  PBODY="{\"product\":[\"Tes Lirasa\"],\"qty\":[1],\"price\":[10000],\"returnUrl\":\"$APP/app/\",\"cancelUrl\":\"$APP/app/\",\"notifyUrl\":\"$APP/api/v1/webhooks/ipaymu\",\"referenceId\":\"$REF\",\"buyerName\":\"Tes & Uji\",\"buyerEmail\":\"tes@example.com\",\"expired\":1,\"expiredType\":\"hours\"}"
  PHASH="$(printf '%s' "$PBODY" | openssl dgst -sha256 -hex | awk '{print $NF}')"
  PSIG="$(printf 'POST:%s:%s:%s' "$VA" "$PHASH" "$KEY" | openssl dgst -sha256 -hmac "$KEY" -hex | awk '{print $NF}')"
  PTS="$(TZ=Asia/Jakarta date +%Y%m%d%H%M%S)"
  echo "--- permintaan pembayaran (timestamp WIB $PTS) ---"
  curl -sS -o /tmp/ipaymu-cek-bayar.json -w "HTTP %{http_code}\n" -X POST "$BASE/api/v2/payment" \
    -H "Content-Type: application/json" -H "Accept: application/json" -H "va: $VA" -H "signature: $PSIG" -H "timestamp: $PTS" -d "$PBODY"
  cat /tmp/ipaymu-cek-bayar.json; echo
fi
