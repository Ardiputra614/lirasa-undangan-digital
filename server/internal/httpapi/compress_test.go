package httpapi

import (
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCompressTextOnly(t *testing.T) {
	body := strings.Repeat("undangan ", 200)
	for ct, want := range map[string]string{"application/json": "gzip", "image/png": ""} {
		h := compress(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", ct)
			io.WriteString(w, body)
		}))
		r := httptest.NewRequest("GET", "/", nil)
		r.Header.Set("Accept-Encoding", "gzip")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if got := w.Header().Get("Content-Encoding"); got != want {
			t.Fatalf("%s: encoding %q, mau %q", ct, got, want)
		}
		if want == "gzip" {
			zr, err := gzip.NewReader(w.Body)
			if err != nil {
				t.Fatal(err)
			}
			if out, _ := io.ReadAll(zr); string(out) != body {
				t.Fatal("isi rusak setelah gzip")
			}
		}
	}
}

func TestClientIP(t *testing.T) {
	for _, c := range []struct{ remote, real, want string }{
		{"127.0.0.1:5", "203.0.113.7", "203.0.113.7"},     // lewat nginx
		{"[::1]:5", "2001:db8::7", "2001:db8::7"},         // nginx lewat IPv6
		{"127.0.0.1:5", "", "127.0.0.1"},                  // tanpa header
		{"127.0.0.1:5", "bukan-ip", "127.0.0.1"},          // header rusak
		{"198.51.100.9:5", "203.0.113.7", "198.51.100.9"}, // langsung dari luar: header palsu diabaikan
	} {
		r := httptest.NewRequest("GET", "/", nil)
		r.RemoteAddr = c.remote
		r.Header.Set("CF-Connecting-IP", "1.2.3.4")
		r.Header.Set("X-Forwarded-For", "1.2.3.4")
		if c.real != "" {
			r.Header.Set("X-Real-IP", c.real)
		}
		if ip := clientIP(r); ip != c.want {
			t.Errorf("%+v: dapat %s", c, ip)
		}
	}
}

func TestPreviewBotDoesNotCountAsOpen(t *testing.T) {
	for ua, bot := range map[string]bool{
		"WhatsApp/2.23.20 A": true, "facebookexternalhit/1.1": true, "TelegramBot (like TwitterBot)": true,
		// browser di dalam aplikasi tetap tamu sungguhan
		"Mozilla/5.0 (Linux; Android 13) Chrome/120 Mobile Safari/537.36 WhatsApp/2.23": false,
	} {
		if previewBot.MatchString(ua) != bot {
			t.Errorf("%q: bot harus %v", ua, bot)
		}
	}
}

// Di produksi tidak ada data contoh: halaman demo harus tetap terbuka.
func TestDemoPageWithoutSeed(t *testing.T) {
	a, _, _ := newApp(t)
	for path, want := range map[string]int{"/demo-botanikal": 200, "/demo-tidak-ada": 404} {
		w := httptest.NewRecorder()
		a.Handler().ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != want {
			t.Fatalf("%s: %d, mau %d", path, w.Code, want)
		}
	}
}
