package media

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"
)

// Contoh resmi dokumentasi Cloudinary: eager=w_400,h_300,c_pad|w_260,h_200,c_crop&public_id=sample_image&timestamp=1315060510 + abcd
func TestSignParamsDocExample(t *testing.T) {
	got := SignParams(map[string]string{"eager": "w_400,h_300,c_pad|w_260,h_200,c_crop", "public_id": "sample_image", "timestamp": "1315060510"}, "abcd")
	if got != "bfd09f95f331f558cbd1320e67aa8d488770583e" {
		t.Fatalf("signature: %s", got)
	}
}

func TestTicketNeverLeaksSecret(t *testing.T) {
	c := &Cloudinary{CloudName: "demo", APIKey: "k", APISecret: "RAHASIA", UploadPreset: "p", Now: func() time.Time { return time.Unix(1, 0) }}
	tk := c.Sign("inv1")
	for k, v := range tk.Fields {
		if v == "RAHASIA" || k == "api_secret" {
			t.Fatal("secret bocor ke browser")
		}
	}
	if tk.Fields["folder"] != "lirasa/inv/inv1" || tk.Fields["signature"] == "" {
		t.Fatal(tk.Fields)
	}
}

func TestRenameSigned(t *testing.T) {
	var got url.Values
	var path string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path = r.URL.Path
		_ = r.ParseForm()
		got = r.PostForm
		if r.PostForm.Get("from_public_id") == "hilang" {
			w.WriteHeader(404)
		}
	}))
	defer srv.Close()
	c := &Cloudinary{CloudName: "demo", APIKey: "k", APISecret: "s", HTTP: srv.Client(), API: srv.URL, Now: func() time.Time { return time.Unix(10, 0) }}
	if err := c.Rename(context.Background(), "tandang/inv/i/a", "lirasa/inv/i/a"); err != nil {
		t.Fatal(err)
	}
	want := SignParams(map[string]string{"from_public_id": "tandang/inv/i/a", "to_public_id": "lirasa/inv/i/a", "invalidate": "true", "timestamp": "10"}, "s")
	if path != "/v1_1/demo/image/rename" || got.Get("signature") != want || got.Get("api_key") != "k" || got.Get("api_secret") != "" {
		t.Fatal(path, got)
	}
	if err := c.Rename(context.Background(), "hilang", "x"); !errors.Is(err, ErrNotFound) {
		t.Fatal(err)
	}
}
