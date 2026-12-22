package payment

import (
	"context"
	"crypto/hmac"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"
)

// Fake meniru iPaymu untuk dev lokal (IPAYMU_MODE=fake) dan test.
// Halaman simulasi /dev/ipaymu/{sid} memanggil Pay lalu mengirim callback ke webhook.
type Fake struct {
	mu         sync.Mutex
	BaseURL    string
	FailCreate error                   // khusus tes: paksa CreateRedirect gagal
	trx        map[string]*Transaction // by transaction id
	bySID      map[string]string
	seq        int
	// AmountOverride dipakai test untuk mensimulasikan nominal yang tidak cocok.
	AmountOverride map[string]int
	// FeeOverride: biaya iPaymu per transaksi, untuk mensimulasikan biaya yang dibebankan ke pembeli.
	FeeOverride map[string]int
}

func NewFake(baseURL string) *Fake {
	return &Fake{BaseURL: baseURL, trx: map[string]*Transaction{}, bySID: map[string]string{}, AmountOverride: map[string]int{}, FeeOverride: map[string]int{}}
}

func (f *Fake) CreateRedirect(_ context.Context, r RedirectRequest) (*RedirectResult, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.FailCreate != nil {
		return nil, f.FailCreate
	}
	f.seq++
	id := fmt.Sprintf("%d", 470000+f.seq)
	sid := "SID-" + id
	f.trx[id] = &Transaction{TransactionID: id, SessionID: id, ReferenceID: r.ReferenceID, Status: 0, StatusDesc: "Pending", Amount: r.Amount}
	f.bySID[sid] = id
	// Fake memakai trx id sebagai gateway_ref agar polling bisa langsung cek.
	return &RedirectResult{SessionID: id, URL: f.BaseURL + "/dev/ipaymu/" + id}, nil
}

func (f *Fake) CheckTransaction(_ context.Context, id string) (*Transaction, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	t, ok := f.trx[id]
	if !ok {
		return nil, errors.New("transaksi tidak ditemukan")
	}
	c := *t
	if a, ok := f.AmountOverride[id]; ok {
		c.Amount = a
	}
	if fee, ok := f.FeeOverride[id]; ok {
		c.Fee = fee
	}
	return &c, nil
}

func (f *Fake) FindByReference(_ context.Context, ref string, _ time.Time) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for id, t := range f.trx {
		if t.ReferenceID == ref {
			return id, nil
		}
	}
	return "", nil
}

func (f *Fake) Get(id string) (*Transaction, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	t, ok := f.trx[id]
	if !ok {
		return nil, false
	}
	c := *t
	return &c, true
}

func (f *Fake) SetStatus(id string, status int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if t, ok := f.trx[id]; ok {
		t.Status = status
		if status == 1 {
			t.StatusDesc = "Berhasil"
		}
	}
}

// FakeServerKey adalah server key FakeMidtrans, dipakai simulator dan tes untuk membuat signature notifikasi.
const FakeServerKey = "fake-midtrans-server-key"

// FakeMidtrans meniru Midtrans untuk dev lokal (MIDTRANS_MODE=fake) dan test.
// Halaman simulasi /dev/midtrans/{order_id} mengubah status lalu mengirim notifikasi ke webhook.
type FakeMidtrans struct {
	mu         sync.Mutex
	BaseURL    string
	FailCreate error
	trx        map[string]*MidtransStatus // by order_id
	created    map[string]bool            // order_id yang sudah dibuat Snap-nya (sebelum dipilih metode bayar)
	amount     map[string]int
	cardOnly   map[string]bool
	seq        int
	// AmountOverride: nominal yang dilaporkan GET Status, untuk mensimulasikan nominal tidak cocok.
	AmountOverride map[string]int
	// StatusErr: paksa GET Status gagal (mensimulasikan Midtrans tidak bisa dihubungi).
	StatusErr error
}

func NewFakeMidtrans(baseURL string) *FakeMidtrans {
	return &FakeMidtrans{BaseURL: baseURL, trx: map[string]*MidtransStatus{}, created: map[string]bool{}, amount: map[string]int{}, cardOnly: map[string]bool{}, AmountOverride: map[string]int{}}
}

func (f *FakeMidtrans) CreateSnap(_ context.Context, r RedirectRequest) (*RedirectResult, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.FailCreate != nil {
		return nil, f.FailCreate
	}
	if f.created[r.ReferenceID] {
		return nil, errors.New("order_id sudah digunakan")
	}
	f.seq++
	f.created[r.ReferenceID] = true
	f.amount[r.ReferenceID] = r.Amount
	f.cardOnly[r.ReferenceID] = r.CardOnly
	return &RedirectResult{SessionID: fmt.Sprintf("snap-token-%d", f.seq), URL: f.BaseURL + "/dev/midtrans/" + r.ReferenceID}, nil
}

// CardOnly: apakah transaksi dibuat khusus kartu (pembeli luar negeri).
func (f *FakeMidtrans) CardOnly(orderID string) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.cardOnly[orderID]
}

func (f *FakeMidtrans) Status(_ context.Context, orderID string) (*MidtransStatus, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.StatusErr != nil {
		return nil, f.StatusErr
	}
	t, ok := f.trx[orderID]
	if !ok {
		return nil, ErrMidtransNotFound
	}
	c := *t
	if a, ok := f.AmountOverride[orderID]; ok {
		c.GrossAmount = a
	}
	return &c, nil
}

