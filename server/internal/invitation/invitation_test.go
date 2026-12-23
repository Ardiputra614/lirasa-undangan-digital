package invitation

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"undangan-lirasa/server/internal/domain"
	"undangan-lirasa/server/internal/ratelimit"
	"undangan-lirasa/server/internal/store"
	"undangan-lirasa/server/internal/themes"
)

type noCaptcha struct{ ok bool }

func (n noCaptcha) Verify(context.Context, string, string) bool { return n.ok }

func svc() (*Service, *store.Memory) {
	st := store.NewMemory()
	for _, t := range themes.Defaults {
		t := t
		_ = st.UpsertTheme(context.Background(), &t)
	}
	return &Service{Store: st, Limiter: ratelimit.NewMemory(), Captcha: noCaptcha{true}, PhoneKey: make([]byte, 32), Now: time.Now}, st
}

func TestStatusMachine(t *testing.T) {
	ok := [][3]string{
		{"draft", "checkout", "pending_payment"},
		{"pending_payment", "payment_verified", "active"},
		{"pending_payment", "bill_expired", "draft"},
		{"active", "upgrade_paid", "active"},
		{"active", "term_ended", "expired"},
		{"expired", "extend_paid", "active"},
		{"expired", "purge", "archived"},
	}
	for _, c := range ok {
		got, err := domain.Next(domain.Status(c[0]), domain.Trigger(c[1]))
		if err != nil || string(got) != c[2] {
			t.Fatalf("%v: %s %v", c, got, err)
		}
	}
	bad := [][2]string{{"draft", "payment_verified"}, {"draft", "upgrade_paid"}, {"expired", "payment_verified"}, {"archived", "extend_paid"}, {"active", "bill_expired"}}
	for _, c := range bad {
		if _, err := domain.Next(domain.Status(c[0]), domain.Trigger(c[1])); !errors.Is(err, domain.ErrInvalidTransition) {
			t.Fatalf("%v harus ditolak", c)
		}
	}
}

func TestCreateFromThemeWithoutLogin(t *testing.T) {
	s, _ := svc()
	inv, err := s.CreateFromTheme(context.Background(), "botanikal", "")
	if err != nil || inv.Status != domain.StatusDraft || inv.UserID != "" || !inv.IsPreview() {
		t.Fatalf("%v %+v", err, inv)
	}
	if _, err := s.CreateFromTheme(context.Background(), "bunga-emas", ""); !errors.Is(err, ErrUnknownTheme) {
		t.Fatal("tema asing harus ditolak")
	}
	if Slugify("Raka & Sekar — Bandung!") != "raka-sekar-bandung" {
		t.Fatal(Slugify("Raka & Sekar — Bandung!"))
	}
}

func TestImportCSVSemicolonAndHeader(t *testing.T) {
	s, st := svc()
	inv, _ := s.CreateFromTheme(context.Background(), "botanikal", "")
	csv := "\ufeffNama;Nomor WA;Grup;Kuota\nBapak Andi Pratama & Keluarga;0812-1111-2222;Keluarga;4\n;;;\nDimas;;Teman;\n;0813;;\n"
	res, err := s.ImportCSV(context.Background(), inv, strings.NewReader(csv))
	if err != nil || res.Added != 2 || len(res.Skipped) != 1 {
		t.Fatalf("%v %+v", err, res)
	}
	gs, _ := st.ListGuests(context.Background(), inv.ID)
	tokens := map[string]bool{}
	for _, g := range gs {
		if tokens[g.Token] || len(g.Token) != 10 {
			t.Fatal("token harus unik 10 karakter")
		}
		tokens[g.Token] = true
		if g.Name == "Bapak Andi Pratama & Keluarga" {
			if g.PaxQuota != 4 || strings.Contains(g.Phone, "0812") || s.DecryptPhone(g.Phone) != "6281211112222" {
				t.Fatalf("kuota/enkripsi nomor salah: %+v", g)
			}
		}
	}
}

func TestRSVPQuotaAndEdit(t *testing.T) {
	s, st := svc()
	ctx := context.Background()
	inv, _ := s.CreateFromTheme(ctx, "botanikal", "")
	g, _ := s.AddGuest(ctx, inv, "Bapak Andi", "", "", 2)

	if _, err := s.SubmitRSVP(ctx, inv.Slug, RSVPInput{Token: g.Token, Status: "hadir", Pax: 3, IP: "1.1.1.1"}); !errors.Is(err, domain.ErrPaxQuota) {
		t.Fatalf("melebihi kuota harus ditolak: %v", err)
	}
	if _, err := s.SubmitRSVP(ctx, inv.Slug, RSVPInput{Token: g.Token, Status: "hadir", Pax: 2, IP: "1.1.1.1", Message: "Selamat ya"}); err != nil {
		t.Fatal(err)
	}
	r, err := s.SubmitRSVP(ctx, inv.Slug, RSVPInput{Token: g.Token, Status: "tidak", Pax: 2, IP: "1.1.1.1"})
	if err != nil || r.Pax != 0 || r.Name != "Bapak Andi" {
		t.Fatalf("ubah jawaban: %v %+v", err, r)
	}
	rs, _ := st.ListRSVPs(ctx, inv.ID)
	if len(rs) != 1 || rs[0].Status != domain.RSVPTidak {
		t.Fatalf("tamu personal hanya punya 1 jawaban: %+v", rs)
	}
	ws, _ := st.ListWishes(ctx, inv.ID, false)
	if len(ws) != 1 {
		t.Fatal("ucapan dari RSVP harus tercatat")
	}
	if _, err := s.SubmitRSVP(ctx, inv.Slug, RSVPInput{Name: "Umum", Status: "datang", IP: "1.1.1.2"}); !errors.Is(err, domain.ErrRSVPStatus) {
		t.Fatal("status asing harus ditolak")
	}
	if _, err := s.SubmitRSVP(ctx, inv.Slug, RSVPInput{Token: "palsu", Status: "hadir", IP: "1.1.1.3"}); err == nil {
		t.Fatal("token palsu harus ditolak")
	}
}

