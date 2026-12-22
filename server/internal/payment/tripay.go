package payment

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// GatewayTripay: Tripay closed payment (pembeli diarahkan ke checkout_url Tripay untuk satu metode, TRIPAY_METHOD).
const GatewayTripay = "tripay"

// Tripay adalah kontrak ke Tripay. Diimplementasikan oleh TripayClient dan FakeTripay (dev/test).
type Tripay interface {
	// Create membuat transaksi closed payment. Hasil: SessionID = reference Tripay, URL = checkout_url.
	Create(ctx context.Context, req RedirectRequest) (*RedirectResult, error)
	// Detail menanyakan transaksi berdasarkan reference Tripay (GET transaction/detail).
	Detail(ctx context.Context, reference string) (*TripayTransaction, error)
	// ValidCallback memeriksa X-Callback-Signature: hex(HMAC-SHA256(body mentah, private key)).
	ValidCallback(raw []byte, signature string) bool
	// ExpiryFor: batas bayar untuk metode klien ini, want dipotong ke rentang yang diizinkan Tripay.
	ExpiryFor(want time.Duration) time.Duration
}

// tripayExpiryLimits: batas bayar minimum dan maksimum (menit) per channel, dari tabel
// "Daftar Channel & Biaya" (kolom Min Expired dan Max Expired) di https://tripay.co.id/developer.
// Mis. QRIS hanya boleh 10 sampai 60 menit, sehingga batas 24 jam membuat tagihan ditolak.
var tripayExpiryLimits = map[string][2]int{
	"QRIS": {10, 60}, "QRISC": {10, 1440}, "QRIS2": {10, 1440}, "QRIS_SHOPEEPAY": {10, 60},
	"PERMATAVA": {60, 4320}, "MANDIRIVA": {60, 4320},
	"BNIVA": {15, 1440}, "OTHERBANKVA": {15, 1440},
	"BCAVA": {15, 4320}, "CIMBVA": {15, 4320}, "OCBCVA": {15, 4320}, "DANAMONVA": {15, 4320}, "BCASVA": {15, 4320}, "JATIMVA": {15, 4320},
	"MUAMALATVA": {60, 180}, "BSIVA": {60, 180},
	"ALFAMART": {60, 1440}, "ALFAMIDI": {60, 1440}, "INDOMARET": {15, 4320},
	"OVO": {15, 4320}, "DANA": {15, 60}, "SHOPEEPAY": {15, 60},
}

// TripayExpiry memotong batas bayar yang diinginkan ke rentang channel. Channel yang tidak ada di tabel
// memakai want, paling lama 24 jam (batas bawaan Tripay bila expired_time tidak diisi).
func TripayExpiry(method string, want time.Duration) time.Duration {
	if want <= 0 {
		want = 24 * time.Hour
	}
	lim, ok := tripayExpiryLimits[strings.ToUpper(strings.TrimSpace(method))]
	if !ok {
		lim = [2]int{1, 1440}
	}
	lo, hi := time.Duration(lim[0])*time.Minute, time.Duration(lim[1])*time.Minute
	if want > hi {
		return hi
	}
	if want < lo {
		return lo
	}
	return want
}

// TripayTransaction adalah hasil transaction/detail, satu-satunya sumber kebenaran status lunas Tripay.
type TripayTransaction struct {
	Reference   string
	MerchantRef string
	Status      string // UNPAID | PAID | EXPIRED | FAILED | REFUND
	Amount      int    // total yang dibayar pembeli (bisa termasuk biaya yang dibebankan ke pembeli)
	FeeCustomer int
	PaidAt      time.Time
}

func (t *TripayTransaction) IsPaid() bool   { return t.Status == "PAID" }
func (t *TripayTransaction) IsClosed() bool { return t.Status == "EXPIRED" || t.Status == "FAILED" }

// Covers: nominal Tripay sama dengan tagihan, dengan atau tanpa biaya yang dibebankan ke pembeli.
func (t *TripayTransaction) Covers(want int) bool {
	return t.Amount == want || (t.FeeCustomer > 0 && t.Amount-t.FeeCustomer == want)
}

// TripaySignature menghitung signature permintaan transaksi: hex(HMAC-SHA256(merchant_code+merchant_ref+amount, private key)).
func TripaySignature(merchantCode, merchantRef string, amount int, privateKey string) string {
	m := hmac.New(sha256.New, []byte(privateKey))
	m.Write([]byte(merchantCode + merchantRef + strconv.Itoa(amount)))
	return hex.EncodeToString(m.Sum(nil))
}

// TripayCallbackSignature menghitung X-Callback-Signature untuk body mentah.
func TripayCallbackSignature(raw []byte, privateKey string) string {
	m := hmac.New(sha256.New, []byte(privateKey))
	m.Write(raw)
	return hex.EncodeToString(m.Sum(nil))
}

type TripayClient struct {
	APIKey       string
	PrivateKey   string
	MerchantCode string
	Method       string // kode channel Tripay, mis. QRIS, BRIVA, BCAVA
	BaseURL      string // https://tripay.co.id/api-sandbox atau https://tripay.co.id/api
	HTTP         *http.Client
	Now          func() time.Time
}

func NewTripay(apiKey, privateKey, merchantCode, method string, production bool) *TripayClient {
	base := "https://tripay.co.id/api-sandbox"
	if production {
		base = "https://tripay.co.id/api"
	}
	if method == "" {
		method = "QRIS"
	}
	return &TripayClient{APIKey: apiKey, PrivateKey: privateKey, MerchantCode: merchantCode, Method: strings.ToUpper(method),
		BaseURL: base, HTTP: &http.Client{Timeout: 15 * time.Second}, Now: time.Now}
}

