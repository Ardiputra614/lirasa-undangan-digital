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

func TestClientIPIgnoresSpoofedHeader(t *testing.T) {
	r := httptest.NewRequest("GET", "/", nil)
	r.RemoteAddr = "10.0.0.1:5"
	r.Header.Set("CF-Connecting-IP", "1.2.3.4")
	trustCF = false
	if ip := clientIP(r); ip != "10.0.0.1" {
		t.Fatal("header palsu dipercaya:", ip)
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
