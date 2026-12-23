package store

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"sort"
	"strings"
	"sync"
	"time"

	"undangan-lirasa/server/internal/domain"
)

// Memory adalah Store in-memory yang aman dipakai bersamaan. Untuk dev dan test.
type Memory struct {
	mu     sync.Mutex
	users  map[string]*domain.User
	invs   map[string]*domain.Invitation
	guests map[string]*domain.Guest
	rsvps  map[string]*domain.RSVP
	wishes map[string]*domain.Wish
	media  map[string]*domain.Media
	orders map[string]*domain.Order
	events map[string]*domain.PaymentEvent
	promos map[string]*domain.PromoCode
	themes map[string]*domain.Theme
	audit  []domain.AuditLog
	siteSettings *domain.SiteSettings
	Now    func() time.Time
	}

func NewMemory() *Memory {
	return &Memory{
		users: map[string]*domain.User{}, invs: map[string]*domain.Invitation{},
		guests: map[string]*domain.Guest{}, rsvps: map[string]*domain.RSVP{},
		wishes: map[string]*domain.Wish{}, media: map[string]*domain.Media{},
		orders: map[string]*domain.Order{}, events: map[string]*domain.PaymentEvent{},
		promos: map[string]*domain.PromoCode{}, themes: map[string]*domain.Theme{}, Now: time.Now,
	}
}

func NewID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	h := hex.EncodeToString(b)
	return h[0:8] + "-" + h[8:12] + "-" + h[12:16] + "-" + h[16:20] + "-" + h[20:]
}

func cp[T any](v *T) *T { c := *v; return &c }

func (m *Memory) CreateUser(_ context.Context, u *domain.User) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if u.ID == "" {
		u.ID = NewID()
	}
	for _, x := range m.users {
		if (u.Email != "" && x.Email == u.Email) || (u.Phone != "" && x.Phone == u.Phone) {
			return ErrConflict
		}
	}
	if u.Role == "" {
		u.Role = domain.RoleCustomer
	}
	u.CreatedAt = m.Now()
	m.users[u.ID] = cp(u)
	return nil
}

func (m *Memory) GetUser(_ context.Context, id string) (*domain.User, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if u, ok := m.users[id]; ok {
		return cp(u), nil
	}
	return nil, ErrNotFound
}

func (m *Memory) FindUser(_ context.Context, email, phone string) (*domain.User, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, u := range m.users {
		if (email != "" && strings.EqualFold(u.Email, email)) || (phone != "" && u.Phone == phone) {
			return cp(u), nil
		}
	}
	return nil, ErrNotFound
}

func (m *Memory) SetUserPassword(_ context.Context, id, hash string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	u, ok := m.users[id]
	if !ok {
		return ErrNotFound
	}
	u.PasswordHash = hash
	u.SessionVersion++
	return nil
}

func (m *Memory) BumpSession(_ context.Context, id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	u, ok := m.users[id]
	if !ok {
		return ErrNotFound
	}
	u.SessionVersion++
	return nil
}

func (m *Memory) SetEmailVerified(_ context.Context, id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	u, ok := m.users[id]
	if !ok {
		return ErrNotFound
	}
	u.EmailVerified = true
	return nil
}

func (m *Memory) ListUsers(_ context.Context) ([]domain.User, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]domain.User, 0, len(m.users))
	for _, u := range m.users {
		out = append(out, *u)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	return out, nil
}

func cpTheme(t *domain.Theme) *domain.Theme {
	c := *t
	c.Palettes = append([]domain.Palette(nil), t.Palettes...)
	if t.Ornaments != nil {
		c.Ornaments = make(map[string]string, len(t.Ornaments))
		for k, v := range t.Ornaments {
			c.Ornaments[k] = v
		}
	}
	return &c
}

