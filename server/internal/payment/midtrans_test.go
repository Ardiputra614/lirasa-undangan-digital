package payment

import (
	"context"
	"crypto/sha512"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"undangan-lirasa/server/internal/domain"
	"undangan-lirasa/server/internal/store"
)

func setupMidtrans(t *testing.T) (*Service, *FakeMidtrans, *store.Memory, *clock, *domain.Invitation) {
	t.Helper()
	svc, _, st, ck, inv := setup(t)
	mt := NewFakeMidtrans("http://localhost")
	svc.Midtrans, svc.Active = mt, GatewayMidtrans
	return svc, mt, st, ck, inv
}

func notifyRaw(t *testing.T, n *MidtransNotification) []byte {
	t.Helper()
	b, err := json.Marshal(n)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestMidtransSignatureFormula(t *testing.T) {
	h := sha512.Sum512([]byte("TDG-1" + "200" + "75000.00" + "SB-Mid-server-xyz"))
	if got := MidtransSignature("TDG-1", "200", "75000.00", "SB-Mid-server-xyz"); got != hex.EncodeToString(h[:]) {
		t.Fatal("signature salah")
	}
	c := NewMidtrans("SB-Mid-server-xyz", false)
	if !c.ValidSignature("TDG-1", "200", "75000.00", strings.ToUpper(hex.EncodeToString(h[:]))) {
		t.Fatal("signature benar (huruf besar) harus diterima")
	}
	if c.ValidSignature("TDG-1", "200", "1.00", hex.EncodeToString(h[:])) {
		t.Fatal("gross_amount diubah harus ditolak")
	}
	if NewMidtrans("", false).ValidSignature("TDG-1", "200", "75000.00", hex.EncodeToString(h[:])) {
		t.Fatal("tanpa server key tidak boleh ada signature yang lolos")
	}
}

func TestMidtransCheckoutUsesSnap(t *testing.T) {
	svc, mt, _, _, inv := setupMidtrans(t)
	o := checkout(t, svc, inv, domain.PkgSignature, "")
	if o.Gateway != GatewayMidtrans || !strings.HasPrefix(o.GatewayRef, "snap-token-") || o.PaymentURL != "http://localhost/dev/midtrans/"+o.ReferenceID {
		t.Fatalf("order midtrans salah: %+v", o)
	}
	if amt, ok := mt.Created(o.ReferenceID); !ok || amt != o.Amount {
		t.Fatalf("snap dibuat dengan nominal %d", amt)
	}
}

func TestMidtransNotificationAloneNeverActivates(t *testing.T) {
	svc, mt, st, _, inv := setupMidtrans(t)
	o := checkout(t, svc, inv, domain.PkgSignature, "")
	// Notifikasi bertanda tangan benar yang mengaku settlement, tetapi GET Status belum lunas (pending).
	mt.SetStatus(o.ReferenceID, "pending", "")
	gross := "249000.00"
	n := &MidtransNotification{OrderID: o.ReferenceID, StatusCode: "200", GrossAmount: gross, TransactionID: "x", TransactionStatus: "settlement",
		SignatureKey: MidtransSignature(o.ReferenceID, "200", gross, FakeServerKey)}
	if _, err := svc.HandleMidtransNotification(context.Background(), notifyRaw(t, n)); err != nil {
		t.Fatal(err)
	}
	got, _ := st.GetOrderByRef(context.Background(), o.ReferenceID)
	if got.Status != domain.OrderPending {
		t.Fatal("isi notifikasi tidak boleh menandai lunas")
	}
}

func TestMidtransBadSignatureRejected(t *testing.T) {
	svc, mt, st, _, inv := setupMidtrans(t)
	o := checkout(t, svc, inv, domain.PkgSignature, "")
	n := mt.SetStatus(o.ReferenceID, "settlement", "accept")
	n.SignatureKey = MidtransSignature(o.ReferenceID, n.StatusCode, n.GrossAmount, "kunci-palsu")
	if _, err := svc.HandleMidtransNotification(context.Background(), notifyRaw(t, n)); !errors.Is(err, ErrBadSignature) {
		t.Fatalf("harus ErrBadSignature, dapat %v", err)
	}
	if ev, _ := st.ListPaymentEvents(context.Background(), o.ReferenceID); len(ev) != 0 {
		t.Fatal("notifikasi palsu tidak boleh dicatat")
	}
	if _, err := svc.HandleMidtransNotification(context.Background(), []byte(`{"order_id":"x"}`)); !errors.Is(err, ErrBadCallback) {
		t.Fatalf("notifikasi tidak lengkap harus ErrBadCallback, dapat %v", err)
	}
}

func TestMidtransSettlementActivatesOnceIdempotent(t *testing.T) {
	svc, mt, st, _, inv := setupMidtrans(t)
	o := checkout(t, svc, inv, domain.PkgSignature, "")
	n := mt.SetStatus(o.ReferenceID, "settlement", "accept")
	raw := notifyRaw(t, n)
	for i := 0; i < 3; i++ {
		if _, err := svc.HandleMidtransNotification(context.Background(), raw); err != nil {
			t.Fatal(err)
		}
	}
	got, _ := st.GetOrderByRef(context.Background(), o.ReferenceID)
	if got.Status != domain.OrderPaid || got.GatewayRef != n.TransactionID {
		t.Fatalf("order harus lunas sekali: %+v", got)
	}
	g, _ := st.GetInvitation(context.Background(), inv.ID)
	if g.Status != domain.StatusActive || g.Package != domain.PkgSignature {
		t.Fatalf("undangan harus aktif: %s", g.Status)
	}
	if r := svc.Notify.(*recNotify); r.invoices != 1 {
		t.Fatalf("invoice harus terkirim sekali, %d", r.invoices)
	}
	if ev, _ := st.ListPaymentEvents(context.Background(), o.ReferenceID); len(ev) != 1 {
		t.Fatalf("notifikasi ganda harus tercatat sekali, %d", len(ev))
	}
}

func TestMidtransFailedCheckIsRetriedWhilePending(t *testing.T) {
	svc, mt, st, _, inv := setupMidtrans(t)
	o := checkout(t, svc, inv, domain.PkgSignature, "")
	n := mt.SetStatus(o.ReferenceID, "settlement", "accept")
	raw := notifyRaw(t, n)
	mt.StatusErr = errors.New("midtrans tidak bisa dihubungi")
	if _, err := svc.HandleMidtransNotification(context.Background(), raw); err == nil {
		t.Fatal("cek gagal harus error agar Midtrans mengulang")
	}
	mt.StatusErr = nil
	if _, err := svc.HandleMidtransNotification(context.Background(), raw); err != nil {
		t.Fatal(err)
	}
	if got, _ := st.GetOrderByRef(context.Background(), o.ReferenceID); got.Status != domain.OrderPaid {
		t.Fatal("kiriman ulang untuk order yang masih pending harus diproses")
	}
}

func TestMidtransCaptureChallengeAndDenyNotPaid(t *testing.T) {
	svc, mt, st, _, inv := setupMidtrans(t)
	o := checkout(t, svc, inv, domain.PkgSignature, "")
	for _, c := range [][2]string{{"capture", "challenge"}, {"deny", "deny"}, {"settlement", "deny"}, {"pending", ""}} {
		mt.SetStatus(o.ReferenceID, c[0], c[1])
		if _, err := svc.Verify(context.Background(), o.ReferenceID, ""); !errors.Is(err, ErrNotPaid) {
			t.Fatalf("%v harus ErrNotPaid, dapat %v", c, err)
		}
	}
	mt.SetStatus(o.ReferenceID, "capture", "accept")
	if _, err := svc.Verify(context.Background(), o.ReferenceID, ""); err != nil {
		t.Fatalf("capture + accept harus lunas: %v", err)
	}
	if got, _ := st.GetOrderByRef(context.Background(), o.ReferenceID); got.Status != domain.OrderPaid {
		t.Fatal("harus lunas")
	}
}

func TestMidtransNotFoundIsNotPaid(t *testing.T) {
	svc, _, _, _, inv := setupMidtrans(t)
	o := checkout(t, svc, inv, domain.PkgSignature, "")
	if _, err := svc.Verify(context.Background(), o.ReferenceID, ""); !errors.Is(err, ErrNotPaid) {
		t.Fatalf("transaksi yang belum ada harus ErrNotPaid, dapat %v", err)
	}
}

func TestMidtransAmountMismatchRejected(t *testing.T) {
	svc, mt, st, _, inv := setupMidtrans(t)
	o := checkout(t, svc, inv, domain.PkgSignature, "")
	mt.SetStatus(o.ReferenceID, "settlement", "accept")
	mt.AmountOverride[o.ReferenceID] = 1000
	if _, err := svc.Verify(context.Background(), o.ReferenceID, ""); !errors.Is(err, ErrAmountMismatch) {
		t.Fatalf("nominal beda harus ditolak, dapat %v", err)
	}
	if got, _ := st.GetOrderByRef(context.Background(), o.ReferenceID); got.Status != domain.OrderPending {
		t.Fatal("tidak boleh lunas")
	}
}

func TestMidtransExpireClosesBill(t *testing.T) {
	svc, mt, st, _, inv := setupMidtrans(t)
	o := checkout(t, svc, inv, domain.PkgSignature, "")
	n := mt.SetStatus(o.ReferenceID, "expire", "")
	if _, err := svc.HandleMidtransNotification(context.Background(), notifyRaw(t, n)); err != nil {
		t.Fatal(err)
	}
	if got, _ := st.GetOrderByRef(context.Background(), o.ReferenceID); got.Status != domain.OrderExpired {
		t.Fatalf("tagihan harus kedaluwarsa, %s", got.Status)
	}
	if g, _ := st.GetInvitation(context.Background(), inv.ID); g.Status != domain.StatusDraft {
		t.Fatalf("undangan kembali ke draft, %s", g.Status)
	}
}

func TestMidtransPollingActivates(t *testing.T) {
	svc, mt, st, ck, inv := setupMidtrans(t)
	o := checkout(t, svc, inv, domain.PkgSignature, "")
	mt.SetStatus(o.ReferenceID, "settlement", "accept")
	ck.t = ck.t.Add(time.Minute)
	svc.PollPending(context.Background())
	if got, _ := st.GetOrderByRef(context.Background(), o.ReferenceID); got.Status != domain.OrderPaid {
		t.Fatal("polling harus menandai lunas")
	}
}

func TestMidtransLatePaymentGoesToRefundQueue(t *testing.T) {
	svc, mt, st, _, inv := setupMidtrans(t)
	o := checkout(t, svc, inv, domain.PkgSignature, "")
	if _, err := svc.CancelOrder(context.Background(), o.ReferenceID, "u"); err != nil {
		t.Fatal(err)
	}
	n := mt.SetStatus(o.ReferenceID, "settlement", "accept")
	if _, err := svc.HandleMidtransNotification(context.Background(), notifyRaw(t, n)); err != nil {
		t.Fatal(err)
	}
	logs, _ := st.ListAudit(context.Background(), 50)
	found := false
	for _, l := range logs {
		if l.Action == "order.paid_invitation_closed" && l.Target == o.ReferenceID && l.Actor == GatewayMidtrans {
			found = true
		}
	}
	if !found {
		t.Fatal("pembayaran terlambat harus masuk antrean refund")
	}
}

// Order iPaymu yang dibuat sebelum gateway diganti tetap diselesaikan lewat iPaymu.
func TestOldIPaymuOrderStillSettlesAfterSwitch(t *testing.T) {
	svc, fk, st, _, inv := setup(t)
	old := checkout(t, svc, inv, domain.PkgSignature, "")
	if old.Gateway != GatewayIPaymu {
		t.Fatalf("default harus iPaymu, %q", old.Gateway)
	}
	mt := NewFakeMidtrans("http://localhost")
	svc.Midtrans, svc.Active = mt, GatewayMidtrans
	fk.SetStatus(old.GatewayRef, 1)
	if err := svc.HandleCallback(context.Background(), &Callback{TrxID: old.GatewayRef, ReferenceID: old.ReferenceID, StatusCode: "1"}, []byte(`{}`)); err != nil {
		t.Fatal(err)
	}
	if got, _ := st.GetOrderByRef(context.Background(), old.ReferenceID); got.Status != domain.OrderPaid {
		t.Fatal("order iPaymu lama harus tetap bisa lunas")
	}
}

// Setelah gateway diganti, tagihan iPaymu yang masih pending tidak dipakai ulang; tagihan baru lewat Midtrans.
func TestSwitchGatewayDoesNotReuseOtherGatewayBill(t *testing.T) {
	svc, _, _, _, inv := setup(t)
	old := checkout(t, svc, inv, domain.PkgSignature, "")
	svc.Midtrans, svc.Active = NewFakeMidtrans("http://localhost"), GatewayMidtrans
	o := checkout(t, svc, inv, domain.PkgSignature, "")
	if o.ReferenceID == old.ReferenceID || o.Gateway != GatewayMidtrans {
		t.Fatalf("harus tagihan Midtrans baru: %+v", o)
	}
	again := checkout(t, svc, inv, domain.PkgSignature, "")
	if again.ReferenceID != o.ReferenceID {
		t.Fatal("tagihan Midtrans yang masih berlaku dipakai ulang")
	}
}

func TestActiveFallsBackToIPaymuWithoutMidtrans(t *testing.T) {
	svc, _, _, _, inv := setup(t)
	svc.Active = GatewayMidtrans // tanpa klien Midtrans
	if o := checkout(t, svc, inv, domain.PkgSignature, ""); o.Gateway != GatewayIPaymu {
		t.Fatalf("tanpa Midtrans harus iPaymu, %q", o.Gateway)
	}
}

func TestMidtransSnapFailureCancelsOrder(t *testing.T) {
	svc, mt, st, _, inv := setupMidtrans(t)
	mt.FailCreate = errors.New("401 unauthorized")
	_, err := svc.Checkout(context.Background(), CheckoutInput{InvitationID: inv.ID, Package: domain.PkgSignature})
	if !errors.Is(err, ErrGateway) {
		t.Fatalf("harus ErrGateway, dapat %v", err)
	}
	list, _ := st.ListOrdersByInvitation(context.Background(), inv.ID)
	if len(list) != 1 || list[0].Status != domain.OrderExpired {
		t.Fatalf("order dibatalkan: %+v", list)
	}
}

func TestMidtransClientSnapAndStatus(t *testing.T) {
	var snapBodyGot map[string]any
	var auth, notify string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth = r.Header.Get("Authorization")
		if r.Method == "POST" {
			notify = r.Header.Get("X-Override-Notification")
		}
		switch {
		case r.Method == "POST" && r.URL.Path == "/snap/v1/transactions":
			b, _ := io.ReadAll(r.Body)
			_ = json.Unmarshal(b, &snapBodyGot)
			w.WriteHeader(201)
			_, _ = w.Write([]byte(`{"token":"tok-1","redirect_url":"https://app.sandbox.midtrans.com/snap/v4/redirection/tok-1"}`))
		case r.URL.Path == "/v2/TDG-1/status":
			_, _ = w.Write([]byte(`{"status_code":"200","order_id":"TDG-1","transaction_id":"abc","transaction_status":"settlement","fraud_status":"accept","gross_amount":"249000.00","payment_type":"qris","settlement_time":"2026-12-22 11:00:00"}`))
		case r.URL.Path == "/v2/TDG-404/status":
			w.WriteHeader(404)
			_, _ = w.Write([]byte(`{"status_code":"404","status_message":"The requested resource is not found"}`))
		default:
			w.WriteHeader(500)
		}
	}))
	defer srv.Close()
	c := NewMidtrans("SB-Mid-server-key", false)
	c.SnapURL, c.APIURL = srv.URL, srv.URL
	res, err := c.CreateSnap(context.Background(), RedirectRequest{ReferenceID: "TDG-1", Product: "Lirasa Signature (new) dengan nama yang sangat panjang sekali melebihi batas", Amount: 249000,
		BuyerName: "Raka & Sekar", BuyerEmail: "r@contoh.id", ReturnURL: "https://lirasa/app/bayar/TDG-1", ExpiredHours: 24,
		NotifyURL: "https://lirasa/api/v1/webhooks/midtrans"})
	if err != nil || res.SessionID != "tok-1" || !strings.Contains(res.URL, "tok-1") {
		t.Fatalf("snap: %v %+v", err, res)
	}
	if notify != "https://lirasa/api/v1/webhooks/midtrans" {
		t.Fatalf("URL notifikasi per transaksi tidak dikirim: %q", notify)
	}
	if auth != "Basic "+base64.StdEncoding.EncodeToString([]byte("SB-Mid-server-key:")) {
		t.Fatalf("auth salah: %s", auth)
	}
	td := snapBodyGot["transaction_details"].(map[string]any)
	items := snapBodyGot["item_details"].([]any)
	item := items[0].(map[string]any)
	if td["order_id"] != "TDG-1" || td["gross_amount"].(float64) != 249000 || item["price"].(float64) != 249000 || len([]rune(item["name"].(string))) > 50 {
		t.Fatalf("body snap salah: %v", snapBodyGot)
	}
	if snapBodyGot["callbacks"].(map[string]any)["finish"] != "https://lirasa/app/bayar/TDG-1" {
		t.Fatal("finish URL harus halaman status")
	}
	st, err := c.Status(context.Background(), "TDG-1")
	if err != nil || !st.IsPaid() || st.GrossAmount != 249000 || st.TransactionID != "abc" || st.SettledAt.IsZero() {
		t.Fatalf("status: %v %+v", err, st)
	}
	if _, err := c.Status(context.Background(), "TDG-404"); !errors.Is(err, ErrMidtransNotFound) {
		t.Fatalf("404 harus ErrMidtransNotFound, dapat %v", err)
	}
	if _, err := c.Status(context.Background(), "lain"); err == nil {
		t.Fatal("HTTP 500 harus error")
	}
}
