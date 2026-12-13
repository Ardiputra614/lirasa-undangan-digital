package app

import (
	"context"
	"encoding/json"
	"undangan-lirasa/server/internal/auth"

	"golang.org/x/crypto/bcrypt"
	"time"

	"undangan-lirasa/server/internal/domain"
	"undangan-lirasa/server/internal/httpapi"
	"undangan-lirasa/server/internal/invitation"
	"undangan-lirasa/server/internal/themes"
)

// seed mengisi data contoh untuk dev lokal (SEED=0 untuk mematikan). Semua nama & nomor fiktif.
func seed(ctx context.Context, a *httpapi.App) {
	st := a.Store
	for _, t := range themes.Defaults {
		t := t
		_ = st.UpsertTheme(ctx, &t)
	}
	// Akun contoh (HANYA mode dev, store memori; lihat main.go). Kata sandi semua: 123456
	// bcrypt langsung: HashPassword menolak sandi di bawah 8 karakter, aturan itu tetap berlaku untuk pendaftar.
	h, err := bcrypt.GenerateFromPassword([]byte("123456"), auth.BcryptCost)
	if err != nil {
		panic(err)
	}
	pw := string(h)
	super := &domain.User{Email: "super@lirasa.test", Name: "Super", Role: domain.RoleSuperadmin}
	super.PasswordHash, super.EmailVerified = pw, true
	_ = st.CreateUser(ctx, super)
	admin := &domain.User{Email: "admin@lirasa.test", Name: "Admin", Role: domain.RoleAdmin}
	admin.PasswordHash, admin.EmailVerified = pw, true
	_ = st.CreateUser(ctx, admin)
	owner := &domain.User{Email: "client@lirasa.test", Name: "Client", Phone: "6281234567890"}
	owner.PasswordHash, owner.EmailVerified = pw, true
	_ = st.CreateUser(ctx, owner)
	other := &domain.User{Email: "dimas@contoh.id", Name: "Dimas"}
	other.PasswordHash, other.EmailVerified = pw, true
	_ = st.CreateUser(ctx, other)

	now := time.Now()
	paid := now.Add(-72 * time.Hour)
	mk := func(slug, theme, uid string, pkg domain.Package, status domain.Status, mut func(c *invitation.Content)) *domain.Invitation {
		var c invitation.Content
		_ = json.Unmarshal(invitation.SampleContent(), &c)
		if mut != nil {
			mut(&c)
		}
		raw, _ := json.Marshal(c)
		t, _ := st.GetTheme(ctx, theme)
		inv := &domain.Invitation{Slug: slug, Theme: theme, UserID: uid, Palette: t.DefaultPalette, Status: status, Package: pkg, Content: raw,
			Settings: domain.Settings{ShowBranding: pkg == domain.PkgEsensial, WATemplate: invitation.DefaultWATemplate}}
		if status == domain.StatusActive || status == domain.StatusExpired {
			inv.FirstPaidAt = &paid
			inv.ExpiresAt = domain.ExpiresAt(pkg, paid, inv.Content)
		}
		_ = st.CreateInvitation(ctx, inv)
		return inv
	}

	main := mk("raka-sekar", "kawung-emas", owner.ID, domain.PkgSignature, domain.StatusActive, nil)
	for _, t := range themes.Defaults {
		if _, err := st.GetInvitationBySlug(ctx, "demo-"+t.Slug); err != nil {
			mk("demo-"+t.Slug, t.Slug, admin.ID, domain.PkgSignature, domain.StatusActive, nil)
		}
	}
	mk("dimas-laras", "botanikal", other.ID, domain.PkgEsensial, domain.StatusActive, func(c *invitation.Content) {
		c.Couple.Groom = invitation.Person{Name: "Dimas Prakoso", Short: "Dimas", Parents: "Putra Bapak Joko & Ibu Sri"}
		c.Couple.Bride = invitation.Person{Name: "Laras Kinanti", Short: "Laras", Parents: "Putri Bapak Agus & Ibu Rina"}
		c.Events = c.Events[1:]
		c.Gifts = c.Gifts[:1]
	})
	exp := mk("budi-ani", "mewah", other.ID, domain.PkgEsensial, domain.StatusExpired, func(c *invitation.Content) {
		c.Couple.Groom.Short, c.Couple.Bride.Short = "Budi", "Ani"
	})
	_ = exp
	mk("draft-a1b2c3", "botanikal", owner.ID, domain.PkgCoba, domain.StatusDraft, nil)

	guests := []struct {
		name, phone, group string
		q                  int
	}{
		{"Bapak Andi Pratama & Keluarga", "081211112222", "Keluarga", 4},
		{"Ibu Ratna Wijaya", "081322223333", "Keluarga", 2},
		{"Dimas & Laras", "081533334444", "Teman kuliah", 2},
		{"Tante Rini", "", "Keluarga", 1},
		{"Pak Haryo (Kantor)", "081944445555", "Kantor", 2},
		{"Nadia Putri", "087755556666", "Teman kuliah", 2},
		{"Keluarga Bapak Surya", "081266667777", "Tetangga", 5},
		{"Gilang Ramadhan", "", "Kantor", 1},
	}
	var gs []*domain.Guest
	for _, g := range guests {
		x, _ := a.Inv.AddGuest(ctx, main, g.name, g.phone, g.group, g.q)
		gs = append(gs, x)
	}
	rs := []struct {
		i   int
		st  domain.RSVPStatus
		pax int
		msg string
	}{
		{0, domain.RSVPHadir, 4, ""},
		{1, domain.RSVPHadir, 2, "Selamat menempuh hidup baru, Raka dan Sekar."},
		{2, domain.RSVPHadir, 2, "Selamat, Raka dan Sekar. Semoga rumah kalian selalu ramai tawa."},
		{3, domain.RSVPRagu, 1, "Barakallahu lakuma wa baraka alaikuma. Sampai jumpa di Bandung."},
		{4, domain.RSVPTidak, 0, "Mohon maaf belum bisa hadir. Doa terbaik dari kami sekantor."},
	}
	for _, r := range rs {
		_, _ = st.UpsertRSVP(ctx, &domain.RSVP{InvitationID: main.ID, GuestID: gs[r.i].ID, Name: gs[r.i].Name, Status: r.st, Pax: r.pax, Message: r.msg})
		_ = st.MarkGuestOpened(ctx, gs[r.i].ID)
		if r.msg != "" {
			_ = st.CreateWish(ctx, &domain.Wish{InvitationID: main.ID, GuestID: gs[r.i].ID, Name: gs[r.i].Name, Message: r.msg})
		}
	}
	_ = st.MarkGuestOpened(ctx, gs[5].ID)
	_ = st.CreateWish(ctx, &domain.Wish{InvitationID: main.ID, Name: "Akun iseng", Message: "promo pinjaman cepat cair klik link", Hidden: true})
	for _, slug := range []string{"demo-botanikal", "demo-mewah", "demo-kawung-emas"} {
		inv, _ := st.GetInvitationBySlug(ctx, slug)
		_ = st.CreateWish(ctx, &domain.Wish{InvitationID: inv.ID, Name: "Tante Rini", Message: "Barakallahu lakuma wa baraka alaikuma. Sampai jumpa di Bandung."})
		_ = st.CreateWish(ctx, &domain.Wish{InvitationID: inv.ID, Name: "Dimas & Laras", Message: "Selamat, Raka dan Sekar. Semoga rumah kalian selalu ramai tawa."})
	}

	_ = st.UpsertPromo(ctx, &domain.PromoCode{Code: "PAMERAN10", Kind: "percent", Value: 10, Quota: domain.IntPtr(100), Active: true})
	_ = st.UpsertPromo(ctx, &domain.PromoCode{Code: "TANDANG25", Kind: "nominal", Value: 25000, Quota: domain.IntPtr(50), Active: true})

	o := &domain.Order{ReferenceID: "TDG-261122-8F3A21C0", InvitationID: main.ID, UserID: owner.ID, Package: domain.PkgSignature, Kind: "new",
		Amount: 249000, Discount: 24900, PromoCode: "PAMERAN10", Status: domain.OrderPaid, GatewayRef: "470001", PaidAt: &paid, ExpiresAt: paid.Add(24 * time.Hour)}
	_ = st.CreateOrder(ctx, o)
	_, _ = st.InsertPaymentEvent(ctx, &domain.PaymentEvent{OrderRef: o.ReferenceID, IdempotencyKey: "ipaymu:470001:1", Payload: []byte(`{"trx_id":"470001","status":"berhasil","status_code":"1"}`), Verified: true, Note: "ok"})
	d, _ := st.GetInvitationBySlug(ctx, "dimas-laras")
	o2 := &domain.Order{ReferenceID: "TDG-261124-1C9E07B4", InvitationID: d.ID, UserID: other.ID, Package: domain.PkgEsensial, Kind: "new",
		Amount: 129000, Status: domain.OrderPaid, GatewayRef: "470002", PaidAt: &now, ExpiresAt: now.Add(24 * time.Hour)}
	_ = st.CreateOrder(ctx, o2)
	dr, _ := st.GetInvitationBySlug(ctx, "draft-a1b2c3")
	o3 := &domain.Order{ReferenceID: "TDG-261125-77D0AE12", InvitationID: dr.ID, UserID: owner.ID, Package: domain.PkgSignature, Kind: "new",
		Amount: 549000, Status: domain.OrderExpired, ExpiresAt: now.Add(-time.Hour)}
	_ = st.CreateOrder(ctx, o3)
	_ = st.AddAudit(ctx, domain.AuditLog{Actor: "ipaymu", Action: "order.paid", Target: o.ReferenceID, Diff: `{"package":"signature","amount":224100}`})
	a.Log.Info("data contoh dimuat (kata sandi: tandang123)", "superadmin", "owner@tandang.id", "admin", "admin@tandang.id", "pelanggan", "raka.sekar@contoh.id")
}