func (m *Memory) ListThemes(_ context.Context, includeInactive bool) ([]domain.Theme, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := []domain.Theme{}
	for _, t := range m.themes {
		if includeInactive || t.Active {
			out = append(out, *cpTheme(t))
		}
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].Sort < out[j].Sort || out[i].Sort == out[j].Sort && out[i].Slug < out[j].Slug
	})
	return out, nil
}

func (m *Memory) GetTheme(_ context.Context, slug string) (*domain.Theme, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if t, ok := m.themes[slug]; ok {
		return cpTheme(t), nil
	}
	return nil, ErrNotFound
}

func (m *Memory) UpsertTheme(_ context.Context, t *domain.Theme) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	t.UpdatedAt = m.Now()
	m.themes[t.Slug] = cpTheme(t)
	return nil
}

func (m *Memory) DeleteTheme(_ context.Context, slug string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.themes[slug]; !ok {
		return ErrNotFound
	}
	delete(m.themes, slug)
	return nil
}

func (m *Memory) CountInvitationsByTheme(_ context.Context, slug string) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	n := 0
	for _, i := range m.invs {
		if i.Theme == slug {
			n++
		}
	}
	return n, nil
}

func (m *Memory) SetUserRole(_ context.Context, id, role string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	u, ok := m.users[id]
	if !ok {
		return ErrNotFound
	}
	u.Role = role
	return nil
}

func (m *Memory) CreateInvitation(_ context.Context, inv *domain.Invitation) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, x := range m.invs {
		if x.Slug == inv.Slug {
			return ErrConflict
		}
	}
	if inv.ID == "" {
		inv.ID = NewID()
	}
	now := m.Now()
	if inv.CreatedAt.IsZero() {
		inv.CreatedAt = now
	}
	inv.UpdatedAt = now
	m.invs[inv.ID] = cp(inv)
	return nil
}

func (m *Memory) GetInvitation(_ context.Context, id string) (*domain.Invitation, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if v, ok := m.invs[id]; ok {
		return cp(v), nil
	}
	return nil, ErrNotFound
}

func (m *Memory) GetInvitationBySlug(_ context.Context, slug string) (*domain.Invitation, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, v := range m.invs {
		if v.Slug == slug {
			return cp(v), nil
		}
	}
	return nil, ErrNotFound
}

func (m *Memory) UpdateInvitation(_ context.Context, id string, fn func(*domain.Invitation) error) (*domain.Invitation, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	v, ok := m.invs[id]
	if !ok {
		return nil, ErrNotFound
	}
	c := cp(v)
	if err := fn(c); err != nil {
		return nil, err
	}
	c.UpdatedAt = m.Now()
	m.invs[id] = c
	return cp(c), nil
}

func (m *Memory) ListInvitations(_ context.Context, userID string) ([]domain.Invitation, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []domain.Invitation
	for _, v := range m.invs {
		if userID == "" || v.UserID == userID {
			out = append(out, *v)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	return out, nil
}

func (m *Memory) DeleteInvitationData(_ context.Context, id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for k, g := range m.guests {
		if g.InvitationID == id {
			delete(m.guests, k)
		}
	}
	for k, r := range m.rsvps {
		if r.InvitationID == id {
			delete(m.rsvps, k)
		}
	}
	for k, w := range m.wishes {
		if w.InvitationID == id {
			delete(m.wishes, k)
		}
	}
	for k, md := range m.media {
		if md.InvitationID == id {
			delete(m.media, k)
		}
	}
	if v, ok := m.invs[id]; ok {
		v.Content = []byte(`{}`)
	}
	return nil
}

func (m *Memory) CreateGuest(_ context.Context, g *domain.Guest) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, x := range m.guests {
		if x.Token == g.Token {
			return ErrConflict
		}
	}
	if g.ID == "" {
		g.ID = NewID()
	}
	g.CreatedAt = m.Now()
	m.guests[g.ID] = cp(g)
	return nil
}

func (m *Memory) ListGuests(_ context.Context, invitationID string) ([]domain.Guest, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []domain.Guest
	for _, g := range m.guests {
		if g.InvitationID == invitationID {
			out = append(out, *g)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].CreatedAt.Before(out[j].CreatedAt) || (out[i].CreatedAt.Equal(out[j].CreatedAt) && out[i].Name < out[j].Name)
	})
	return out, nil
}

