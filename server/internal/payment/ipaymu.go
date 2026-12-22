// Package payment berisi integrasi iPaymu API v2 dan alur order (PRD 4.3).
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
	"strconv"
	"strings"
	"time"
)

// Gateway adalah kontrak ke payment gateway. Diimplementasikan oleh IPaymu dan Fake (test/dev).
type Gateway interface {
	CreateRedirect(ctx context.Context, req RedirectRequest) (*RedirectResult, error)
	CheckTransaction(ctx context.Context, transactionID string) (*Transaction, error)
	// FindByReference mencari ID transaksi iPaymu untuk referenceId kita sejak tanggal since.
	// Mengembalikan "" bila belum ada transaksi (pelanggan belum memilih metode bayar).
	FindByReference(ctx context.Context, referenceID string, since time.Time) (string, error)
}

type RedirectRequest struct {
	ReferenceID  string
	Product      string
	Amount       int
	BuyerName    string
	BuyerEmail   string
	BuyerPhone   string
	ReturnURL    string
	CancelURL    string
	NotifyURL    string
	ExpiredHours int
	// ExpiresAt: batas bayar tepat (dipakai Tripay, yang batasnya berbeda per channel). Kosong = ExpiredHours.
	ExpiresAt time.Time
	// CardOnly: halaman bayar hanya menampilkan kartu kredit/debit (dipakai Midtrans untuk pembeli luar negeri).
	CardOnly bool
}

type RedirectResult struct {
	SessionID string
	URL       string
}

// Transaction adalah hasil "cek transaksi" iPaymu — satu-satunya sumber kebenaran status lunas.
type Transaction struct {
	TransactionID string
	ReferenceID   string
	Status        int // 1 = berhasil, 6 = berhasil (belum settle), 0 = pending, -2 = kedaluwarsa
	StatusDesc    string
	Amount        int // total yang dibayar pembeli; termasuk biaya bila biaya dibebankan ke pembeli
	Fee           int // total biaya admin iPaymu untuk transaksi ini
	SubTotal      int // harga produk sebelum biaya, bila dikirim iPaymu (0 = tidak ada)
	SessionID     string
	PaidAt        time.Time
}

// Covers: perkiraan apakah nominal transaksi sesuai tagihan want. Hanya untuk catatan log, bukan syarat lunas.
// Fee dari iPaymu adalah total biaya admin, dan sebagian bisa dibebankan ke pembeli (contoh produksi:
// tagihan 75.000, pembeli membayar 76.350, Fee 1.725). Karena itu yang dicek: pembeli membayar paling
// sedikit tagihan, dan kelebihannya tidak melebihi total biaya. Bayar kurang tetap ditolak.
// Bila iPaymu mengirim SubTotal (harga produk sebelum biaya), nilainya juga harus sama dengan tagihan.
func (t *Transaction) Covers(want int) bool {
	if t.SubTotal > 0 && t.SubTotal != want {
		return false
	}
	return t.Amount >= want && t.Amount-want <= t.Fee
}

func (t *Transaction) IsPaid() bool    { return t.Status == 1 || t.Status == 6 }
func (t *Transaction) IsExpired() bool { return t.Status == -2 }

var wib = time.FixedZone("WIB", 7*3600)

// paymentBody: urutan field tetap dan qty/price bertipe angka, mengikuti klien iPaymu yang sudah terbukti di arvepos.
type paymentBody struct {
	Product     []string `json:"product"`
	Qty         []int    `json:"qty"`
	Price       []int    `json:"price"`
	ReturnURL   string   `json:"returnUrl"`
	CancelURL   string   `json:"cancelUrl"`
	NotifyURL   string   `json:"notifyUrl"`
	ReferenceID string   `json:"referenceId"`
	BuyerName   string   `json:"buyerName"`
	BuyerEmail  string   `json:"buyerEmail"`
	BuyerPhone  string   `json:"buyerPhone,omitempty"`
	Expired     int      `json:"expired"`
	ExpiredType string   `json:"expiredType"`
}

type IPaymu struct {
	VA      string
	APIKey  string
	BaseURL string // https://sandbox.ipaymu.com atau https://my.ipaymu.com
	HTTP    *http.Client
	Now     func() time.Time
}

func NewIPaymu(va, apiKey string, sandbox bool) *IPaymu {
	base := "https://my.ipaymu.com"
	if sandbox {
		base = "https://sandbox.ipaymu.com"
	}
	return &IPaymu{VA: va, APIKey: apiKey, BaseURL: base, HTTP: &http.Client{Timeout: 15 * time.Second}, Now: time.Now}
}

