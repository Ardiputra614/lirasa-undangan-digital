// Store PostgreSQL untuk Neon (pgx v5). Dipakai bila DATABASE_URL diisi
//
// Catatan Neon:
//   - DATABASE_URL memakai host "-pooler" (PgBouncer, transaction mode) + sslmode=require.
//     Karena itu pgx diset ke QueryExecModeExec: tanpa prepared statement bernama yang
//     tidak aman di transaction pooling.
//   - Compute Neon bisa autosuspend; koneksi pertama setelah idle butuh waktu bangun,
//     jadi connect timeout dibuat 10 detik dan koneksi idle ditutup setelah 4 menit.
//   - Migrasi goose dijalankan ke DATABASE_URL_DIRECT (host tanpa -pooler).
package store

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"undangan-lirasa/server/internal/domain"
)

type Postgres struct{ P *pgxpool.Pool }

func OpenNeon(ctx context.Context, url string) (*Postgres, error) {
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, err
	}
	cfg.ConnConfig.DefaultQueryExecMode = pgx.QueryExecModeExec
	cfg.ConnConfig.ConnectTimeout = 10 * time.Second
	cfg.MaxConns = 10
	cfg.MinConns = 0
	cfg.MaxConnIdleTime = 4 * time.Minute
	cfg.HealthCheckPeriod = time.Minute
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, err
	}
	pctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	if err := pool.Ping(pctx); err != nil {
		return nil, err
	}
	return &Postgres{P: pool}, nil
}

func mapErr(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	var pe *pgconn.PgError
	if errors.As(err, &pe) && pe.Code == "23505" {
		return ErrConflict
	}
	return err
}

func nullStr(s string) any {
	if s == "" {
		return nil
	}
	return s
}

// ---------- Users ----------

const userCols = `id::text, COALESCE(email,''), COALESCE(phone,''), name, role::text, created_at, password_hash, email_verified, session_version`

func scanUser(r pgx.Row) (*domain.User, error) {
	u := &domain.User{}
	err := r.Scan(&u.ID, &u.Email, &u.Phone, &u.Name, &u.Role, &u.CreatedAt, &u.PasswordHash, &u.EmailVerified, &u.SessionVersion)
	return u, mapErr(err)
}

func (s *Postgres) CreateUser(ctx context.Context, u *domain.User) error {
	if u.Role == "" {
		u.Role = domain.RoleCustomer
	}
	return mapErr(s.P.QueryRow(ctx, `INSERT INTO users (email, phone, name, role, password_hash, email_verified) VALUES ($1,$2,$3,$4,$5,$6) RETURNING id::text, created_at`,
		nullStr(u.Email), nullStr(u.Phone), u.Name, u.Role, u.PasswordHash, u.EmailVerified).Scan(&u.ID, &u.CreatedAt))
}

func (s *Postgres) SetUserPassword(ctx context.Context, id, hash string) error {
	_, err := s.P.Exec(ctx, `UPDATE users SET password_hash=$2, session_version=session_version+1 WHERE id=$1`, id, hash)
	return mapErr(err)
}

func (s *Postgres) BumpSession(ctx context.Context, id string) error {
	_, err := s.P.Exec(ctx, `UPDATE users SET session_version=session_version+1 WHERE id=$1`, id)
	return mapErr(err)
}

func (s *Postgres) SetEmailVerified(ctx context.Context, id string) error {
	_, err := s.P.Exec(ctx, `UPDATE users SET email_verified=true WHERE id=$1`, id)
	return mapErr(err)
}

func (s *Postgres) GetUser(ctx context.Context, id string) (*domain.User, error) {
	return scanUser(s.P.QueryRow(ctx, `SELECT `+userCols+` FROM users WHERE id=$1 AND deleted_at IS NULL`, id))
}

func (s *Postgres) FindUser(ctx context.Context, email, phone string) (*domain.User, error) {
	return scanUser(s.P.QueryRow(ctx, `SELECT `+userCols+` FROM users WHERE deleted_at IS NULL AND ((lower(email)=lower($1) AND $1<>'') OR (phone=$2 AND $2<>'')) LIMIT 1`, email, phone))
}

func (s *Postgres) ListUsers(ctx context.Context) ([]domain.User, error) {
	rows, err := s.P.Query(ctx, `SELECT `+userCols+` FROM users WHERE deleted_at IS NULL ORDER BY created_at DESC LIMIT 500`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (domain.User, error) { u, err := scanUser(r); return *u, err })
}

func (s *Postgres) SetUserRole(ctx context.Context, id, role string) error {
	t, err := s.P.Exec(ctx, `UPDATE users SET role=$2 WHERE id=$1`, id, role)
	if err == nil && t.RowsAffected() == 0 {
		return ErrNotFound
	}
	return err
}

