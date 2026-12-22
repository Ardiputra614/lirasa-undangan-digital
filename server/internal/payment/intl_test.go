package payment

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"undangan-lirasa/server/internal/domain"
)

func TestDefaultGatewayPrefersTripayWithFallback(t *testing.T) {
	svc, _, _, _, _ := setup(t)
	if svc.ActiveGateway() != GatewayIPaymu {
		t.Fatal("tanpa kunci Tripay/Midtrans harus tetap iPaymu (deploy lama tidak rusak)")
	}
	svc.Midtrans = NewFakeMidtrans("http://localhost")
	if svc.ActiveGateway() != GatewayMidtrans {
		t.Fatal("tanpa Tripay, jatuh ke Midtrans")
	}
	svc.Tripay = NewFakeTripay("http://localhost")
	if svc.ActiveGateway() != GatewayTripay {
		t.Fatal("PAYMENT_GATEWAY kosong dan Tripay siap: harus Tripay")
	}
	svc.Active = GatewayIPaymu
	if svc.ActiveGateway() != GatewayIPaymu {
		t.Fatal("PAYMENT_GATEWAY=ipaymu harus dihormati")
	}
	svc.Active = GatewayMidtrans
	if svc.ActiveGateway() != GatewayMidtrans {
		t.Fatal("PAYMENT_GATEWAY=midtrans harus dihormati")
	}
}

func TestCardIntlUsesMidtransCardOnly(t *testing.T) {
	svc, _, st, _, inv := setup(t)
	tp := NewFakeTripay("http://localhost")
	svc.Tripay = tp
	ctx := context.Background()
	in := CheckoutInput{InvitationID: inv.ID, Package: domain.PkgSignature, International: true}
	if _, err := svc.Checkout(ctx, in); !errors.Is(err, ErrCardIntlUnavailable) {
		t.Fatalf("tanpa Midtrans harus ErrCardIntlUnavailable, dapat %v", err)
	}
	mt := NewFakeMidtrans("http://localhost")
	svc.Midtrans = mt

	dom := checkout(t, svc, inv, domain.PkgSignature, "")
	if dom.Gateway != GatewayTripay {
		t.Fatalf("pembeli dalam negeri harus lewat Tripay, dapat %s", dom.Gateway)
	}
	o, err := svc.Checkout(ctx, in)
	if err != nil {
		t.Fatal(err)
	}
	if o.Gateway != GatewayMidtransCard || o.ReferenceID == dom.ReferenceID || !mt.CardOnly(o.ReferenceID) {
		t.Fatalf("tagihan luar negeri harus Snap khusus kartu dan tidak memakai ulang tagihan Tripay: %+v", o)
	}
	again, err := svc.Checkout(ctx, in)
	if err != nil || again.ReferenceID != o.ReferenceID {
		t.Fatal("tagihan kartu yang masih berlaku harus dipakai ulang")
	}
	if d2 := checkout(t, svc, inv, domain.PkgSignature, ""); d2.ReferenceID != dom.ReferenceID {
		t.Fatal("tagihan dalam negeri tidak boleh tertukar dengan tagihan kartu")
	}

	// Lunas tetap lewat jalur Midtrans: signature + GET Status + nominal sama persis.
	n := mt.SetStatus(o.ReferenceID, "capture", "accept")
	raw, _ := json.Marshal(n)
	if _, err := svc.HandleMidtransNotification(ctx, raw); err != nil {
		t.Fatal(err)
	}
	got, _ := st.GetOrderByRef(ctx, o.ReferenceID)
	if got.Status != domain.OrderPaid {
		t.Fatalf("kartu capture+accept harus lunas, status %s", got.Status)
	}
}

func TestSnapCardOnlyBody(t *testing.T) {
	b, _ := json.Marshal(buildSnap(RedirectRequest{ReferenceID: "TDG-1", Amount: 99000, CardOnly: true}))
	var m struct {
		EnabledPayments []string `json:"enabled_payments"`
		CreditCard      struct {
			Secure bool `json:"secure"`
		} `json:"credit_card"`
	}
	_ = json.Unmarshal(b, &m)
	if len(m.EnabledPayments) != 1 || m.EnabledPayments[0] != "credit_card" || !m.CreditCard.Secure {
		t.Fatalf("snap kartu harus credit_card saja dengan 3DS: %s", b)
	}
	b, _ = json.Marshal(buildSnap(RedirectRequest{ReferenceID: "TDG-1", Amount: 99000}))
	if strings.Contains(string(b), "enabled_payments") || strings.Contains(string(b), "credit_card") {
		t.Fatalf("snap biasa tidak boleh membatasi metode: %s", b)
	}
}
