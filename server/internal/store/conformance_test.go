package store

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"os"
	"testing"
	"time"

	"undangan-lirasa/server/db"
	"undangan-lirasa/server/internal/domain"
)

// Uji yang SAMA dijalankan ke store memori dan PostgreSQL (TANDANG_TEST_PG), agar kode
// Postgres (Neon) terbukti benar, bukan hanya ter-compile.
func TestStoreConformance(t *testing.T) {
	t.Run("memory", func(t *testing.T) { conformance(t, NewMemory(), true) })
	url := os.Getenv("TANDANG_TEST_PG")
	if url == "" {
		t.Log("TANDANG_TEST_PG kosong: uji PostgreSQL dilewati")
		return
	}
	t.Run("postgres", func(t *testing.T) {
		ms, _ := LoadMigrations(db.Migrations, "migrations")
		if _, err := Migrate(context.Background(), url, ms, slog.New(slog.NewTextHandler(io.Discard, nil))); err != nil {
			t.Fatal(err)
		}
		pg, err := OpenNeon(context.Background(), url)
		if err != nil {
			t.Fatal(err)
		}
		conformance(t, pg, false)
	})
}

func conformance(t *testing.T, s Store, mem bool) {
	ctx := context.Background()
	must := func(err error, what string) {
		t.Helper()
		if err != nil {
			t.Fatalf("%s: %v", what, err)
		}
	}
	suffix := NewID()[:8]
	if mem { // memori tidak berisi tema bawaan dari migrasi
		must(s.UpsertTheme(ctx, &domain.Theme{Slug: "mewah", Name: "Mewah", Collection: "Klasik", Tier: "signature", Layout: "mewah", Active: true,
			Palettes: []domain.Palette{{Key: "emas", Label: "Emas", Vars: map[string]string{}}}, DefaultPalette: "emas"}), "upsert tema")
	}
	// Users + kata sandi
	u := &domain.User{Email: "c-" + suffix + "@contoh.id", Name: "Uji", PasswordHash: "$2a$04$x"}
	must(s.CreateUser(ctx, u), "create user")
	must(s.SetUserPassword(ctx, u.ID, "$2a$04$baru"), "set password")
	must(s.SetEmailVerified(ctx, u.ID), "verify")
	got, err := s.FindUser(ctx, u.Email, "")
	must(err, "find user")
	if got.PasswordHash != "$2a$04$baru" || !got.EmailVerified {
		t.Fatalf("user: %+v", got)
	}
	must(s.BumpSession(ctx, u.ID), "bump sesi")
	if got, _ = s.GetUser(ctx, u.ID); got.SessionVersion != 2 { // ganti kata sandi + logout
		t.Fatalf("versi sesi: %d", got.SessionVersion)
	}
	must(s.SetUserRole(ctx, u.ID, domain.RoleAdmin), "role")
	if _, err := s.ListUsers(ctx); err != nil {
		t.Fatal(err)
	}
	// Tema
	th, err := s.GetTheme(ctx, "mewah")
	must(err, "get tema")
	th.Ornaments = map[string]string{"cover_main": "https://res.cloudinary.com/x/image/upload/a.png"}
	must(s.UpsertTheme(ctx, th), "upsert tema (palet & ornamen jsonb)")
	if _, err := s.ListThemes(ctx, true); err != nil {
		t.Fatal(err)
	}
	// Undangan (content & settings jsonb)
	inv := &domain.Invitation{UserID: u.ID, Slug: "uji-" + suffix, Theme: "mewah", Palette: "emas", Status: domain.StatusDraft, Package: domain.PkgCoba,
		Content: json.RawMessage(`{"city":"Bandung","couple":{"groom":{"short":"Raka"}}}`)}
	must(s.CreateInvitation(ctx, inv), "create undangan")
	up, err := s.UpdateInvitation(ctx, inv.ID, func(i *domain.Invitation) error {
		i.Content = json.RawMessage(`{"city":"Garut"}`)
		i.Settings.Password = "rahasia"
		return nil
	})
	must(err, "update undangan")
	g2, err := s.GetInvitationBySlug(ctx, inv.Slug)
	must(err, "by slug")
	if string(g2.Content) == "" || g2.Settings.Password != "rahasia" || up.ID != inv.ID {
		t.Fatalf("undangan: %s %+v", g2.Content, g2.Settings)
	}
	if n, err := s.CountInvitationsByTheme(ctx, "mewah"); err != nil || n < 1 {
		t.Fatalf("count tema: %d %v", n, err)
	}
	// Tamu, RSVP, ucapan, media
	gs := &domain.Guest{InvitationID: inv.ID, Name: "Pak Budi", Phone: "ZW5jcnlwdGVk", Group: "Keluarga", PaxQuota: 2, Token: "tok" + suffix}
	must(s.CreateGuest(ctx, gs), "create tamu")
	must(s.MarkGuestOpened(ctx, gs.ID), "opened")
	if _, err := s.GetGuestByToken(ctx, inv.ID, gs.Token); err != nil {
		t.Fatal(err)
	}
	if l, err := s.ListGuests(ctx, inv.ID); err != nil || len(l) != 1 || l[0].Phone != "ZW5jcnlwdGVk" {
		t.Fatalf("list tamu: %+v %v", l, err)
	}
	if s.UpdateGuest(ctx, inv.ID, &domain.Guest{ID: gs.ID, Name: "X", PaxQuota: 2}) == nil || s.DeleteGuest(ctx, inv.ID, gs.ID) == nil {
		t.Fatal("tamu yang sudah membuka tidak boleh diganti nama/dihapus")
	}
	// Setelah dibuka, nomor, grup, dan kuota tetap boleh diubah selama nama sama.
	must(s.UpdateGuest(ctx, inv.ID, &domain.Guest{ID: gs.ID, Name: "Pak Budi", Phone: "YmFydQ", Group: "Kantor", PaxQuota: 4}), "ubah isian tamu")
	if l, _ := s.ListGuests(ctx, inv.ID); l[0].Phone != "YmFydQ" || l[0].Group != "Kantor" || l[0].PaxQuota != 4 {
		t.Fatalf("isian tamu tidak tersimpan: %+v", l[0])
	}
	must(s.UpdateGuest(ctx, inv.ID, &domain.Guest{ID: gs.ID, Name: "Pak Budi", Phone: "ZW5jcnlwdGVk", Group: "Keluarga", PaxQuota: 2}), "kembalikan isian tamu")
	baru := &domain.Guest{InvitationID: inv.ID, Name: "Salah", PaxQuota: 1, Token: "new" + suffix}
	must(s.CreateGuest(ctx, baru), "tamu baru")
	must(s.UpdateGuest(ctx, inv.ID, &domain.Guest{ID: baru.ID, Name: "Benar", PaxQuota: 1}), "ubah nama")
	must(s.DeleteGuest(ctx, inv.ID, baru.ID), "hapus tamu")
	_, err = s.UpsertRSVP(ctx, &domain.RSVP{InvitationID: inv.ID, GuestID: gs.ID, Name: gs.Name, Status: domain.RSVPHadir, Pax: 2, Message: "Selamat"})
	must(err, "rsvp")
	_, err = s.UpsertRSVP(ctx, &domain.RSVP{InvitationID: inv.ID, GuestID: gs.ID, Name: gs.Name, Status: domain.RSVPTidak, Pax: 0})
	must(err, "rsvp ubah")
	if l, _ := s.ListRSVPs(ctx, inv.ID); len(l) != 1 || l[0].Status != domain.RSVPTidak {
		t.Fatalf("rsvp upsert: %+v", l)
	}
	w := &domain.Wish{InvitationID: inv.ID, Name: "Tante", Message: "Barakallah"}
	must(s.CreateWish(ctx, w), "wish")
	must(s.SetWishHidden(ctx, w.ID, true), "hide wish")
	if l, _ := s.ListWishes(ctx, inv.ID, false); len(l) != 0 {
		t.Fatal("ucapan tersembunyi masih tampil")
	}
	must(s.AddMedia(ctx, &domain.Media{InvitationID: inv.ID, PublicID: "tandang/x", Width: 10, Height: 10}), "media")
	// Order, pembayaran (payload jsonb), promo, audit
	o := &domain.Order{ReferenceID: "TDG-" + suffix, InvitationID: inv.ID, UserID: u.ID, Package: domain.PkgHemat, Kind: "new", Amount: 249000, Status: domain.OrderPending}
	must(s.CreateOrder(ctx, o), "order")
	_, err = s.UpdateOrder(ctx, o.ReferenceID, func(x *domain.Order) error { x.Status = domain.OrderPaid; return nil })
	must(err, "update order")
	om := &domain.Order{ReferenceID: "TDG-MT-" + suffix, InvitationID: inv.ID, UserID: u.ID, Package: domain.PkgHemat, Kind: "new", Amount: 249000, Status: domain.OrderPending, Gateway: "midtrans", GatewayRef: "snap-token"}
	must(s.CreateOrder(ctx, om), "order midtrans")
	if g, err := s.GetOrderByRef(ctx, om.ReferenceID); err != nil || g.Gateway != "midtrans" || g.GatewayRef != "snap-token" {
		t.Fatalf("gateway order tidak tersimpan: %+v %v", g, err)
	}
	if g, _ := s.GetOrderByRef(ctx, o.ReferenceID); !mem && g.Gateway != "ipaymu" {
		t.Fatalf("order tanpa gateway harus ipaymu di Postgres: %q", g.Gateway)
	}
	ins, err := s.InsertPaymentEvent(ctx, &domain.PaymentEvent{OrderRef: o.ReferenceID, IdempotencyKey: "k" + suffix, Payload: json.RawMessage(`{"status":"berhasil"}`)})
	must(err, "payment event")
	ins2, _ := s.InsertPaymentEvent(ctx, &domain.PaymentEvent{OrderRef: o.ReferenceID, IdempotencyKey: "k" + suffix, Payload: json.RawMessage(`{}`)})
	if !ins || ins2 {
		t.Fatalf("idempotensi payment event: %v %v", ins, ins2)
	}
	must(s.UpdatePaymentEvent(ctx, "k"+suffix, true, "ok"), "update event")
	if l, err := s.ListPaymentEvents(ctx, o.ReferenceID); err != nil || len(l) != 1 {
		t.Fatalf("list event: %v %v", l, err)
	}
	until := time.Now().Add(time.Hour)
	must(s.UpsertPromo(ctx, &domain.PromoCode{Code: "UJI" + suffix, Kind: "percent", Value: 10, Quota: domain.IntPtr(1), Active: true, ValidUntil: &until}), "promo")
	must(s.ConsumePromo(ctx, "UJI"+suffix), "consume promo")
	if s.ConsumePromo(ctx, "UJI"+suffix) == nil {
		t.Fatal("kuota promo habis harus ditolak")
	}
	must(s.AddAudit(ctx, domain.AuditLog{Actor: u.ID, Action: "uji", Target: inv.ID, Diff: `{"a":1}`}), "audit")
	if _, err := s.ListAudit(ctx, 5); err != nil {
		t.Fatal(err)
	}
	must(s.DeleteInvitationData(ctx, inv.ID), "hapus data undangan")
}