// ---------- Registry tema ----------

const themeCols = `slug, name, collection, tier, layout, description, palettes, default_palette, is_active, sort, updated_at, ornaments`

func scanTheme(r pgx.Row) (*domain.Theme, error) {
	t := &domain.Theme{}
	var pal, orn []byte
	if err := r.Scan(&t.Slug, &t.Name, &t.Collection, &t.Tier, &t.Layout, &t.Description, &pal, &t.DefaultPalette, &t.Active, &t.Sort, &t.UpdatedAt, &orn); err != nil {
		return nil, mapErr(err)
	}
	_ = json.Unmarshal(pal, &t.Palettes)
	_ = json.Unmarshal(orn, &t.Ornaments)
	return t, nil
}

func (s *Postgres) ListThemes(ctx context.Context, includeInactive bool) ([]domain.Theme, error) {
	rows, err := s.P.Query(ctx, `SELECT `+themeCols+` FROM themes WHERE $1 OR is_active ORDER BY sort, slug`, includeInactive)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (domain.Theme, error) {
		t, err := scanTheme(r)
		if err != nil {
			return domain.Theme{}, err
		}
		return *t, nil
	})
}

func (s *Postgres) GetTheme(ctx context.Context, slug string) (*domain.Theme, error) {
	return scanTheme(s.P.QueryRow(ctx, `SELECT `+themeCols+` FROM themes WHERE slug=$1`, slug))
}

func (s *Postgres) UpsertTheme(ctx context.Context, t *domain.Theme) error {
	pal, _ := json.Marshal(t.Palettes)
	orn, _ := json.Marshal(t.Ornaments)
	return mapErr(s.P.QueryRow(ctx, `INSERT INTO themes (slug, name, collection, tier, layout, description, palettes, default_palette, is_active, sort, ornaments)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,COALESCE(NULLIF($11::text,'null')::jsonb,'{}'::jsonb))
		ON CONFLICT (slug) DO UPDATE SET name=EXCLUDED.name, collection=EXCLUDED.collection, tier=EXCLUDED.tier, layout=EXCLUDED.layout,
		  description=EXCLUDED.description, palettes=EXCLUDED.palettes, default_palette=EXCLUDED.default_palette, is_active=EXCLUDED.is_active,
		  sort=EXCLUDED.sort, ornaments=EXCLUDED.ornaments, version=themes.version+1, updated_at=now()
		RETURNING updated_at`, t.Slug, t.Name, t.Collection, t.Tier, t.Layout, t.Description, string(pal), t.DefaultPalette, t.Active, t.Sort, string(orn)).Scan(&t.UpdatedAt))
}

func (s *Postgres) DeleteTheme(ctx context.Context, slug string) error {
	t, err := s.P.Exec(ctx, `DELETE FROM themes WHERE slug=$1 AND NOT EXISTS (SELECT 1 FROM invitations i WHERE i.theme_id=themes.id)`, slug)
	if err == nil && t.RowsAffected() == 0 {
		return ErrNotFound
	}
	return err
}

func (s *Postgres) CountInvitationsByTheme(ctx context.Context, slug string) (n int, err error) {
	err = s.P.QueryRow(ctx, `SELECT count(*) FROM invitations i JOIN themes t ON t.id=i.theme_id WHERE t.slug=$1`, slug).Scan(&n)
	return
}

// ---------- Invitations ----------

const invCols = `i.id::text, COALESCE(i.user_id::text,''), i.slug, t.slug, i.palette, i.status::text, i.package::text,
  i.content, i.settings, i.indexable, i.first_paid_at, i.expires_at, i.created_at, i.updated_at`

type invExtra struct {
	domain.Settings
	DraftKey string `json:"draft_key,omitempty"`
	Password string `json:"password,omitempty"`
}

func scanInv(r pgx.Row) (*domain.Invitation, error) {
	i := &domain.Invitation{}
	var settings []byte
	err := r.Scan(&i.ID, &i.UserID, &i.Slug, &i.Theme, &i.Palette, &i.Status, &i.Package, &i.Content, &settings,
		&i.Indexable, &i.FirstPaidAt, &i.ExpiresAt, &i.CreatedAt, &i.UpdatedAt)
	if err != nil {
		return nil, mapErr(err)
	}
	var x invExtra
	_ = json.Unmarshal(settings, &x)
	i.Settings, i.DraftKey = x.Settings, x.DraftKey
	i.Settings.Password = x.Password
	return i, nil
}

// jsonText: parameter jsonb dikirim sebagai teks. Di QueryExecModeExec (wajib untuk pooler Neon)
// []byte dikirim sebagai bytea dan ditolak Postgres ("invalid input syntax for type json").
func jsonText(b []byte) string {
	if len(b) == 0 {
		return "{}"
	}
	return string(b)
}

