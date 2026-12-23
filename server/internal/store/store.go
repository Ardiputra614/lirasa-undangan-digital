// Package store mendefinisikan akses data. Implementasi produksi ada di postgres.go
// (pgx + Neon, build tag "pgx"); Memory dipakai untuk dev lokal dan test.
package store

import (
	"context"
	"errors"

	"undangan-lirasa/server/internal/domain"
)

var (
	ErrNotFound = errors.New("tidak ditemukan")
	ErrConflict = errors.New("sudah ada")
)

type Store interface {
	// Users
	CreateUser(ctx context.Context, u *domain.User) error
	GetUser(ctx context.Context, id string) (*domain.User, error)
	FindUser(ctx context.Context, email, phone string) (*domain.User, error)
	ListUsers(ctx context.Context) ([]domain.User, error)
	SetUserRole(ctx context.Context, id, role string) error
	SetUserPassword(ctx context.Context, id, hash string) error // juga mematikan semua sesi lama
	BumpSession(ctx context.Context, id string) error           // mematikan semua sesi pengguna
	SetEmailVerified(ctx context.Context, id string) error

	// Registry tema
	ListThemes(ctx context.Context, includeInactive bool) ([]domain.Theme, error)
	GetTheme(ctx context.Context, slug string) (*domain.Theme, error)
	UpsertTheme(ctx context.Context, t *domain.Theme) error
	DeleteTheme(ctx context.Context, slug string) error
	CountInvitationsByTheme(ctx context.Context, slug string) (int, error)

	// Invitations
	CreateInvitation(ctx context.Context, inv *domain.Invitation) error
	GetInvitation(ctx context.Context, id string) (*domain.Invitation, error)
	GetInvitationBySlug(ctx context.Context, slug string) (*domain.Invitation, error)
	// UpdateInvitation membaca baris dengan kunci (SELECT ... FOR UPDATE), memanggil fn, lalu menyimpan.
	UpdateInvitation(ctx context.Context, id string, fn func(*domain.Invitation) error) (*domain.Invitation, error)
	ListInvitations(ctx context.Context, userID string) ([]domain.Invitation, error) // userID "" = semua
	DeleteInvitationData(ctx context.Context, id string) error

	// Guests
	CreateGuest(ctx context.Context, g *domain.Guest) error
	ListGuests(ctx context.Context, invitationID string) ([]domain.Guest, error)
	GetGuestByToken(ctx context.Context, invitationID, token string) (*domain.Guest, error)
	MarkGuestOpened(ctx context.Context, guestID string) error
	// UpdateGuest mengganti nama, nomor (terenkripsi), grup, dan kuota orang. Nama hanya boleh berubah selama
	// link belum dibuka; isian lain boleh kapan saja. ErrNotFound bila tamu tidak ada atau nama diubah setelah dibuka.
	// DeleteGuest: ErrNotFound bila tidak ada atau link sudah dibuka.
	UpdateGuest(ctx context.Context, invitationID string, g *domain.Guest) error
	DeleteGuest(ctx context.Context, invitationID, guestID string) error
	CountOpenedGuests(ctx context.Context, invitationID string) (int, error)

	// RSVP & ucapan
	UpsertRSVP(ctx context.Context, r *domain.RSVP) (*domain.RSVP, error)
	ListRSVPs(ctx context.Context, invitationID string) ([]domain.RSVP, error)
	CreateWish(ctx context.Context, w *domain.Wish) error
	ListWishes(ctx context.Context, invitationID string, includeHidden bool) ([]domain.Wish, error)
	ListAllWishes(ctx context.Context) ([]domain.Wish, error)
	SetWishHidden(ctx context.Context, id string, hidden bool) error

	// Media
	AddMedia(ctx context.Context, m *domain.Media) error
	ListMedia(ctx context.Context, invitationID string) ([]domain.Media, error)
	// ListMediaByPrefix: semua media yang public_id-nya diawali prefix (untuk ganti nama folder foto).
	ListMediaByPrefix(ctx context.Context, prefix string) ([]domain.Media, error)
	// RenameMedia mengganti public_id di tabel media dan di isi undangan sekaligus.
	RenameMedia(ctx context.Context, invitationID, from, to string) error

	// Orders & pembayaran
	CreateOrder(ctx context.Context, o *domain.Order) error
	GetOrderByRef(ctx context.Context, ref string) (*domain.Order, error)
	UpdateOrder(ctx context.Context, ref string, fn func(*domain.Order) error) (*domain.Order, error)
	ListOrders(ctx context.Context, status domain.OrderStatus) ([]domain.Order, error)
	// DeleteUnpaidOrders menghapus order undangan yang belum dibayar (pending, expired, failed) beserta event pembayarannya.
	// Order paid dan refunded tidak disentuh (catatan keuangan). Mengembalikan reference_id yang dihapus.
	DeleteUnpaidOrders(ctx context.Context, invitationID string) ([]string, error)
	ListOrdersByInvitation(ctx context.Context, invitationID string) ([]domain.Order, error)
	ListOrdersByUser(ctx context.Context, userID string) ([]domain.Order, error)
	// InsertPaymentEvent mengembalikan inserted=false bila idempotency_key sudah pernah tercatat.
	InsertPaymentEvent(ctx context.Context, e *domain.PaymentEvent) (inserted bool, err error)
	UpdatePaymentEvent(ctx context.Context, key string, verified bool, note string) error
	ListPaymentEvents(ctx context.Context, orderRef string) ([]domain.PaymentEvent, error)

	// Promo
	// UpsertPromo membuat kode baru atau mengubah semua pengaturannya (kecuali jumlah terpakai).
	UpsertPromo(ctx context.Context, p *domain.PromoCode) error
	GetPromo(ctx context.Context, code string) (*domain.PromoCode, error)
	ListPromos(ctx context.Context) ([]domain.PromoCode, error)
	// CountPromoUses menghitung order lunas milik pengguna yang memakai kode ini.
	CountPromoUses(ctx context.Context, code, userID string) (int, error)
	// ConsumePromo menaikkan "used" secara atomik bila kuota masih ada.
	ConsumePromo(ctx context.Context, code string) error

	// Audit
	AddAudit(ctx context.Context, a domain.AuditLog) error
	ListAudit(ctx context.Context, limit int) ([]domain.AuditLog, error)

	// Site settings (superadmin)
	GetSiteSettings(ctx context.Context) (*domain.SiteSettings, error)
	UpdateSiteSettings(ctx context.Context, s *domain.SiteSettings) error
}
