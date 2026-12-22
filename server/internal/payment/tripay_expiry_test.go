package payment

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"undangan-lirasa/server/internal/domain"
)

func TestTripayExpiryPerChannel(t *testing.T) {
	day := 24 * time.Hour
	cases := []struct {
		method string
		want   time.Duration
		got    time.Duration
	}{
		{"QRIS", day, time.Hour},
		{"qris", day, time.Hour},
		{"QRISC", day, day},
		{"BSIVA", day, 3 * time.Hour},
		{"DANA", day, time.Hour},
		{"BCAVA", day, day},
		{"BCAVA", 5 * time.Minute, 15 * time.Minute},
		{"BRIVA", day, day},     // tidak ada di tabel: bawaan Tripay 24 jam
		{"BRIVA", 3 * day, day}, // tidak ada di tabel: paling lama 24 jam
		{"QRIS", 0, time.Hour},
	}
	for _, c := range cases {
		if g := TripayExpiry(c.method, c.want); g != c.got {
			t.Errorf("%s %v: dapat %v, harus %v", c.method, c.want, g, c.got)
		}
	}
}

func TestTripayQRISOrderExpiresInOneHour(t *testing.T) {
	svc, tp, _, ck, inv := setupTripay(t)
	o := checkout(t, svc, inv, domain.PkgSignature, "")
	if !o.ExpiresAt.Equal(ck.Now().Add(time.Hour)) || !tp.LastExpiresAt.Equal(o.ExpiresAt) {
		t.Fatalf("QRIS harus berlaku 60 menit di order dan di Tripay: order %v, tripay %v", o.ExpiresAt, tp.LastExpiresAt)
	}
	ck.t = ck.t.Add(59 * time.Minute)
	if again := checkout(t, svc, inv, domain.PkgSignature, ""); again.ReferenceID != o.ReferenceID {
		t.Fatal("tagihan yang masih berlaku harus dipakai ulang")
	}
	ck.t = ck.t.Add(2 * time.Minute)
	if again := checkout(t, svc, inv, domain.PkgSignature, ""); again.ReferenceID == o.ReferenceID {
		t.Fatal("QRIS yang sudah lewat 60 menit tidak boleh dipakai ulang")
	}

	svc2, tp2, _, ck2, inv2 := setupTripay(t)
	tp2.Method = "BCAVA"
	o2 := checkout(t, svc2, inv2, domain.PkgSignature, "")
	if !o2.ExpiresAt.Equal(ck2.Now().Add(domain.OrderTTL)) {
		t.Fatalf("VA BCA tetap 24 jam, dapat %v", o2.ExpiresAt.Sub(ck2.Now()))
	}
}

func TestTripayClientSendsChannelExpiry(t *testing.T) {
	var body map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(b, &body)
		_, _ = w.Write([]byte(`{"success":true,"data":{"reference":"DEV-T1","checkout_url":"https://tripay.co.id/checkout/DEV-T1","status":"UNPAID"}}`))
	}))
	defer srv.Close()
	now := time.Date(2026, 12, 22, 10, 0, 0, 0, time.UTC)
	c := NewTripay("DEV-key", "priv", "T0001", "QRIS", false)
	c.BaseURL, c.Now = srv.URL, func() time.Time { return now }
	if _, err := c.Create(context.Background(), RedirectRequest{ReferenceID: "TDG-1", Product: "P", Amount: 99000, ExpiredHours: 24}); err != nil {
		t.Fatal(err)
	}
	if int64(body["expired_time"].(float64)) != now.Add(time.Hour).Unix() {
		t.Fatalf("QRIS tanpa ExpiresAt harus dipotong ke 60 menit: %v", body["expired_time"])
	}
	at := now.Add(30 * time.Minute)
	if _, err := c.Create(context.Background(), RedirectRequest{ReferenceID: "TDG-2", Product: "P", Amount: 99000, ExpiresAt: at}); err != nil {
		t.Fatal(err)
	}
	if int64(body["expired_time"].(float64)) != at.Unix() {
		t.Fatalf("ExpiresAt order harus dikirim apa adanya: %v", body["expired_time"])
	}
}