func settingsJSON(i *domain.Invitation) []byte {
	b, _ := json.Marshal(invExtra{Settings: i.Settings, DraftKey: i.DraftKey, Password: i.Settings.Password})
	return b
}

func (s *Postgres) CreateInvitation(ctx context.Context, i *domain.Invitation) error {
	return mapErr(s.P.QueryRow(ctx, `INSERT INTO invitations (user_id, slug, theme_id, palette, status, package, content, settings, indexable, first_paid_at, expires_at)
		SELECT $1, $2, t.id, $4, $5, $6, $7, $8, $9, $10, $11 FROM themes t WHERE t.slug=$3
		RETURNING id::text, created_at, updated_at`,
		nullStr(i.UserID), i.Slug, i.Theme, i.Palette, i.Status, i.Package, jsonText(i.Content), string(settingsJSON(i)), i.Indexable, i.FirstPaidAt, i.ExpiresAt,
	).Scan(&i.ID, &i.CreatedAt, &i.UpdatedAt))
}

func (s *Postgres) GetInvitation(ctx context.Context, id string) (*domain.Invitation, error) {
	return scanInv(s.P.QueryRow(ctx, `SELECT `+invCols+` FROM invitations i JOIN themes t ON t.id=i.theme_id WHERE i.id=$1`, id))
}

func (s *Postgres) GetInvitationBySlug(ctx context.Context, slug string) (*domain.Invitation, error) {
	return scanInv(s.P.QueryRow(ctx, `SELECT `+invCols+` FROM invitations i JOIN themes t ON t.id=i.theme_id WHERE i.slug=$1`, slug))
}

func (s *Postgres) UpdateInvitation(ctx context.Context, id string, fn func(*domain.Invitation) error) (*domain.Invitation, error) {
	var out *domain.Invitation
	err := pgx.BeginFunc(ctx, s.P, func(tx pgx.Tx) error {
		i, err := scanInv(tx.QueryRow(ctx, `SELECT `+invCols+` FROM invitations i JOIN themes t ON t.id=i.theme_id WHERE i.id=$1 FOR UPDATE OF i`, id))
		if err != nil {
			return err
		}
		if err := fn(i); err != nil {
			return err
		}
		err = tx.QueryRow(ctx, `UPDATE invitations SET user_id=$2, slug=$3, theme_id=(SELECT id FROM themes WHERE slug=$4), palette=$5, status=$6, package=$7,
			content=$8, settings=$9, indexable=$10, first_paid_at=$11, expires_at=$12, updated_at=now() WHERE id=$1 RETURNING updated_at`,
			id, nullStr(i.UserID), i.Slug, i.Theme, i.Palette, i.Status, i.Package, jsonText(i.Content), string(settingsJSON(i)), i.Indexable, i.FirstPaidAt, i.ExpiresAt,
		).Scan(&i.UpdatedAt)
		out = i
		return mapErr(err)
	})
	return out, err
}

