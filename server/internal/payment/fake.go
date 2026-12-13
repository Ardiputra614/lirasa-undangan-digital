package payment

import (
	"context"
	"errors"
	"fmt"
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
