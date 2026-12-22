package payment

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"undangan-lirasa/server/internal/domain"
	"undangan-lirasa/server/internal/store"
)

func setupTripay(t *testing.T) (*Service, *FakeTripay, *store.Memory, *clock, *domain.Invitation) {
	t.Helper()
	svc, _, st, ck, inv := setup(t)
	tp := NewFakeTripay("http://localhost")
	svc.Tripay, svc.Active = tp, GatewayTripay
	return svc, tp, st, ck, inv
}

func TestTripaySignatures(t *testing.T) {
	m := hmac.New(sha256.New, []byte("priv"))
	m.Write([]byte("T0001" + "TDG-1" + "249000"))
	if TripaySignature("T0001", "TDG-1", 249000, "priv") != hex.EncodeToString(m.Sum(nil)) {
		t.Fatal("signature transaksi salah")
	}
	c := NewTripay("DEV-key", "priv", "T0001", "", false)
	raw := []byte(`{"reference":"DEV-T1","status":"PAID"}`)
	if !c.ValidCallback(raw, TripayCallbackSignature(raw, "priv")) || c.ValidCallback(raw, TripayCallbackSignature(raw, "lain")) {
		t.Fatal("verifikasi callback salah")
	}
	if NewTripay("k", "", "m", "", false).ValidCallback(raw, TripayCallbackSignature(raw, "")) {
		t.Fatal("tanpa private key tidak boleh lolos")
	}
}

func TestTripayCallbackActivatesOnceAfterDetailCheck(t *testing.T) {
	svc, tp, st, _, inv := setupTripay(t)
	o := checkout(t, svc, inv, domain.PkgSignature, "")
	if o.Gateway != GatewayTripay || o.GatewayRef == "" || o.PaymentURL != "http://localhost/dev/tripay/"+o.GatewayRef {
		t.Fatalf("order tripay: %+v", o)
	}
	// Callback bertanda tangan benar yang mengaku PAID, tetapi detail masih UNPAID.
	fake, _ := json.Marshal(map[string]any{"reference": o.GatewayRef, "merchant_ref": o.ReferenceID, "status": "PAID"})
	if _, err := svc.HandleTripayCallback(context.Background(), fake, TripayCallbackSignature(fake, FakeTripayPrivateKey), "payment_status"); err != nil {
		t.Fatal(err)
	}
	if g, _ := st.GetOrderByRef(context.Background(), o.ReferenceID); g.Status != domain.OrderPending {
		t.Fatal("isi callback tidak boleh melunasi")
	}
	raw, sig := tp.SetStatus(o.GatewayRef, "PAID")
	for i := 0; i < 3; i++ {
		if _, err := svc.HandleTripayCallback(context.Background(), raw, sig, "payment_status"); err != nil {
			t.Fatal(err)
		}
	}
	g, _ := st.GetOrderByRef(context.Background(), o.ReferenceID)
	if g.Status != domain.OrderPaid || svc.Notify.(*recNotify).invoices != 1 {
		t.Fatalf("lunas sekali: %+v", g)
	}
	if i, _ := st.GetInvitation(context.Background(), inv.ID); i.Status != domain.StatusActive {
		t.Fatal("undangan harus aktif")
	}
}

func TestTripayBadSignatureAndForeignReference(t *testing.T) {
	svc, tp, st, _, inv := setupTripay(t)
	o := checkout(t, svc, inv, domain.PkgSignature, "")
	raw, _ := tp.SetStatus(o.GatewayRef, "PAID")
	if _, err := svc.HandleTripayCallback(context.Background(), raw, TripayCallbackSignature(raw, "palsu"), "payment_status"); !errors.Is(err, ErrBadSignature) {
		t.Fatalf("harus ErrBadSignature: %v", err)
	}
	// Reference Tripay order lain yang sudah lunas tidak boleh melunasi order ini.
	inv2 := &domain.Invitation{Slug: "lain", Theme: "botanikal", Status: domain.StatusDraft, Package: domain.PkgCoba, Content: []byte(`{}`)}
	_ = st.CreateInvitation(context.Background(), inv2)
	o2 := checkout(t, svc, inv2, domain.PkgSignature, "")
	cb, _ := json.Marshal(map[string]any{"reference": o.GatewayRef, "merchant_ref": o2.ReferenceID, "status": "PAID"})
	_, _ = svc.HandleTripayCallback(context.Background(), cb, TripayCallbackSignature(cb, FakeTripayPrivateKey), "payment_status")
	if g, _ := st.GetOrderByRef(context.Background(), o2.ReferenceID); g.Status != domain.OrderPending {
		t.Fatal("reference milik order lain melunasi order ini")
	}
	// Event lain diabaikan.
	if _, err := svc.HandleTripayCallback(context.Background(), raw, TripayCallbackSignature(raw, FakeTripayPrivateKey), "other"); err != nil {
		t.Fatal(err)
	}
	if g, _ := st.GetOrderByRef(context.Background(), o.ReferenceID); g.Status != domain.OrderPending {
		t.Fatal("event bukan payment_status tidak boleh diproses")
	}
}