func (s *Postgres) ListInvitations(ctx context.Context, userID string) ([]domain.Invitation, error) {
	rows, err := s.P.Query(ctx, `SELECT `+invCols+` FROM invitations i JOIN themes t ON t.id=i.theme_id WHERE ($1='' OR i.user_id::text=$1) ORDER BY i.created_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (domain.Invitation, error) {
		i, err := scanInv(r)
		if err != nil {
			return domain.Invitation{}, err
		}
		return *i, nil
	})
}

func (s *Postgres) DeleteInvitationData(ctx context.Context, id string) error {
	return pgx.BeginFunc(ctx, s.P, func(tx pgx.Tx) error {
		for _, q := range []string{`DELETE FROM wishes WHERE invitation_id=$1`, `DELETE FROM rsvps WHERE invitation_id=$1`, `DELETE FROM guests WHERE invitation_id=$1`,
			`DELETE FROM gift_accounts WHERE invitation_id=$1`, `DELETE FROM media WHERE invitation_id=$1`, `DELETE FROM events WHERE invitation_id=$1`,
			`UPDATE invitations SET content='{}'::jsonb WHERE id=$1`} {
			if _, err := tx.Exec(ctx, q, id); err != nil {
				return err
			}
		}
		return nil
	})
}

// ---------- Guests ----------

const guestCols = `id::text, invitation_id::text, name, COALESCE(convert_from(phone_enc,'UTF8'),''), "group", pax_quota, token, opened_at, created_at`

func scanGuest(r pgx.Row) (*domain.Guest, error) {
	g := &domain.Guest{}
	return g, mapErr(r.Scan(&g.ID, &g.InvitationID, &g.Name, &g.Phone, &g.Group, &g.PaxQuota, &g.Token, &g.OpenedAt, &g.CreatedAt))
}

func (s *Postgres) CreateGuest(ctx context.Context, g *domain.Guest) error {
	var phone any
	if g.Phone != "" {
		phone = []byte(g.Phone) // sudah terenkripsi AES-GCM (base64) di service
	}
	return mapErr(s.P.QueryRow(ctx, `INSERT INTO guests (invitation_id, name, phone_enc, "group", pax_quota, token) VALUES ($1,$2,$3,$4,$5,$6) RETURNING id::text, created_at`,
		g.InvitationID, g.Name, phone, g.Group, g.PaxQuota, g.Token).Scan(&g.ID, &g.CreatedAt))
}

func (s *Postgres) ListGuests(ctx context.Context, invID string) ([]domain.Guest, error) {
	rows, err := s.P.Query(ctx, `SELECT `+guestCols+` FROM guests WHERE invitation_id=$1 ORDER BY created_at, name`, invID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (domain.Guest, error) { g, err := scanGuest(r); return *g, err })
}

func (s *Postgres) GetGuestByToken(ctx context.Context, invID, token string) (*domain.Guest, error) {
	return scanGuest(s.P.QueryRow(ctx, `SELECT `+guestCols+` FROM guests WHERE invitation_id=$1 AND token=$2`, invID, token))
}

func (s *Postgres) MarkGuestOpened(ctx context.Context, id string) error {
	_, err := s.P.Exec(ctx, `UPDATE guests SET opened_at=now() WHERE id=$1 AND opened_at IS NULL`, id)
	return err
}

func (s *Postgres) UpdateGuest(ctx context.Context, invID string, g *domain.Guest) error {
	var phone any
	if g.Phone != "" {
		phone = []byte(g.Phone) // sudah terenkripsi di service
	}
	return s.onUnopenedGuest(ctx, `UPDATE guests SET name=$3, phone_enc=$4, "group"=$5, pax_quota=$6
		WHERE invitation_id=$1 AND id::text=$2 AND (opened_at IS NULL OR name=$3)`, invID, g.ID, g.Name, phone, g.Group, g.PaxQuota)
}

func (s *Postgres) DeleteGuest(ctx context.Context, invID, guestID string) error {
	return s.onUnopenedGuest(ctx, `DELETE FROM guests WHERE invitation_id=$1 AND id::text=$2 AND opened_at IS NULL`, invID, guestID)
}

func (s *Postgres) onUnopenedGuest(ctx context.Context, sql string, args ...any) error {
	t, err := s.P.Exec(ctx, sql, args...)
	if err == nil && t.RowsAffected() == 0 {
		return ErrNotFound
	}
	return mapErr(err)
}

func (s *Postgres) CountOpenedGuests(ctx context.Context, invID string) (n int, err error) {
	err = s.P.QueryRow(ctx, `SELECT count(*) FROM guests WHERE invitation_id=$1 AND opened_at IS NOT NULL`, invID).Scan(&n)
	return
}

// ---------- RSVP & wishes ----------

const rsvpCols = `id::text, invitation_id::text, COALESCE(guest_id::text,''), name, status::text, pax, message, ip_hash, created_at, updated_at`

func scanRSVP(r pgx.Row) (*domain.RSVP, error) {
	x := &domain.RSVP{}
	return x, mapErr(r.Scan(&x.ID, &x.InvitationID, &x.GuestID, &x.Name, &x.Status, &x.Pax, &x.Message, &x.IPHash, &x.CreatedAt, &x.UpdatedAt))
}

func (s *Postgres) UpsertRSVP(ctx context.Context, r *domain.RSVP) (*domain.RSVP, error) {
	if r.GuestID == "" {
		return scanRSVP(s.P.QueryRow(ctx, `INSERT INTO rsvps (invitation_id, name, status, pax, message, ip_hash) VALUES ($1,$2,$3,$4,$5,$6) RETURNING `+rsvpCols,
			r.InvitationID, r.Name, r.Status, r.Pax, r.Message, r.IPHash))
	}
	return scanRSVP(s.P.QueryRow(ctx, `INSERT INTO rsvps (invitation_id, guest_id, name, status, pax, message, ip_hash) VALUES ($1,$2,$3,$4,$5,$6,$7)
		ON CONFLICT (guest_id) WHERE guest_id IS NOT NULL DO UPDATE SET status=EXCLUDED.status, pax=EXCLUDED.pax, message=EXCLUDED.message, updated_at=now()
		RETURNING `+rsvpCols, r.InvitationID, r.GuestID, r.Name, r.Status, r.Pax, r.Message, r.IPHash))
}

func (s *Postgres) ListRSVPs(ctx context.Context, invID string) ([]domain.RSVP, error) {
	rows, err := s.P.Query(ctx, `SELECT `+rsvpCols+` FROM rsvps WHERE invitation_id=$1 ORDER BY updated_at DESC`, invID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (domain.RSVP, error) { x, err := scanRSVP(r); return *x, err })
}

const wishCols = `id::text, invitation_id::text, COALESCE(guest_id::text,''), name, message, is_hidden, ip_hash, created_at`

func scanWish(r pgx.Row) (domain.Wish, error) {
	w := domain.Wish{}
	return w, mapErr(r.Scan(&w.ID, &w.InvitationID, &w.GuestID, &w.Name, &w.Message, &w.Hidden, &w.IPHash, &w.CreatedAt))
}

func (s *Postgres) CreateWish(ctx context.Context, w *domain.Wish) error {
	return mapErr(s.P.QueryRow(ctx, `INSERT INTO wishes (invitation_id, guest_id, name, message, is_hidden, ip_hash) VALUES ($1,$2,$3,$4,$5,$6) RETURNING id::text, created_at`,
		w.InvitationID, nullStr(w.GuestID), w.Name, w.Message, w.Hidden, w.IPHash).Scan(&w.ID, &w.CreatedAt))
}

func (s *Postgres) ListWishes(ctx context.Context, invID string, includeHidden bool) ([]domain.Wish, error) {
	rows, err := s.P.Query(ctx, `SELECT `+wishCols+` FROM wishes WHERE invitation_id=$1 AND ($2 OR NOT is_hidden) ORDER BY created_at DESC LIMIT 200`, invID, includeHidden)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (domain.Wish, error) { return scanWish(r) })
}

func (s *Postgres) ListAllWishes(ctx context.Context) ([]domain.Wish, error) {
	rows, err := s.P.Query(ctx, `SELECT `+wishCols+` FROM wishes ORDER BY created_at DESC LIMIT 200`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (domain.Wish, error) { return scanWish(r) })
}

func (s *Postgres) SetWishHidden(ctx context.Context, id string, hidden bool) error {
	t, err := s.P.Exec(ctx, `UPDATE wishes SET is_hidden=$2 WHERE id=$1`, id, hidden)
	if err == nil && t.RowsAffected() == 0 {
		return ErrNotFound
	}
	return err
}

// ---------- Media ----------

func (s *Postgres) AddMedia(ctx context.Context, m *domain.Media) error {
	return mapErr(s.P.QueryRow(ctx, `INSERT INTO media (invitation_id, cloudinary_public_id, width, height, focal_x, focal_y) VALUES ($1,$2,$3,$4,$5,$6) RETURNING id::text, created_at`,
		m.InvitationID, m.PublicID, m.Width, m.Height, m.FocalX, m.FocalY).Scan(&m.ID, &m.CreatedAt))
}

func (s *Postgres) ListMedia(ctx context.Context, invID string) ([]domain.Media, error) {
	rows, err := s.P.Query(ctx, `SELECT id::text, invitation_id::text, cloudinary_public_id, width, height, focal_x::float8, focal_y::float8, created_at FROM media WHERE invitation_id=$1 ORDER BY created_at`, invID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (domain.Media, error) {
		m := domain.Media{}
		err := r.Scan(&m.ID, &m.InvitationID, &m.PublicID, &m.Width, &m.Height, &m.FocalX, &m.FocalY, &m.CreatedAt)
		return m, err
	})
}

func (s *Postgres) ListMediaByPrefix(ctx context.Context, prefix string) ([]domain.Media, error) {
	rows, err := s.P.Query(ctx, `SELECT id::text, invitation_id::text, cloudinary_public_id, width, height, focal_x::float8, focal_y::float8, created_at FROM media WHERE starts_with(cloudinary_public_id, $1) ORDER BY created_at`, prefix)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (domain.Media, error) {
		m := domain.Media{}
		err := r.Scan(&m.ID, &m.InvitationID, &m.PublicID, &m.Width, &m.Height, &m.FocalX, &m.FocalY, &m.CreatedAt)
		return m, err
	})
}

// RenameMedia: satu transaksi, supaya tabel media dan isi undangan tidak pernah berbeda nama foto.
func (s *Postgres) RenameMedia(ctx context.Context, invitationID, from, to string) error {
	tx, err := s.P.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, `UPDATE media SET cloudinary_public_id=$2 WHERE cloudinary_public_id=$1`, from, to); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE invitations SET content = replace(content::text, '"'||$1||'"', '"'||$2||'"')::jsonb
		WHERE id=$3 AND strpos(content::text, '"'||$1||'"') > 0`, from, to, invitationID); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// ---------- Orders ----------

// gatewayOrDefault: order tanpa gateway disimpan sebagai iPaymu (perilaku sebelum Midtrans ditambahkan).
func gatewayOrDefault(g string) string {
	if g == "" {
		return "ipaymu"
	}
	return g
}

const orderCols = `o.id::text, o.reference_id, o.invitation_id::text, COALESCE(o.user_id::text,''), o.package::text, o.kind, o.amount, o.discount,
  COALESCE(p.code,''), o.status::text, COALESCE(o.gateway_ref,''), COALESCE(o.payment_url,''), o.paid_at, o.expires_at, o.refunded_at, o.created_at, o.gateway`

func scanOrder(r pgx.Row) (*domain.Order, error) {
	o := &domain.Order{}
	return o, mapErr(r.Scan(&o.ID, &o.ReferenceID, &o.InvitationID, &o.UserID, &o.Package, &o.Kind, &o.Amount, &o.Discount, &o.PromoCode,
		&o.Status, &o.GatewayRef, &o.PaymentURL, &o.PaidAt, &o.ExpiresAt, &o.RefundedAt, &o.CreatedAt, &o.Gateway))
}

func (s *Postgres) CreateOrder(ctx context.Context, o *domain.Order) error {
	return mapErr(s.P.QueryRow(ctx, `INSERT INTO orders (reference_id, invitation_id, user_id, package, kind, amount, discount, promo_id, status, gateway_ref, payment_url, paid_at, expires_at, gateway)
		VALUES ($1,$2,$3,$4,$5,$6,$7,(SELECT id FROM promo_codes WHERE upper(code)=upper($8)),$9,$10,$11,$12,$13,$14) RETURNING id::text, created_at`,
		o.ReferenceID, o.InvitationID, nullStr(o.UserID), o.Package, o.Kind, o.Amount, o.Discount, o.PromoCode, o.Status, nullStr(o.GatewayRef), nullStr(o.PaymentURL), o.PaidAt, o.ExpiresAt, gatewayOrDefault(o.Gateway),
	).Scan(&o.ID, &o.CreatedAt))
}

func (s *Postgres) GetOrderByRef(ctx context.Context, ref string) (*domain.Order, error) {
	return scanOrder(s.P.QueryRow(ctx, `SELECT `+orderCols+` FROM orders o LEFT JOIN promo_codes p ON p.id=o.promo_id WHERE o.reference_id=$1`, ref))
}

// UpdateOrder memakai SELECT ... FOR UPDATE: callback ganda dari iPaymu diproses berurutan.
func (s *Postgres) UpdateOrder(ctx context.Context, ref string, fn func(*domain.Order) error) (*domain.Order, error) {
	var out *domain.Order
	err := pgx.BeginFunc(ctx, s.P, func(tx pgx.Tx) error {
		o, err := scanOrder(tx.QueryRow(ctx, `SELECT `+orderCols+` FROM orders o LEFT JOIN promo_codes p ON p.id=o.promo_id WHERE o.reference_id=$1 FOR UPDATE OF o`, ref))
		if err != nil {
			return err
		}
		if err := fn(o); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `UPDATE orders SET status=$2, gateway_ref=$3, payment_url=$4, paid_at=$5, refunded_at=$6 WHERE reference_id=$1`,
			ref, o.Status, nullStr(o.GatewayRef), nullStr(o.PaymentURL), o.PaidAt, o.RefundedAt)
		out = o
		return err
	})
	return out, err
}

