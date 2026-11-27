package media

import (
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
	if tk.Fields["folder"] != "tandang/inv/inv1" || tk.Fields["signature"] == "" {
		t.Fatal(tk.Fields)
	}
}
