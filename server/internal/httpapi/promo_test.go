package httpapi

import (
	"context"
	"strings"
	"testing"

	"undangan-lirasa/server/internal/domain"
)

func TestAdminPromoCRUDAndCheck(t *testing.T) {
	a, st, _ := newApp(t)
	adm := a.as(t, st, "admin@tandang.id", domain.RoleAdmin)
	sup := a.as(t, st, "owner@tandang.id", domain.RoleSuperadmin)
	anon := &client{h: a.Handler()}
	body := `{"code":"nikah10","kind":"percent","value":10,"max_discount":20000,"quota":5,"packages":["signature"],"active":true}`

	if w := adm.do("POST", "/api/v1/admin/promos", body); w.Code != 403 {
		t.Fatalf("admin biasa tidak boleh membuat promo: %d", w.Code)
	}
	if w := sup.do("POST", "/api/v1/admin/promos", body); w.Code != 201 {
		t.Fatalf("buat promo: %d %s", w.Code, w.Body)
	}
	if w := sup.do("POST", "/api/v1/admin/promos", body); w.Code != 409 {
		t.Fatalf("kode ganda harus 409: %d", w.Code)
	}
	if w := sup.do("POST", "/api/v1/admin/promos", `{"code":"X1","kind":"percent","value":10,"active":true}`); w.Code != 422 {
		t.Fatalf("kode terlalu pendek harus 422: %d", w.Code)
	}
	if w := sup.do("POST", "/api/v1/admin/promos", `{"code":"LEBIH","kind":"percent","value":150,"active":true}`); w.Code != 422 {
		t.Fatalf("persen > 100 harus 422: %d", w.Code)
	}
	if w := adm.do("GET", "/api/v1/admin/promos", ""); w.Code != 200 || !strings.Contains(w.Body.String(), `"NIKAH10"`) {
		t.Fatalf("daftar promo: %d %s", w.Code, w.Body)
	}

	// Signature 249.000: 10% = 24.900, dibatasi 20.000.
	if w := anon.do("POST", "/api/v1/promo/check", `{"code":"nikah10","package":"signature"}`); w.Code != 200 || !strings.Contains(w.Body.String(), `"discount":20000`) {
		t.Fatalf("cek promo: %d %s", w.Code, w.Body)
	}
	if w := anon.do("POST", "/api/v1/promo/check", `{"code":"nikah10","package":"hemat"}`); w.Code != 422 {
		t.Fatalf("paket lain harus ditolak: %d %s", w.Code, w.Body)
	}

	if w := sup.do("PUT", "/api/v1/admin/promos/NIKAH10", `{"kind":"percent","value":10,"quota":5,"active":false}`); w.Code != 200 {
		t.Fatalf("nonaktifkan: %d %s", w.Code, w.Body)
	}
	if w := anon.do("POST", "/api/v1/promo/check", `{"code":"NIKAH10","package":"signature"}`); w.Code != 422 || !strings.Contains(w.Body.String(), "tidak aktif") {
		t.Fatalf("promo nonaktif harus ditolak: %d %s", w.Code, w.Body)
	}
	for i := 0; i < 3; i++ {
		_ = st.ConsumePromo(context.Background(), "NIKAH10")
	}
	if w := sup.do("PUT", "/api/v1/admin/promos/NIKAH10", `{"kind":"percent","value":10,"quota":2,"active":true}`); w.Code != 422 {
		t.Fatalf("kuota di bawah pemakaian harus 422: %d %s", w.Code, w.Body)
	}
}
