package agentreport

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"undangan-lirasa/server/internal/domain"
	"undangan-lirasa/server/internal/store"
)

func TestBuildAndSend(t *testing.T) {
	ctx := context.Background()
	day := time.Date(2026, 12, 13, 10, 0, 0, 0, WIB)
	st := store.NewMemory()
	st.Now = func() time.Time { return day }
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(st.CreateUser(ctx, &domain.User{Name: "Rahasia Budi", Email: "budi@contoh.test", Phone: "08123", Role: "customer"}))
	paidAt := day.Add(time.Hour)
	must(st.CreateInvitation(ctx, &domain.Invitation{Slug: "budi-ani", Theme: "kawung", Status: domain.StatusActive, Package: domain.PkgSignature, FirstPaidAt: &paidAt, CreatedAt: day}))
	must(st.CreateInvitation(ctx, &domain.Invitation{Slug: "lama", Theme: "melati", Status: domain.StatusDraft, CreatedAt: day.AddDate(0, 0, -3)}))
	must(st.CreateOrder(ctx, &domain.Order{ReferenceID: "R1", Package: domain.PkgSignature, Kind: "new", Amount: 199000, Discount: 50000, Status: domain.OrderPaid, PaidAt: &paidAt}))
	must(st.CreateOrder(ctx, &domain.Order{ReferenceID: "R2", Package: domain.PkgHemat, Kind: "new", Amount: 49000, Status: domain.OrderPending}))

	p, err := Build(ctx, st, day, day)
	must(err)
	raw, _ := json.Marshal(p)
	for _, bad := range []string{"Rahasia", "budi@", "08123", "budi-ani", "R1"} {
		if strings.Contains(string(raw), bad) {
			t.Fatalf("laporan memuat data pribadi %q: %s", bad, raw)
		}
	}
	data := p["data"].(map[string]any)
	orders := data["orders"].(map[string]any)
	if orders["paid"] != (money{1, 199000}) || orders["discount"] != 50000 {
		t.Fatalf("order lunas salah: %v", orders)
	}
	if c := orders["created_by_status"].(map[string]int); c["paid"] != 1 || c["pending"] != 1 {
		t.Fatalf("order per status salah: %v", c)
	}
	inv := data["invitations"].(map[string]any)
	if inv["created"] != 1 || inv["published"] != 1 || inv["created_by_theme"].(map[string]int)["kawung"] != 1 {
		t.Fatalf("undangan salah: %v", inv)
	}
	if data["users"].(map[string]any)["new"] != 1 || p["date"] != "2026-12-13" {
		t.Fatalf("pengguna/tanggal salah: %v", p)
	}

	var got []map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		mac := hmac.New(sha256.New, []byte("arvr_uji"))
		mac.Write([]byte(r.Header.Get("X-Arve-Timestamp") + "." + string(body)))
		if r.Header.Get("Authorization") != "Bearer arvr_uji" || r.Header.Get("X-Arve-Signature") != "sha256="+hex.EncodeToString(mac.Sum(nil)) {
			w.WriteHeader(401)
			return
		}
		var m map[string]any
		_ = json.Unmarshal(body, &m)
		got = append(got, m)
		w.WriteHeader(202)
	}))
	defer srv.Close()

	now := day.AddDate(0, 0, 1)
	off := &Sender{Store: st, Now: func() time.Time { return now }}
	if err := off.Run(ctx); err != nil || len(got) != 0 {
		t.Fatalf("tanpa konfigurasi harus diam: %v", err)
	}
	if (Config{URL: "http://contoh.test/x", Token: "t"}).Valid() == nil {
		t.Fatal("http ke host luar harus ditolak")
	}
	s := &Sender{Store: st, Config: Config{URL: srv.URL + "/api/v1/reports/ingest", Token: "arvr_uji"}, Now: func() time.Time { return now }}
	must(s.Run(ctx))
	if len(got) != 2 || got[0]["date"] != "2026-12-12" || got[1]["date"] != "2026-12-13" {
		t.Fatalf("harus kirim lusa dan kemarin: %v", got)
	}
	must(s.Run(ctx))
	if len(got) != 2 {
		t.Fatal("hari yang sama tidak boleh dikirim ulang")
	}
	bad := &Sender{Store: st, Config: Config{URL: srv.URL, Token: "salah"}, Now: func() time.Time { return now }}
	if err := bad.Run(ctx); err == nil || !strings.Contains(err.Error(), "401") {
		t.Fatalf("token salah harus galat 401: %v", err)
	}
}