func TestRSVPRateLimitCaptchaAndExpired(t *testing.T) {
	s, st := svc()
	ctx := context.Background()
	inv, _ := s.CreateFromTheme(ctx, "botanikal", "")
	for i := 0; i < 10; i++ {
		if _, err := s.SubmitRSVP(ctx, inv.Slug, RSVPInput{Name: "Spam", Status: "hadir", Pax: 1, IP: "9.9.9.9"}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.SubmitRSVP(ctx, inv.Slug, RSVPInput{Name: "Spam", Status: "hadir", Pax: 1, IP: "9.9.9.9"}); !errors.Is(err, ErrRateLimited) {
		t.Fatal("IP yang sama harus kena rate limit")
	}
	s.Captcha = noCaptcha{false}
	if _, err := s.SubmitRSVP(ctx, inv.Slug, RSVPInput{Name: "Bot", Status: "hadir", Pax: 1, IP: "8.8.8.8"}); !errors.Is(err, ErrCaptcha) {
		t.Fatal("Turnstile gagal harus ditolak")
	}
	s.Captcha = noCaptcha{true}
	_, _ = st.UpdateInvitation(ctx, inv.ID, func(i *domain.Invitation) error { i.Status = domain.StatusExpired; return nil })
	if _, err := s.SubmitRSVP(ctx, inv.Slug, RSVPInput{Name: "Telat", Status: "hadir", Pax: 1, IP: "7.7.7.7"}); !errors.Is(err, ErrNotOpen) {
		t.Fatal("undangan expired tidak menerima RSVP")
	}
}

func TestWishProfanityHidden(t *testing.T) {
	s, st := svc()
	ctx := context.Background()
	inv, _ := s.CreateFromTheme(ctx, "botanikal", "")
	_, _ = s.SubmitWish(ctx, inv.Slug, "Iseng", "", "dasar goblok", "", "1.2.3.4")
	_, _ = s.SubmitWish(ctx, inv.Slug, "Tante Rini", "", "Barakallahu lakuma", "", "1.2.3.5")
	vis, _ := st.ListWishes(ctx, inv.ID, false)
	all, _ := st.ListWishes(ctx, inv.ID, true)
	if len(vis) != 1 || len(all) != 2 {
		t.Fatalf("kata kasar harus disembunyikan: %d/%d", len(vis), len(all))
	}
}

func TestPackageLimits(t *testing.T) {
	// Draft bawaan (akad + resepsi, 2 rekening, 3 foto) harus muat di semua paket berbayar.
	for _, p := range []domain.Package{domain.PkgHemat, domain.PkgEsensial, domain.PkgSignature} {
		if _, err := ValidateContent(SampleContent(), p); err != nil {
			t.Fatalf("%s: %v", p, err)
		}
	}
	many := []byte(`{"gifts":[{},{},{},{}]}`)
	if _, err := ValidateContent(many, domain.PkgHemat); !errors.Is(err, ErrFeature) {
		t.Fatalf("4 rekening harus ditolak: %v", err)
	}
}

func TestFormatTanggal(t *testing.T) {
	tm, _ := time.Parse(time.RFC3339, "2027-02-13T08:00:00+07:00")
	if FormatTanggal(tm) != "Sabtu, 13 Februari 2027" || FormatJam(tm, "WIB") != "08.00 WIB" {
		t.Fatal(FormatTanggal(tm), FormatJam(tm, "WIB"))
	}
}

func TestWAMessage(t *testing.T) {
	m := WAMessage("", "Bapak Andi", "https://tandang.id/raka-sekar?to=abc", "Raka & Sekar")
	if !strings.Contains(m, "Bapak Andi") || !strings.Contains(m, "?to=abc") || strings.Contains(m, "{") {
		t.Fatal(m)
	}
}

func TestMapsLinkOnlyHTTPS(t *testing.T) {
	for link, ok := range map[string]bool{
		"": true, "https://maps.app.goo.gl/abc": true, "http://maps.google.com": false, "javascript:alert(1)": false,
		"JavaScript:alert(1)": false, "data:text/html,x": false, "//contoh.id": false, "https://": false,
	} {
		raw, _ := json.Marshal(Content{Events: []Event{{Name: "Akad", Start: "2027-02-13T08:00:00+07:00", MapsURL: link}}})
		if _, err := ValidateContent(raw, domain.PkgCoba); (err == nil) != ok {
			t.Errorf("%q: %v", link, err)
		}
		c := Content{Events: []Event{{MapsURL: link}}}
		if c.DropUnsafeLinks(); (c.Events[0].MapsURL == link) != ok {
			t.Errorf("%q masih tampil di halaman publik", link)
		}
	}
}