func (s *Postgres) ListOrders(ctx context.Context, st domain.OrderStatus) ([]domain.Order, error) {
	rows, err := s.P.Query(ctx, `SELECT `+orderCols+` FROM orders o LEFT JOIN promo_codes p ON p.id=o.promo_id WHERE ($1='' OR o.status::text=$1) ORDER BY o.created_at DESC LIMIT 500`, string(st))
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (domain.Order, error) { o, err := scanOrder(r); return *o, err })
}

func (s *Postgres) DeleteUnpaidOrders(ctx context.Context, invitationID string) ([]string, error) {
	var refs []string
	err := pgx.BeginFunc(ctx, s.P, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT reference_id FROM orders WHERE invitation_id=$1::uuid AND status IN ('pending','expired','failed') FOR UPDATE`, invitationID)
		if err != nil {
			return err
		}
		refs, err = pgx.CollectRows(rows, pgx.RowTo[string])
		if err != nil || len(refs) == 0 {
			return err
		}
		if _, err := tx.Exec(ctx, `DELETE FROM payment_events WHERE order_id IN (SELECT id FROM orders WHERE reference_id = ANY($1))`, refs); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `DELETE FROM orders WHERE reference_id = ANY($1)`, refs)
		return err
	})
	return refs, err
}

func (s *Postgres) ListOrdersByInvitation(ctx context.Context, invitationID string) ([]domain.Order, error) {
	rows, err := s.P.Query(ctx, `SELECT `+orderCols+` FROM orders o LEFT JOIN promo_codes p ON p.id=o.promo_id WHERE o.invitation_id = $1::uuid ORDER BY o.created_at DESC LIMIT 200`, invitationID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (domain.Order, error) { o, err := scanOrder(r); return *o, err })
}

func (s *Postgres) ListOrdersByUser(ctx context.Context, userID string) ([]domain.Order, error) {
	rows, err := s.P.Query(ctx, `SELECT `+orderCols+` FROM orders o LEFT JOIN promo_codes p ON p.id=o.promo_id
		WHERE o.user_id = $1::uuid OR o.invitation_id IN (SELECT id FROM invitations WHERE user_id = $1::uuid)
		ORDER BY o.created_at DESC LIMIT 200`, userID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (domain.Order, error) { o, err := scanOrder(r); return *o, err })
}

func (s *Postgres) InsertPaymentEvent(ctx context.Context, e *domain.PaymentEvent) (bool, error) {
	t, err := s.P.Exec(ctx, `INSERT INTO payment_events (order_id, idempotency_key, payload, verified, note)
		VALUES ((SELECT id FROM orders WHERE reference_id=$1), $2, $3, $4, $5) ON CONFLICT (idempotency_key) DO NOTHING`,
		e.OrderRef, e.IdempotencyKey, jsonText(e.Payload), e.Verified, e.Note)
	if err != nil {
		return false, err
	}
	return t.RowsAffected() == 1, nil
}

func (s *Postgres) UpdatePaymentEvent(ctx context.Context, key string, verified bool, note string) error {
	_, err := s.P.Exec(ctx, `UPDATE payment_events SET verified=$2, note=$3 WHERE idempotency_key=$1`, key, verified, note)
	return err
}

func (s *Postgres) ListPaymentEvents(ctx context.Context, ref string) ([]domain.PaymentEvent, error) {
	rows, err := s.P.Query(ctx, `SELECT e.id::text, COALESCE(o.reference_id,''), e.idempotency_key, e.payload, e.verified, e.note, e.received_at
		FROM payment_events e LEFT JOIN orders o ON o.id=e.order_id WHERE ($1='' OR o.reference_id=$1) ORDER BY e.received_at`, ref)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (domain.PaymentEvent, error) {
		e := domain.PaymentEvent{}
		err := r.Scan(&e.ID, &e.OrderRef, &e.IdempotencyKey, &e.Payload, &e.Verified, &e.Note, &e.ReceivedAt)
		return e, err
	})
}

// ---------- Promo ----------

const promoCols = `code, description, kind::text, value, max_discount, min_amount, quota, used, per_user_limit, packages, active, valid_from, valid_until, created_at`

func scanPromo(r pgx.Row) (*domain.PromoCode, error) {
	p := &domain.PromoCode{}
	var pkgs []string
	var from time.Time
	err := r.Scan(&p.Code, &p.Description, &p.Kind, &p.Value, &p.MaxDiscount, &p.MinAmount, &p.Quota, &p.Used, &p.PerUserLimit, &pkgs, &p.Active, &from, &p.ValidUntil, &p.CreatedAt)
	if err != nil {
		return nil, mapErr(err)
	}
	p.ValidFrom = &from
	p.Packages = make([]domain.Package, 0, len(pkgs))
	for _, x := range pkgs {
		p.Packages = append(p.Packages, domain.Package(x))
	}
	return p, nil
}

func (s *Postgres) UpsertPromo(ctx context.Context, p *domain.PromoCode) error {
	pkgs := make([]string, 0, len(p.Packages))
	for _, x := range p.Packages {
		pkgs = append(pkgs, string(x))
	}
	_, err := s.P.Exec(ctx, `INSERT INTO promo_codes (code, description, kind, value, max_discount, min_amount, quota, used, per_user_limit, packages, active, valid_from, valid_until)
		VALUES (upper($1),$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,COALESCE($12, now()),$13)
		ON CONFLICT (code) DO UPDATE SET description=EXCLUDED.description, kind=EXCLUDED.kind, value=EXCLUDED.value,
			max_discount=EXCLUDED.max_discount, min_amount=EXCLUDED.min_amount, quota=EXCLUDED.quota, per_user_limit=EXCLUDED.per_user_limit,
			packages=EXCLUDED.packages, active=EXCLUDED.active, valid_from=EXCLUDED.valid_from, valid_until=EXCLUDED.valid_until, updated_at=now()`,
		strings.TrimSpace(p.Code), p.Description, p.Kind, p.Value, p.MaxDiscount, p.MinAmount, p.Quota, p.Used, p.PerUserLimit, pkgs, p.Active, p.ValidFrom, p.ValidUntil)
	return mapErr(err)
}

func (s *Postgres) GetPromo(ctx context.Context, code string) (*domain.PromoCode, error) {
	return scanPromo(s.P.QueryRow(ctx, `SELECT `+promoCols+` FROM promo_codes WHERE code=upper($1)`, strings.TrimSpace(code)))
}

func (s *Postgres) ListPromos(ctx context.Context) ([]domain.PromoCode, error) {
	rows, err := s.P.Query(ctx, `SELECT `+promoCols+` FROM promo_codes ORDER BY created_at DESC LIMIT 500`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (domain.PromoCode, error) { p, err := scanPromo(r); if err != nil { return domain.PromoCode{}, err }; return *p, nil })
}

func (s *Postgres) CountPromoUses(ctx context.Context, code, userID string) (int, error) {
	var n int
	err := s.P.QueryRow(ctx, `SELECT count(*) FROM orders o JOIN promo_codes p ON p.id=o.promo_id
		WHERE p.code=upper($1) AND o.user_id=$2::uuid AND o.status='paid'`, strings.TrimSpace(code), userID).Scan(&n)
	return n, err
}

func (s *Postgres) ConsumePromo(ctx context.Context, code string) error {
	t, err := s.P.Exec(ctx, `UPDATE promo_codes SET used=used+1 WHERE code=upper($1) AND (quota IS NULL OR used<quota)`, code)
	if err != nil {
		return err
	}
	if t.RowsAffected() == 0 {
		return domain.ErrPromoInvalid
	}
	return nil
}

// ---------- Audit ----------

func (s *Postgres) AddAudit(ctx context.Context, a domain.AuditLog) error {
	if a.Diff == "" {
		a.Diff = "{}"
	}
	_, err := s.P.Exec(ctx, `INSERT INTO audit_logs (actor, action, target, diff) VALUES ($1,$2,$3,$4)`, a.Actor, a.Action, a.Target, a.Diff)
	return err
}

func (s *Postgres) ListAudit(ctx context.Context, limit int) ([]domain.AuditLog, error) {
	rows, err := s.P.Query(ctx, `SELECT actor, action, target, diff::text, created_at FROM audit_logs ORDER BY id DESC LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (domain.AuditLog, error) {
		a := domain.AuditLog{}
		err := r.Scan(&a.Actor, &a.Action, &a.Target, &a.Diff, &a.CreatedAt)
		return a, err
	})
}

