package domain

import (
	"errors"
	"testing"
	"time"
)

func TestPromoDiscountRules(t *testing.T) {
	now := time.Date(2026, 12, 13, 10, 0, 0, 0, time.UTC)
	before, after := now.Add(-time.Hour), now.Add(time.Hour)
	cases := []struct {
		name  string
		p     PromoCode
		price int
		pkg   Package
		want  int
		bad   bool
	}{
		{"persen", PromoCode{Kind: "percent", Value: 10, Active: true}, 249000, PkgSignature, 24900, false},
		{"persen dibatasi maks", PromoCode{Kind: "percent", Value: 50, MaxDiscount: IntPtr(30000), Active: true}, 249000, PkgSignature, 30000, false},
		{"nominal tidak melebihi harga", PromoCode{Kind: "nominal", Value: 100000, Active: true}, 75000, PkgHemat, 75000, false},
		{"kuota tanpa batas", PromoCode{Kind: "nominal", Value: 5000, Used: 999, Active: true}, 75000, PkgHemat, 5000, false},
		{"nonaktif", PromoCode{Kind: "nominal", Value: 5000}, 75000, PkgHemat, 0, true},
		{"belum mulai", PromoCode{Kind: "nominal", Value: 5000, Active: true, ValidFrom: &after}, 75000, PkgHemat, 0, true},
		{"sudah berakhir", PromoCode{Kind: "nominal", Value: 5000, Active: true, ValidUntil: &before}, 75000, PkgHemat, 0, true},
		{"kuota habis", PromoCode{Kind: "nominal", Value: 5000, Active: true, Quota: IntPtr(3), Used: 3}, 75000, PkgHemat, 0, true},
		{"paket tidak cocok", PromoCode{Kind: "nominal", Value: 5000, Active: true, Packages: []Package{PkgSignature}}, 75000, PkgHemat, 0, true},
		{"di bawah minimal", PromoCode{Kind: "nominal", Value: 5000, Active: true, MinAmount: 100000}, 75000, PkgHemat, 0, true},
		{"dalam rentang waktu", PromoCode{Kind: "nominal", Value: 5000, Active: true, ValidFrom: &before, ValidUntil: &after}, 75000, PkgHemat, 5000, false},
	}
	for _, c := range cases {
		got, err := c.p.Discount(c.price, c.pkg, now)
		if c.bad {
			if !errors.Is(err, ErrPromoInvalid) {
				t.Errorf("%s: harus ditolak, dapat %d %v", c.name, got, err)
			}
			continue
		}
		if err != nil || got != c.want {
			t.Errorf("%s: mau %d, dapat %d %v", c.name, c.want, got, err)
		}
	}
}