// Sign membuat signature sesuai dokumentasi iPaymu v2:
// StringToSign = METHOD:VA:lowercase(hex(sha256(body))):APIKey
// Signature    = hex(HMAC-SHA256(StringToSign, APIKey))
func Sign(method, va string, body []byte, apiKey string) string {
	h := sha256.Sum256(body)
	s := strings.ToUpper(method) + ":" + va + ":" + strings.ToLower(hex.EncodeToString(h[:])) + ":" + apiKey
	mac := hmac.New(sha256.New, []byte(apiKey))
	mac.Write([]byte(s))
	return hex.EncodeToString(mac.Sum(nil))
}

func (c *IPaymu) post(ctx context.Context, path string, payload any, out any) error {
	// Tanpa escape HTML: json.Marshal mengubah "&", "<", ">" menjadi \u0026 dst. Nama pasangan seperti "Raka & Sekar"
	// lalu terkirim sebagai \u0026, dan iPaymu menghitung ulang tanda tangan dari isi yang sudah didekode,
	// sehingga ditolak "unauthorized signature". Tanda tangan harus dihitung dari byte yang sama persis dengan yang dikirim.
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(payload); err != nil {
		return err
	}
	body := bytes.TrimRight(buf.Bytes(), "\n")
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.BaseURL+path, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("va", c.VA)
	req.Header.Set("signature", Sign("POST", c.VA, body, c.APIKey))
	req.Header.Set("Accept", "application/json")
	// Timestamp memakai WIB (UTC+7), sama dengan klien iPaymu di proyek arvepos yang sudah berjalan di produksi.
	req.Header.Set("timestamp", c.Now().In(wib).Format("20060102150405"))
	res, err := c.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if res.StatusCode >= 300 {
		return fmt.Errorf("ipaymu %s: HTTP %d: %s", path, res.StatusCode, raw)
	}
	return json.Unmarshal(raw, out)
}

func (c *IPaymu) CreateRedirect(ctx context.Context, r RedirectRequest) (*RedirectResult, error) {
	payload := paymentBody{
		Product: []string{r.Product}, Qty: []int{1}, Price: []int{r.Amount},
		ReturnURL: r.ReturnURL, CancelURL: r.CancelURL, NotifyURL: r.NotifyURL, ReferenceID: r.ReferenceID,
		BuyerName: r.BuyerName, BuyerEmail: r.BuyerEmail, BuyerPhone: r.BuyerPhone,
		Expired: r.ExpiredHours, ExpiredType: "hours",
	}
	var res struct {
		Status  int    `json:"Status"`
		Message string `json:"Message"`
		Data    struct {
			SessionID string `json:"SessionID"`
			URL       string `json:"Url"`
		} `json:"Data"`
	}
	if err := c.post(ctx, "/api/v2/payment", payload, &res); err != nil {
		return nil, err
	}
	if res.Status != 200 || res.Data.URL == "" {
		return nil, fmt.Errorf("ipaymu payment: %d %s", res.Status, res.Message)
	}
	return &RedirectResult{SessionID: res.Data.SessionID, URL: res.Data.URL}, nil
}

func (c *IPaymu) CheckTransaction(ctx context.Context, trxID string) (*Transaction, error) {
	var res struct {
		Status  int    `json:"Status"`
		Message string `json:"Message"`
		Data    struct {
			TransactionID json.Number `json:"TransactionId"`
			SessionID     string      `json:"SessionId"`
			ReferenceID   string      `json:"ReferenceId"`
			Status        int         `json:"Status"`
			StatusDesc    string      `json:"StatusDesc"`
			Amount        json.Number `json:"Amount"`
			Fee           json.Number `json:"Fee"`
			SubTotal      json.Number `json:"SubTotal"`
			SuccessDate   string      `json:"SuccessDate"`
		} `json:"Data"`
	}
	if err := c.post(ctx, "/api/v2/transaction", map[string]string{"transactionId": trxID, "account": c.VA}, &res); err != nil {
		return nil, err
	}
	if res.Status != 200 {
		return nil, fmt.Errorf("ipaymu transaction: %d %s", res.Status, res.Message)
	}
	amt, _ := res.Data.Amount.Float64()
	fee, _ := res.Data.Fee.Float64()
	sub, _ := res.Data.SubTotal.Float64()
	t := &Transaction{
		TransactionID: res.Data.TransactionID.String(),
		SessionID:     res.Data.SessionID,
		ReferenceID:   res.Data.ReferenceID,
		Status:        res.Data.Status,
		StatusDesc:    res.Data.StatusDesc,
		Amount:        int(amt),
		Fee:           int(fee),
		SubTotal:      int(sub),
	}
	if ts, err := time.ParseInLocation("2006-01-02 15:04:05", res.Data.SuccessDate, time.FixedZone("WIB", 7*3600)); err == nil {
		t.PaidAt = ts
	}
	return t, nil
}