var _ Store = (*Postgres)(nil)

// ---------- Site settings ----------

func (s *Postgres) GetSiteSettings(ctx context.Context) (*domain.SiteSettings, error) {
	st := &domain.SiteSettings{}
	err := s.P.QueryRow(ctx, `SELECT id, brand_name, brand_tagline, contact_email, contact_phone, contact_address, blog_title, blog_url, footer_text, updated_at, updated_by FROM site_settings ORDER BY updated_at DESC LIMIT 1`).
		Scan(&st.ID, &st.BrandName, &st.BrandTagline, &st.ContactEmail, &st.ContactPhone, &st.ContactAddress, &st.BlogTitle, &st.BlogURL, &st.FooterText, &st.UpdatedAt, &st.UpdatedBy)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return &domain.SiteSettings{}, nil
		}
		return nil, mapErr(err)
	}
	return st, nil
}

func (s *Postgres) UpdateSiteSettings(ctx context.Context, st *domain.SiteSettings) error {
	if st.ID != "" {
		_, err := s.P.Exec(ctx, `UPDATE site_settings SET brand_name=$2, brand_tagline=$3, contact_email=$4, contact_phone=$5, contact_address=$6, blog_title=$7, blog_url=$8, footer_text=$9, updated_at=now(), updated_by=$10 WHERE id=$1`,
			st.ID, st.BrandName, st.BrandTagline, st.ContactEmail, st.ContactPhone, st.ContactAddress, st.BlogTitle, st.BlogURL, st.FooterText, st.UpdatedBy)
		return mapErr(err)
	}
	return mapErr(s.P.QueryRow(ctx, `INSERT INTO site_settings (brand_name, brand_tagline, contact_email, contact_phone, contact_address, blog_title, blog_url, footer_text, updated_by) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9) RETURNING id::text, updated_at`,
		st.BrandName, st.BrandTagline, st.ContactEmail, st.ContactPhone, st.ContactAddress, st.BlogTitle, st.BlogURL, st.FooterText, st.UpdatedBy).Scan(&st.ID, &st.UpdatedAt))
}
