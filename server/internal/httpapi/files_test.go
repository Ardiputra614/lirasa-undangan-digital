package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

// Frontend disajikan dari fs.FS (sama seperti embed di binary): marketing, SPA /app, aset undangan.
func TestServeEmbeddedFrontend(t *testing.T) {
	a, _, _ := newApp(t)
	a.Files.Web = fstest.MapFS{
		"index.html":       {Data: []byte("<h1>beranda</h1>")},
		"harga/index.html": {Data: []byte("<h1>harga</h1>")},
		"404.html":         {Data: []byte("<h1>tidak ada</h1>")},
		"llms.txt":         {Data: []byte("tandang")},
	}
	a.Files.App = fstest.MapFS{"index.html": {Data: []byte("<div id=app>")}, "assets/app-X.js": {Data: []byte("console.log(1)")}}
	a.Files.Invite = fstest.MapFS{"manifest.json": {Data: []byte(`{"main":"main-A.js","themes":{}}`)}, "orn/sudut-emas.webp": {Data: []byte("RIFF")}}
	h := a.Handler()
	cases := []struct {
		path, want string
		code       int
	}{
		{"/", "beranda", 200},
		{"/harga", "harga", 200},
		{"/llms.txt", "tandang", 200},
		{"/app/", "id=app", 200},
		{"/app/invitations/123", "id=app", 200}, // fallback SPA
		{"/app/assets/app-X.js", "console.log", 200},
		{"/assets/invite/orn/sudut-emas.webp", "RIFF", 200},
		{"/tidak/ada/sama-sekali", "tidak ada", 404},
		{"/../../etc/passwd", "", 404},
	}
	for _, c := range cases {
		rr := httptest.NewRecorder()
		h.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, c.path, nil))
		if rr.Code != c.code && !(c.want == "" && rr.Code >= 300) {
			t.Errorf("%s: status %d, mau %d", c.path, rr.Code, c.code)
		}
		if c.want != "" && !strings.Contains(rr.Body.String(), c.want) {
			t.Errorf("%s: body %q tidak berisi %q", c.path, rr.Body.String(), c.want)
		}
	}
}