// FindByReference memakai riwayat transaksi iPaymu (/api/v2/history), sama dengan rekonsiliasi di arvepos.
// Dipakai saat ID transaksi belum diketahui: yang tersimpan setelah checkout hanya SessionID, dan
// /api/v2/transaction butuh ID transaksi, bukan SessionID.
func (c *IPaymu) FindByReference(ctx context.Context, ref string, since time.Time) (string, error) {
	start, end := since.In(wib).Format("2006-01-02"), c.Now().In(wib).Format("2006-01-02")
	for page := 1; page <= 5; page++ {
		var res struct {
			Status  int             `json:"Status"`
			Message string          `json:"Message"`
			Data    json.RawMessage `json:"Data"`
		}
		body := map[string]any{"date": "created_at", "startdate": start, "enddate": end, "page": page, "limit": 20, "orderBy": "created_at", "order": "DESC"}
		if err := c.post(ctx, "/api/v2/history", body, &res); err != nil {
			return "", err
		}
		if res.Status != 200 {
			return "", fmt.Errorf("ipaymu history: %d %s", res.Status, res.Message)
		}
		items, pages := parseHistory(res.Data)
		for _, it := range items {
			if it.ref == ref && it.id != "" {
				return it.id, nil
			}
		}
		if page >= pages {
			break
		}
	}
	return "", nil
}

type historyItem struct{ id, ref string }

// parseHistory membaca isi Data riwayat iPaymu. Nama kunci daftar dan jumlah halaman tidak seragam,
// jadi beberapa nama dicoba (sama seperti klien arvepos).
func parseHistory(raw json.RawMessage) ([]historyItem, int) {
	var list []map[string]any
	var obj map[string]json.RawMessage
	if json.Unmarshal(raw, &obj) == nil {
		for _, k := range []string{"Transaction", "Transactions", "Data"} {
			if v, ok := obj[k]; ok && json.Unmarshal(v, &list) == nil {
				break
			}
			list = nil
		}
	} else {
		_ = json.Unmarshal(raw, &list)
	}
	str := func(v any) string {
		switch x := v.(type) {
		case nil:
			return ""
		case float64:
			return strconv.FormatFloat(x, 'f', -1, 64)
		default:
			return strings.TrimSpace(fmt.Sprint(x))
		}
	}
	var items []historyItem
	for _, t := range list {
		id := t["TransactionId"]
		if id == nil {
			id = t["Id"]
		}
		items = append(items, historyItem{id: str(id), ref: str(t["ReferenceId"])})
	}
	pages := 1
	for _, k := range []string{"Total_Page", "TotalPage"} {
		if v, ok := obj[k]; ok {
			var n json.Number
			if json.Unmarshal(v, &n) == nil {
				if f, err := n.Float64(); err == nil && f > 0 {
					pages = int(f)
				}
			} else {
				var sn string
				if json.Unmarshal(v, &sn) == nil {
					if f, err := strconv.Atoi(sn); err == nil && f > 0 {
						pages = f
					}
				}
			}
			break
		}
	}
	return items, pages
}

// Callback adalah isi notifyUrl iPaymu. Hanya dipakai untuk tahu transaksi mana yang harus dicek ulang.
type Callback struct {
	TrxID       string `json:"trx_id"`
	SID         string `json:"sid"`
	ReferenceID string `json:"reference_id"`
	Status      string `json:"status"`
	StatusCode  string `json:"status_code"`
	Amount      string `json:"amount"`
}

var ErrBadCallback = errors.New("callback tidak lengkap")

// ParseCallback menerima form-urlencoded maupun JSON.
func ParseCallback(r *http.Request) (*Callback, []byte, error) {
	raw, err := io.ReadAll(io.LimitReader(r.Body, 64<<10))
	if err != nil {
		return nil, nil, err
	}
	cb := &Callback{}
	if strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
		var m map[string]any
		if err := json.Unmarshal(raw, &m); err != nil {
			return nil, raw, ErrBadCallback
		}
		get := func(k string) string {
			if v, ok := m[k]; ok && v != nil {
				return strings.TrimSpace(fmt.Sprint(v))
			}
			return ""
		}
		cb.TrxID, cb.SID, cb.ReferenceID = get("trx_id"), get("sid"), get("reference_id")
		cb.Status, cb.StatusCode, cb.Amount = get("status"), get("status_code"), get("amount")
	} else {
		r.Body = io.NopCloser(bytes.NewReader(raw))
		if err := r.ParseForm(); err != nil {
			return nil, raw, ErrBadCallback
		}
		cb.TrxID, cb.SID, cb.ReferenceID = r.PostForm.Get("trx_id"), r.PostForm.Get("sid"), r.PostForm.Get("reference_id")
		cb.Status, cb.StatusCode, cb.Amount = r.PostForm.Get("status"), r.PostForm.Get("status_code"), r.PostForm.Get("amount")
		js, _ := json.Marshal(r.PostForm)
		raw = js
	}
	if cb.TrxID == "" || cb.ReferenceID == "" {
		return cb, raw, ErrBadCallback
	}
	return cb, raw, nil
}