func (m *Memory) GetGuestByToken(_ context.Context, invitationID, token string) (*domain.Guest, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, g := range m.guests {
		if g.InvitationID == invitationID && g.Token == token {
			return cp(g), nil
		}
	}
	return nil, ErrNotFound
}

func (m *Memory) MarkGuestOpened(_ context.Context, guestID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if g, ok := m.guests[guestID]; ok && g.OpenedAt == nil {
		t := m.Now()
		g.OpenedAt = &t
	}
	return nil
}

func (m *Memory) UpdateGuest(_ context.Context, invitationID string, u *domain.Guest) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	g, ok := m.guests[u.ID]
	if !ok || g.InvitationID != invitationID || (g.OpenedAt != nil && g.Name != u.Name) {
		return ErrNotFound
	}
	g.Name, g.Phone, g.Group, g.PaxQuota = u.Name, u.Phone, u.Group, u.PaxQuota
	return nil
}

func (m *Memory) DeleteGuest(_ context.Context, invitationID, guestID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	g, ok := m.guests[guestID]
	if !ok || g.InvitationID != invitationID || g.OpenedAt != nil {
		return ErrNotFound
	}
	delete(m.guests, guestID)
	return nil
}

func (m *Memory) CountOpenedGuests(_ context.Context, invitationID string) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	n := 0
	for _, g := range m.guests {
		if g.InvitationID == invitationID && g.OpenedAt != nil {
			n++
		}
	}
	return n, nil
}

func (m *Memory) UpsertRSVP(_ context.Context, r *domain.RSVP) (*domain.RSVP, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	now := m.Now()
	if r.GuestID != "" {
		for _, x := range m.rsvps {
			if x.GuestID == r.GuestID {
				x.Status, x.Pax, x.Message, x.UpdatedAt = r.Status, r.Pax, r.Message, now
				return cp(x), nil
			}
		}
	}
	r.ID, r.CreatedAt, r.UpdatedAt = NewID(), now, now
	m.rsvps[r.ID] = cp(r)
	return cp(r), nil
}

func (m *Memory) ListRSVPs(_ context.Context, invitationID string) ([]domain.RSVP, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := []domain.RSVP{}
	for _, r := range m.rsvps {
		if r.InvitationID == invitationID {
			out = append(out, *r)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].UpdatedAt.After(out[j].UpdatedAt) })
	return out, nil
}

func (m *Memory) CreateWish(_ context.Context, w *domain.Wish) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	w.ID, w.CreatedAt = NewID(), m.Now()
	m.wishes[w.ID] = cp(w)
	return nil
}