func (c *TripayClient) do(ctx context.Context, method, path string, payload any) (int, []byte, error) {
	var body io.Reader
	if payload != nil {
		var buf bytes.Buffer
		enc := json.NewEncoder(&buf)
		enc.SetEscapeHTML(false)
		if err := enc.Encode(payload); err != nil {
			return 0, nil, err
		}
		body = &buf
	}
	req, err := http.NewRequestWithContext(ctx, method, c.BaseURL+path, body)
	if err != nil {
		return 0, nil, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.APIKey)
	res, err := c.HTTP.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	return res.StatusCode, raw, nil
}

type tripayItem struct {
	SKU      string `json:"sku"`
	Name     string `json:"name"`
	Price    int    `json:"price"`
	Quantity int    `json:"quantity"`
}

func (c *TripayClient) ExpiryFor(want time.Duration) time.Duration {
	return TripayExpiry(c.Method, want)
}

func (c *TripayClient) Create(ctx context.Context, r RedirectRequest) (*RedirectResult, error) {
	// Batas bayar: ExpiresAt dari order bila ada, selain itu ExpiredHours; selalu dalam rentang channel.
	exp := c.Now().Add(c.ExpiryFor(time.Duration(r.ExpiredHours) * time.Hour))
	if !r.ExpiresAt.IsZero() {
		exp = r.ExpiresAt
	}
	payload := map[string]any{
		"method":         c.Method,
		"merchant_ref":   r.ReferenceID,
		"amount":         r.Amount,
		"customer_name":  firstNonEmptyStr(r.BuyerName, "Pelanggan Lirasa"),
		"customer_email": firstNonEmptyStr(r.BuyerEmail, "pelanggan@lirasa.local"),
		"order_items":    []tripayItem{{SKU: r.ReferenceID, Name: r.Product, Price: r.Amount, Quantity: 1}},
		"callback_url":   r.NotifyURL,
		"return_url":     r.ReturnURL,
		"expired_time":   exp.Unix(),
		"signature":      TripaySignature(c.MerchantCode, r.ReferenceID, r.Amount, c.PrivateKey),
	}
	if r.BuyerPhone != "" {
		payload["customer_phone"] = r.BuyerPhone
	}
	code, raw, err := c.do(ctx, http.MethodPost, "/transaction/create", payload)
	if err != nil {
		return nil, err
	}
	var res struct {
		Success bool   `json:"success"`
		Message string `json:"message"`
		Data    struct {
			Reference   string `json:"reference"`
			CheckoutURL string `json:"checkout_url"`
		} `json:"data"`
	}
	_ = json.Unmarshal(raw, &res)
	if code >= 300 || !res.Success || res.Data.Reference == "" || res.Data.CheckoutURL == "" {
		return nil, fmt.Errorf("tripay create: HTTP %d %s", code, res.Message)
	}
	return &RedirectResult{SessionID: res.Data.Reference, URL: res.Data.CheckoutURL}, nil
}

var ErrTripayNotFound = errors.New("transaksi tidak ditemukan di Tripay")

func (c *TripayClient) Detail(ctx context.Context, reference string) (*TripayTransaction, error) {
	code, raw, err := c.do(ctx, http.MethodGet, "/transaction/detail?reference="+url.QueryEscape(reference), nil)
	if err != nil {
		return nil, err
	}
	var res struct {
		Success bool   `json:"success"`
		Message string `json:"message"`
		Data    struct {
			Reference   string      `json:"reference"`
			MerchantRef string      `json:"merchant_ref"`
			Status      string      `json:"status"`
			Amount      json.Number `json:"amount"`
			FeeCustomer json.Number `json:"fee_customer"`
			PaidAt      json.Number `json:"paid_at"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &res); err != nil {
		return nil, fmt.Errorf("tripay detail: HTTP %d, isi tidak terbaca", code)
	}
	if code == http.StatusNotFound {
		return nil, ErrTripayNotFound
	}
	if code >= 300 || !res.Success || res.Data.Status == "" {
		return nil, fmt.Errorf("tripay detail: HTTP %d %s", code, res.Message)
	}
	amt, _ := res.Data.Amount.Float64()
	fee, _ := res.Data.FeeCustomer.Float64()
	t := &TripayTransaction{Reference: res.Data.Reference, MerchantRef: res.Data.MerchantRef, Status: strings.ToUpper(res.Data.Status),
		Amount: int(amt), FeeCustomer: int(fee)}
	if ts, err := res.Data.PaidAt.Int64(); err == nil && ts > 0 {
		t.PaidAt = time.Unix(ts, 0)
	}
	return t, nil
}

func (c *TripayClient) ValidCallback(raw []byte, signature string) bool {
	if c.PrivateKey == "" || signature == "" {
		return false
	}
	return hmac.Equal([]byte(strings.ToLower(strings.TrimSpace(signature))), []byte(TripayCallbackSignature(raw, c.PrivateKey)))
}

// TripayCallback adalah isi callback Tripay. Hanya dipakai untuk tahu transaksi mana yang dicek ulang.
type TripayCallback struct {
	Reference   string `json:"reference"`
	MerchantRef string `json:"merchant_ref"`
	Status      string `json:"status"`
}

func firstNonEmptyStr(v ...string) string {
	for _, s := range v {
		if s != "" {
			return s
		}
	}
	return ""
}
