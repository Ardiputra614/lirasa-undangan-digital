package httpapi

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSitemapListsPrerenderedPages(t *testing.T) {
	a, _, _ := newApp(t)
	for _, d := range []string{"tema/botanikal", "tema/pratinjau-baru", "blog/kata-kata-undangan"} {
		if err := os.MkdirAll(filepath.Join(a.Cfg.WebDist, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	w := httptest.NewRecorder()
	a.Handler().ServeHTTP(w, httptest.NewRequest("GET", "/sitemap.xml", nil))
	body := w.Body.String()
	if w.Code != 200 {
		t.Fatalf("status %d", w.Code)
	}
	for _, u := range []string{"http://x/</loc>", "http://x/kebijakan-refund</loc>", "http://x/tema/botanikal</loc>", "http://x/tema/pratinjau-baru</loc>", "http://x/blog/kata-kata-undangan</loc>"} {
		if !strings.Contains(body, u) {
			t.Fatalf("sitemap tanpa %s:\n%s", u, body)
		}
	}
	if n := strings.Count(body, "http://x/tema/botanikal</loc>"); n != 1 {
		t.Fatalf("tema dari prerender dan registry harus muncul sekali, dapat %d", n)
	}
	if strings.Contains(body, "lastmod") {
		t.Fatal("lastmod tidak boleh selalu tanggal hari ini")
	}
}