func TestTripayAmountMismatchAndFeeCustomer(t *testing.T) {
	svc, tp, st, _, inv := setupTripay(t)
	o := checkout(t, svc, inv, domain.PkgSignature, "")
	tp.SetStatus(o.GatewayRef, "PAID")
	tp.AmountOverride[o.GatewayRef] = 1000
	if _, err := svc.Verify(context.Background(), o.ReferenceID, ""); !errors.Is(err, ErrAmountMismatch) {
		t.Fatalf("nominal beda: %v", err)
	}
	if g, _ := st.GetOrderByRef(context.Background(), o.ReferenceID); g.Status != domain.OrderPending {
		t.Fatal("tidak boleh lunas")
	}
	if !(&TripayTransaction{Amount: 253250, FeeCustomer: 4250}).Covers(249000) || (&TripayTransaction{Amount: 248000}).Covers(249000) {
		t.Fatal("Covers salah")
	}
}

func TestTripayExpiredAndPolling(t *testing.T) {
	svc, tp, st, ck, inv := setupTripay(t)
	o := checkout(t, svc, inv, domain.PkgSignature, "")
	raw, sig := tp.SetStatus(o.GatewayRef, "EXPIRED")
	if _, err := svc.HandleTripayCallback(context.Background(), raw, sig, "payment_status"); err != nil {
		t.Fatal(err)
	}
	if g, _ := st.GetOrderByRef(context.Background(), o.ReferenceID); g.Status != domain.OrderExpired {
		t.Fatalf("harus kedaluwarsa: %s", g.Status)
	}
	o2 := checkout(t, svc, inv, domain.PkgSignature, "")
	tp.SetStatus(o2.GatewayRef, "PAID")
	ck.t = ck.t.Add(time.Minute)
	svc.PollPending(context.Background())
	if g, _ := st.GetOrderByRef(context.Background(), o2.ReferenceID); g.Status != domain.OrderPaid {
		t.Fatal("polling harus melunasi")
	}
}

func TestTripayLatePaymentGoesToRefundQueue(t *testing.T) {
	svc, tp, st, _, inv := setupTripay(t)
	o := checkout(t, svc, inv, domain.PkgSignature, "")
	if _, err := svc.CancelOrder(context.Background(), o.ReferenceID, "u"); err != nil {
		t.Fatal(err)
	}
	raw, sig := tp.SetStatus(o.GatewayRef, "PAID")
	if _, err := svc.HandleTripayCallback(context.Background(), raw, sig, "payment_status"); err != nil {
		t.Fatal(err)
	}
	logs, _ := st.ListAudit(context.Background(), 50)
	for _, l := range logs {
		if l.Action == "order.paid_invitation_closed" && l.Actor == GatewayTripay {
			return
		}
	}
	t.Fatal("pembayaran terlambat harus masuk antrean refund")
}

func TestTripayClientCreateAndDetail(t *testing.T) {
	var created map[string]any
	var auth string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth = r.Header.Get("Authorization")
		switch r.URL.Path {
		case "/transaction/create":
			b, _ := io.ReadAll(r.Body)
			_ = json.Unmarshal(b, &created)
			_, _ = w.Write([]byte(`{"success":true,"data":{"reference":"DEV-T123","checkout_url":"https://tripay.co.id/checkout/DEV-T123","status":"UNPAID"}}`))
		case "/transaction/detail":
			if r.URL.Query().Get("reference") != "DEV-T123" {
				w.WriteHeader(404)
				_, _ = w.Write([]byte(`{"success":false,"message":"Transaction not found"}`))
				return
			}
			_, _ = w.Write([]byte(`{"success":true,"data":{"reference":"DEV-T123","merchant_ref":"TDG-1","status":"PAID","amount":249000,"fee_customer":0,"paid_at":1766390400}}`))
		}
	}))
	defer srv.Close()
	c := NewTripay("DEV-key", "priv", "T0001", "briva", false)
	c.BaseURL = srv.URL
	res, err := c.Create(context.Background(), RedirectRequest{ReferenceID: "TDG-1", Product: "Lirasa Signature", Amount: 249000, BuyerName: "Raka & Sekar",
		BuyerEmail: "r@contoh.id", ReturnURL: "https://x/app/bayar/TDG-1", NotifyURL: "https://x/api/v1/webhooks/tripay"})
	if err != nil || res.SessionID != "DEV-T123" || res.URL == "" {
		t.Fatalf("create: %v %+v", err, res)
	}
	if auth != "Bearer DEV-key" || created["method"] != "BRIVA" || created["signature"] != TripaySignature("T0001", "TDG-1", 249000, "priv") ||
		created["callback_url"] != "https://x/api/v1/webhooks/tripay" || created["amount"].(float64) != 249000 {
		t.Fatalf("body create salah: %v (%s)", created, auth)
	}
	d, err := c.Detail(context.Background(), "DEV-T123")
	if err != nil || !d.IsPaid() || d.MerchantRef != "TDG-1" || d.Amount != 249000 || d.PaidAt.IsZero() {
		t.Fatalf("detail: %v %+v", err, d)
	}
	if _, err := c.Detail(context.Background(), "lain"); !errors.Is(err, ErrTripayNotFound) {
		t.Fatalf("404: %v", err)
	}
}
