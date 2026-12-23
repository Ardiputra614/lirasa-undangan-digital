package httpapi

import (
	"context"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"undangan-lirasa/server/internal/domain"
)

func TestKontakDariPengaturanSitus(t *testing.T) {
	a, _, _ := newApp(t)
	dir := filepath.Join(a.Cfg.WebDist, "kontak")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte("<h1>Kontak</h1>"+kontakPenanda), 0o644); err != nil {
		t.Fatal(err)
	}
	get := func() string {
		w := httptest.NewRecorder()
		a.Handler().ServeHTTP(w, httptest.NewRequest("GET", "/kontak", nil))
		if w.Code != 200 {
			t.Fatalf("status %d", w.Code)
		}
		return w.Body.String()
	}
	set := func(st domain.SiteSettings) {
		if err := a.Store.UpdateSiteSettings(context.Background(), &st); err != nil {
			t.Fatal(err)
		}
	}

	set(domain.SiteSettings{})
	if body := get(); !strings.Contains(body, kontakPenanda) {
		t.Fatalf("tanpa kontak, halaman harus apa adanya: %s", body)
	}

	set(domain.SiteSettings{ContactEmail: "halo@contoh.id", ContactPhone: "0812-3456-7890", ContactAddress: "Jl. <b> No. 1"})
	body := get()
	for _, s := range []string{`href="mailto:halo@contoh.id"`, `href="https://wa.me/6281234567890"`, "Jl. &lt;b&gt; No. 1"} {
		if !strings.Contains(body, s) {
			t.Fatalf("halaman kontak tanpa %s:\n%s", s, body)
		}
	}
	if strings.Contains(body, "sedang disiapkan") {
		t.Fatal("penanda masih tampil")
	}
}
