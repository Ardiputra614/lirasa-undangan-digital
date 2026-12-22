package payment

import (
	"bytes"
	"context"
	"crypto/sha512"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// Nama gateway yang disimpan di orders.gateway. Order lama tanpa nilai dianggap iPaymu.
const (
	GatewayIPaymu   = "ipaymu"
	GatewayMidtrans = "midtrans"
	// GatewayMidtransCard: tagihan kartu kredit/debit internasional (pembeli luar negeri) lewat Snap Midtrans.
	GatewayMidtransCard = "midtrans_card"
)

// Midtrans adalah kontrak ke Midtrans (Snap untuk membuat tagihan, GET Status untuk cek ulang).
// Diimplementasikan oleh MidtransClient dan FakeMidtrans (dev/test).
type Midtrans interface {
	// CreateSnap membuat transaksi Snap. Hasil: SessionID = token Snap, URL = redirect_url halaman bayar.
	CreateSnap(ctx context.Context, req RedirectRequest) (*RedirectResult, error)
	// Status menanyakan status transaksi berdasarkan order_id (= reference_id kita).
	// ErrMidtransNotFound bila pelanggan belum memilih metode bayar (transaksi belum ada di Midtrans).
	Status(ctx context.Context, orderID string) (*MidtransStatus, error)
	// ValidSignature memeriksa signature_key notifikasi: SHA512(order_id+status_code+gross_amount+ServerKey).
	ValidSignature(orderID, statusCode, grossAmount, signature string) bool
}

var (
	ErrMidtransNotFound = errors.New("transaksi belum ada di Midtrans")
	ErrBadSignature     = errors.New("signature notifikasi tidak cocok")
)

// MidtransStatus adalah hasil GET /v2/{order_id}/status, satu-satunya sumber kebenaran status lunas Midtrans.
type MidtransStatus struct {
	OrderID           string
	TransactionID     string
	TransactionStatus string // capture | settlement | pending | deny | cancel | expire | failure | refund | ...
	FraudStatus       string // accept | challenge | deny (kosong untuk metode tanpa pemeriksaan fraud)
	StatusCode        string
	PaymentType       string
	GrossAmount       int
	SettledAt         time.Time
}

// IsPaid mengikuti panduan Midtrans: settlement, atau capture dengan fraud_status accept.
// capture + challenge belum dianggap lunas (menunggu keputusan di dashboard Midtrans).
func (s *MidtransStatus) IsPaid() bool {
	switch s.TransactionStatus {
	case "settlement":
		return s.FraudStatus == "" || s.FraudStatus == "accept"
	case "capture":
		return s.FraudStatus == "accept"
	}
	return false
}

// IsClosed: transaksi tidak akan lunas lagi, tagihan boleh dikedaluwarsakan.
func (s *MidtransStatus) IsClosed() bool {
	return s.TransactionStatus == "expire" || s.TransactionStatus == "cancel"
}

// MidtransSignature menghitung signature_key notifikasi Midtrans.
func MidtransSignature(orderID, statusCode, grossAmount, serverKey string) string {
	h := sha512.Sum512([]byte(orderID + statusCode + grossAmount + serverKey))
	return hex.EncodeToString(h[:])
}

func signatureEqual(a, b string) bool {
	return subtle.ConstantTimeCompare([]byte(strings.ToLower(a)), []byte(strings.ToLower(b))) == 1
}

// parseAmount membaca gross_amount Midtrans ("75000.00") menjadi rupiah utuh.
func parseAmount(s string) (int, error) {
	f, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
	if err != nil {
		return 0, err
	}
	return int(math.Round(f)), nil
}

type MidtransClient struct {
	ServerKey string
	SnapURL   string // https://app.sandbox.midtrans.com atau https://app.midtrans.com
	APIURL    string // https://api.sandbox.midtrans.com atau https://api.midtrans.com
	HTTP      *http.Client
}

func NewMidtrans(serverKey string, production bool) *MidtransClient {
	c := &MidtransClient{ServerKey: serverKey, SnapURL: "https://app.sandbox.midtrans.com", APIURL: "https://api.sandbox.midtrans.com",
		HTTP: &http.Client{Timeout: 15 * time.Second}}
	if production {
		c.SnapURL, c.APIURL = "https://app.midtrans.com", "https://api.midtrans.com"
	}
	return c
}

func (c *MidtransClient) do(ctx context.Context, method, url string, payload any, notifyURL string) (int, []byte, error) {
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
	req, err := http.NewRequestWithContext(ctx, method, url, body)
	if err != nil {
		return 0, nil, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Basic "+base64.StdEncoding.EncodeToString([]byte(c.ServerKey+":")))
	if notifyURL != "" {
		// URL notifikasi per transaksi (menggantikan Notification URL di dashboard), supaya notifikasi
		// selalu kembali ke webhook web ini.
		req.Header.Set("X-Override-Notification", notifyURL)
	}
	res, err := c.HTTP.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	return res.StatusCode, raw, nil
}

type snapBody struct {
	TransactionDetails struct {
		OrderID     string `json:"order_id"`
		GrossAmount int    `json:"gross_amount"`
	} `json:"transaction_details"`
	ItemDetails     []snapItem `json:"item_details"`
	CustomerDetails struct {
		FirstName string `json:"first_name,omitempty"`
		Email     string `json:"email,omitempty"`
		Phone     string `json:"phone,omitempty"`
	} `json:"customer_details"`
	Callbacks struct {
		Finish string `json:"finish,omitempty"`
	} `json:"callbacks"`
	Expiry struct {
		Unit     string `json:"unit"`
		Duration int    `json:"duration"`
	} `json:"expiry"`
	EnabledPayments []string        `json:"enabled_payments,omitempty"`
	CreditCard      *snapCreditCard `json:"credit_card,omitempty"`
}

type snapCreditCard struct {
	Secure bool `json:"secure"` // 3D Secure wajib untuk kartu
}

type snapItem struct {
	ID       string `json:"id"`
	Price    int    `json:"price"`
	Quantity int    `json:"quantity"`
	Name     string `json:"name"`
}

// truncRunes memotong teks ke n karakter (Midtrans membatasi nama item 50 karakter).
func truncRunes(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n])
}