func (m *Memory) ListWishes(_ context.Context, invitationID string, includeHidden bool) ([]domain.Wish, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := []domain.Wish{}
	for _, w := range m.wishes {
		if w.InvitationID == invitationID && (includeHidden || !w.Hidden) {
			out = append(out, *w)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	return out, nil
}

func (m *Memory) ListAllWishes(_ context.Context) ([]domain.Wish, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := []domain.Wish{}
	for _, w := range m.wishes {
		out = append(out, *w)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	return out, nil
}

func (m *Memory) SetWishHidden(_ context.Context, id string, hidden bool) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	w, ok := m.wishes[id]
	if !ok {
		return ErrNotFound
	}
	w.Hidden = hidden
	return nil
}

func (m *Memory) AddMedia(_ context.Context, md *domain.Media) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	md.ID, md.CreatedAt = NewID(), m.Now()
	m.media[md.ID] = cp(md)
	return nil
}

func (m *Memory) ListMedia(_ context.Context, invitationID string) ([]domain.Media, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []domain.Media
	for _, md := range m.media {
		if md.InvitationID == invitationID {
			out = append(out, *md)
		}
	}
	return out, nil
}

func (m *Memory) ListMediaByPrefix(_ context.Context, prefix string) ([]domain.Media, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []domain.Media
	for _, md := range m.media {
		if strings.HasPrefix(md.PublicID, prefix) {
			out = append(out, *md)
		}
	}
	return out, nil
}

func (m *Memory) RenameMedia(_ context.Context, invitationID, from, to string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, md := range m.media {
		if md.PublicID == from {
			md.PublicID = to
		}
	}
	if inv, ok := m.invs[invitationID]; ok {
		inv.Content = []byte(strings.ReplaceAll(string(inv.Content), `"`+from+`"`, `"`+to+`"`))
	}
	return nil
}

func (m *Memory) CreateOrder(_ context.Context, o *domain.Order) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.orders[o.ReferenceID]; ok {
		return ErrConflict
	}
	if o.ID == "" {
		o.ID = NewID()
	}
	o.CreatedAt = m.Now()
	m.orders[o.ReferenceID] = cp(o)
	return nil
}

func (m *Memory) GetOrderByRef(_ context.Context, ref string) (*domain.Order, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if o, ok := m.orders[ref]; ok {
		return cp(o), nil
	}
	return nil, ErrNotFound
}

func (m *Memory) UpdateOrder(_ context.Context, ref string, fn func(*domain.Order) error) (*domain.Order, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	o, ok := m.orders[ref]
	if !ok {
		return nil, ErrNotFound
	}
	c := cp(o)
	if err := fn(c); err != nil {
		return nil, err
	}
	m.orders[ref] = c
	return cp(c), nil
}

func (m *Memory) DeleteUnpaidOrders(_ context.Context, invitationID string) ([]string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var refs []string
	for k, o := range m.orders {
		if o.InvitationID != invitationID {
			continue
		}
		if o.Status == domain.OrderPending || o.Status == domain.OrderExpired || o.Status == domain.OrderFailed {
			refs = append(refs, o.ReferenceID)
			for ek, e := range m.events {
				if e.OrderRef == o.ReferenceID {
					delete(m.events, ek)
				}
			}
			delete(m.orders, k)
		}
	}
	return refs, nil
}