func (f *FakeMidtrans) ValidSignature(orderID, statusCode, grossAmount, signature string) bool {
	return signatureEqual(MidtransSignature(orderID, statusCode, grossAmount, FakeServerKey), signature)
}

// Created: order_id pernah dibuat lewat CreateSnap (untuk halaman simulator).
func (f *FakeMidtrans) Created(orderID string) (amount int, ok bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.amount[orderID], f.created[orderID]
}

// SetStatus mensimulasikan pelanggan membayar (settlement) atau tagihan kedaluwarsa (expire), lalu
// mengembalikan notifikasi bertanda tangan seperti yang dikirim Midtrans.
func (f *FakeMidtrans) SetStatus(orderID, txStatus, fraud string) *MidtransNotification {
	f.mu.Lock()
	defer f.mu.Unlock()
	t, ok := f.trx[orderID]
	if !ok {
		f.seq++
		t = &MidtransStatus{OrderID: orderID, TransactionID: fmt.Sprintf("mt-trx-%d", f.seq), PaymentType: "qris", GrossAmount: f.amount[orderID]}
		f.trx[orderID] = t
	}
	t.TransactionStatus, t.FraudStatus = txStatus, fraud
	t.StatusCode = map[bool]string{true: "200", false: "201"}[txStatus == "settlement" || txStatus == "capture"]
	if txStatus == "expire" || txStatus == "cancel" || txStatus == "deny" {
		t.StatusCode = "202"
	}
	gross := fmt.Sprintf("%d.00", t.GrossAmount)
	return &MidtransNotification{OrderID: orderID, StatusCode: t.StatusCode, GrossAmount: gross, TransactionID: t.TransactionID,
		TransactionStatus: txStatus, FraudStatus: fraud, SignatureKey: MidtransSignature(orderID, t.StatusCode, gross, FakeServerKey)}
}

// FakeTripayPrivateKey adalah private key FakeTripay, dipakai simulator dan tes untuk menandatangani callback.
const FakeTripayPrivateKey = "fake-tripay-private-key"

// FakeTripay meniru Tripay untuk dev lokal (TRIPAY_MODE=fake) dan test.
// Halaman simulasi /dev/tripay/{reference} mengubah status lalu mengirim callback ke webhook.
type FakeTripay struct {
	mu         sync.Mutex
	BaseURL    string
	FailCreate error
	DetailErr  error
	trx        map[string]*TripayTransaction // by reference
	seq        int
	// AmountOverride: nominal yang dilaporkan detail, untuk mensimulasikan nominal tidak cocok.
	AmountOverride map[string]int
	// Method: channel yang disimulasikan (bawaan QRIS, sama dengan TRIPAY_METHOD bawaan).
	Method string
	// LastExpiresAt: batas bayar pada permintaan terakhir.
	LastExpiresAt time.Time
}

func (f *FakeTripay) ExpiryFor(want time.Duration) time.Duration {
	m := f.Method
	if m == "" {
		m = "QRIS"
	}
	return TripayExpiry(m, want)
}

func NewFakeTripay(baseURL string) *FakeTripay {
	return &FakeTripay{BaseURL: baseURL, trx: map[string]*TripayTransaction{}, AmountOverride: map[string]int{}}
}

func (f *FakeTripay) Create(_ context.Context, r RedirectRequest) (*RedirectResult, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.FailCreate != nil {
		return nil, f.FailCreate
	}
	f.seq++
	f.LastExpiresAt = r.ExpiresAt
	ref := fmt.Sprintf("DEV-T%05d", f.seq)
	f.trx[ref] = &TripayTransaction{Reference: ref, MerchantRef: r.ReferenceID, Status: "UNPAID", Amount: r.Amount}
	return &RedirectResult{SessionID: ref, URL: f.BaseURL + "/dev/tripay/" + ref}, nil
}

func (f *FakeTripay) Detail(_ context.Context, ref string) (*TripayTransaction, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.DetailErr != nil {
		return nil, f.DetailErr
	}
	t, ok := f.trx[ref]
	if !ok {
		return nil, ErrTripayNotFound
	}
	c := *t
	if a, ok := f.AmountOverride[ref]; ok {
		c.Amount = a
	}
	return &c, nil
}

func (f *FakeTripay) ValidCallback(raw []byte, sig string) bool {
	return hmac.Equal([]byte(strings.ToLower(sig)), []byte(TripayCallbackSignature(raw, FakeTripayPrivateKey)))
}

func (f *FakeTripay) Get(ref string) (*TripayTransaction, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	t, ok := f.trx[ref]
	if !ok {
		return nil, false
	}
	c := *t
	return &c, true
}

// SetStatus mengubah status transaksi lalu mengembalikan body callback dan signature-nya, seperti yang dikirim Tripay.
func (f *FakeTripay) SetStatus(ref, status string) ([]byte, string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	t, ok := f.trx[ref]
	if !ok {
		return nil, ""
	}
	t.Status = status
	if status == "PAID" {
		t.PaidAt = time.Unix(1766390400, 0)
	}
	raw, _ := json.Marshal(map[string]any{"reference": ref, "merchant_ref": t.MerchantRef, "status": status, "total_amount": t.Amount,
		"is_closed_payment": 1, "paid_at": t.PaidAt.Unix()})
	return raw, TripayCallbackSignature(raw, FakeTripayPrivateKey)
}