func buildSnap(r RedirectRequest) snapBody {
	var b snapBody
	b.TransactionDetails.OrderID = r.ReferenceID
	b.TransactionDetails.GrossAmount = r.Amount
	// Satu item dengan harga = total, supaya jumlah item_details selalu sama dengan gross_amount.
	b.ItemDetails = []snapItem{{ID: r.ReferenceID, Price: r.Amount, Quantity: 1, Name: truncRunes(r.Product, 50)}}
	b.CustomerDetails.FirstName = truncRunes(r.BuyerName, 255)
	b.CustomerDetails.Email = r.BuyerEmail
	b.CustomerDetails.Phone = r.BuyerPhone
	b.Callbacks.Finish = r.ReturnURL
	hours := r.ExpiredHours
	if hours <= 0 {
		hours = 24
	}
	b.Expiry.Unit, b.Expiry.Duration = "hours", hours
	if r.CardOnly {
		b.EnabledPayments = []string{"credit_card"}
		b.CreditCard = &snapCreditCard{Secure: true}
	}
	return b
}

func (c *MidtransClient) CreateSnap(ctx context.Context, r RedirectRequest) (*RedirectResult, error) {
	code, raw, err := c.do(ctx, http.MethodPost, c.SnapURL+"/snap/v1/transactions", buildSnap(r), r.NotifyURL)
	if err != nil {
		return nil, err
	}
	var res struct {
		Token         string   `json:"token"`
		RedirectURL   string   `json:"redirect_url"`
		ErrorMessages []string `json:"error_messages"`
	}
	_ = json.Unmarshal(raw, &res)
	if code >= 300 || res.Token == "" || res.RedirectURL == "" {
		return nil, fmt.Errorf("midtrans snap: HTTP %d %s", code, strings.Join(res.ErrorMessages, "; "))
	}
	return &RedirectResult{SessionID: res.Token, URL: res.RedirectURL}, nil
}