func (m *Memory) ListOrdersByInvitation(_ context.Context, invitationID string) ([]domain.Order, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []domain.Order
	for _, o := range m.orders {
		if o.InvitationID == invitationID {
			out = append(out, *o)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	return out, nil
}

// ListOrdersByUser: order milik pengguna, baik yang dicatat dengan user_id maupun lewat undangan miliknya.
func (m *Memory) ListOrdersByUser(_ context.Context, userID string) ([]domain.Order, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []domain.Order
	for _, o := range m.orders {
		owner := o.UserID
		if inv, ok := m.invs[o.InvitationID]; ok && owner == "" {
			owner = inv.UserID
		}
		if owner == userID {
			out = append(out, *o)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	return out, nil
}

func (m *Memory) ListOrders(_ context.Context, status domain.OrderStatus) ([]domain.Order, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []domain.Order
	for _, o := range m.orders {
		if status == "" || o.Status == status {
			out = append(out, *o)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	return out, nil
}

func (m *Memory) InsertPaymentEvent(_ context.Context, e *domain.PaymentEvent) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.events[e.IdempotencyKey]; ok {
		return false, nil
	}
	e.ID, e.ReceivedAt = NewID(), m.Now()
	m.events[e.IdempotencyKey] = cp(e)
	return true, nil
}

func (m *Memory) UpdatePaymentEvent(_ context.Context, key string, verified bool, note string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if e, ok := m.events[key]; ok {
		e.Verified, e.Note = verified, note
		return nil
	}
	return ErrNotFound
}

func (m *Memory) ListPaymentEvents(_ context.Context, orderRef string) ([]domain.PaymentEvent, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []domain.PaymentEvent
	for _, e := range m.events {
		if orderRef == "" || e.OrderRef == orderRef {
			out = append(out, *e)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ReceivedAt.Before(out[j].ReceivedAt) })
	return out, nil
}

func (m *Memory) UpsertPromo(_ context.Context, p *domain.PromoCode) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	code := strings.ToUpper(strings.TrimSpace(p.Code))
	c := cp(p)
	c.Code = code
	if c.ValidFrom == nil {
		now := m.Now()
		c.ValidFrom = &now
	}
	if old, ok := m.promos[code]; ok {
		c.Used, c.CreatedAt = old.Used, old.CreatedAt
	} else {
		c.CreatedAt = m.Now()
	}
	if c.Packages == nil {
		c.Packages = []domain.Package{}
	}
	m.promos[code] = c
	return nil
}

func (m *Memory) GetPromo(_ context.Context, code string) (*domain.PromoCode, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if p, ok := m.promos[strings.ToUpper(strings.TrimSpace(code))]; ok {
		return cp(p), nil
	}
	return nil, ErrNotFound
}

func (m *Memory) ListPromos(_ context.Context) ([]domain.PromoCode, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]domain.PromoCode, 0, len(m.promos))
	for _, p := range m.promos {
		out = append(out, *cp(p))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	return out, nil
}

func (m *Memory) CountPromoUses(_ context.Context, code, userID string) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	n := 0
	for _, o := range m.orders {
		if strings.EqualFold(o.PromoCode, code) && o.UserID == userID && o.Status == domain.OrderPaid {
			n++
		}
	}
	return n, nil
}

func (m *Memory) ConsumePromo(_ context.Context, code string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	p, ok := m.promos[strings.ToUpper(code)]
	if !ok || p.Exhausted() {
		return domain.ErrPromoInvalid
	}
	p.Used++
	return nil
}

func (m *Memory) AddAudit(_ context.Context, a domain.AuditLog) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	a.CreatedAt = m.Now()
	m.audit = append(m.audit, a)
	return nil
}

func (m *Memory) ListAudit(_ context.Context, limit int) ([]domain.AuditLog, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := []domain.AuditLog{}
	for i := len(m.audit) - 1; i >= 0 && len(out) < limit; i-- {
		out = append(out, m.audit[i])
	}
	return out, nil
}

// ---------- Site settings ----------

func (m *Memory) GetSiteSettings(_ context.Context) (*domain.SiteSettings, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	// Simpan satu baris setting di map themes sebagai tempat sederhana; gunakan slice audit sebagai fallback? Pakai field terpisah.
	if m.siteSettings == nil {
		m.siteSettings = &domain.DefaultSiteSettings
		m.siteSettings.ID = "default"
	}
	out := *m.siteSettings
	return &out, nil
}

func (m *Memory) UpdateSiteSettings(_ context.Context, st *domain.SiteSettings) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.siteSettings == nil {
		m.siteSettings = &domain.DefaultSiteSettings
	}
	m.siteSettings.BrandName = st.BrandName
	m.siteSettings.BrandTagline = st.BrandTagline
	m.siteSettings.ContactEmail = st.ContactEmail
	m.siteSettings.ContactPhone = st.ContactPhone
	m.siteSettings.ContactAddress = st.ContactAddress
	m.siteSettings.BlogTitle = st.BlogTitle
	m.siteSettings.BlogURL = st.BlogURL
	m.siteSettings.FooterText = st.FooterText
	m.siteSettings.UpdatedBy = st.UpdatedBy
	m.siteSettings.UpdatedAt = m.Now()
	st.ID = m.siteSettings.ID
	st.UpdatedAt = m.siteSettings.UpdatedAt
	return nil
}