var wibMidtrans = time.FixedZone("WIB", 7*3600)

func (c *MidtransClient) Status(ctx context.Context, orderID string) (*MidtransStatus, error) {
	code, raw, err := c.do(ctx, http.MethodGet, c.APIURL+"/v2/"+orderID+"/status", nil, "")
	if err != nil {
		return nil, err
	}
	var res struct {
		StatusCode        string `json:"status_code"`
		StatusMessage     string `json:"status_message"`
		OrderID           string `json:"order_id"`
		TransactionID     string `json:"transaction_id"`
		TransactionStatus string `json:"transaction_status"`
		FraudStatus       string `json:"fraud_status"`
		PaymentType       string `json:"payment_type"`
		GrossAmount       string `json:"gross_amount"`
		SettlementTime    string `json:"settlement_time"`
		TransactionTime   string `json:"transaction_time"`
	}
	if err := json.Unmarshal(raw, &res); err != nil {
		return nil, fmt.Errorf("midtrans status: HTTP %d, isi tidak terbaca", code)
	}
	if code == http.StatusNotFound || res.StatusCode == "404" {
		return nil, ErrMidtransNotFound
	}
	if code >= 300 || res.TransactionStatus == "" {
		return nil, fmt.Errorf("midtrans status: HTTP %d %s %s", code, res.StatusCode, res.StatusMessage)
	}
	amt, err := parseAmount(res.GrossAmount)
	if err != nil {
		return nil, fmt.Errorf("midtrans status: gross_amount %q tidak valid", res.GrossAmount)
	}
	st := &MidtransStatus{OrderID: res.OrderID, TransactionID: res.TransactionID, TransactionStatus: res.TransactionStatus,
		FraudStatus: res.FraudStatus, StatusCode: res.StatusCode, PaymentType: res.PaymentType, GrossAmount: amt}
	for _, ts := range []string{res.SettlementTime, res.TransactionTime} {
		if t, err := time.ParseInLocation("2006-01-02 15:04:05", ts, wibMidtrans); err == nil {
			st.SettledAt = t
			break
		}
	}
	return st, nil
}

func (c *MidtransClient) ValidSignature(orderID, statusCode, grossAmount, signature string) bool {
	if c.ServerKey == "" || signature == "" {
		return false
	}
	return signatureEqual(MidtransSignature(orderID, statusCode, grossAmount, c.ServerKey), signature)
}

// MidtransNotification adalah isi HTTP notification Midtrans. Hanya dipakai untuk tahu order mana
// yang harus dicek ulang; status lunas selalu diambil dari GET Status.
type MidtransNotification struct {
	OrderID           string `json:"order_id"`
	StatusCode        string `json:"status_code"`
	GrossAmount       string `json:"gross_amount"`
	SignatureKey      string `json:"signature_key"`
	TransactionID     string `json:"transaction_id"`
	TransactionStatus string `json:"transaction_status"`
	FraudStatus       string `json:"fraud_status"`
}

// ParseMidtransNotification membaca body JSON notifikasi dan memeriksa field wajib.
func ParseMidtransNotification(raw []byte) (*MidtransNotification, error) {
	n := &MidtransNotification{}
	if err := json.Unmarshal(raw, n); err != nil {
		return nil, ErrBadCallback
	}
	if n.OrderID == "" || n.StatusCode == "" || n.GrossAmount == "" || n.SignatureKey == "" {
		return n, ErrBadCallback
	}
	return n, nil
}
