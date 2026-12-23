// Package invitation: membuat undangan dari tema, tamu + link personal, RSVP, dan ucapan.
package invitation

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"

	"undangan-lirasa/server/internal/domain"
	"undangan-lirasa/server/internal/ratelimit"
	"undangan-lirasa/server/internal/store"
)

var (
	ErrUnknownTheme = errors.New("tema tidak dikenal")
	ErrRateLimited  = errors.New("terlalu banyak kiriman, coba sebentar lagi")
	ErrNotOpen      = errors.New("undangan tidak menerima konfirmasi")
	ErrFeature      = errors.New("fitur tidak tersedia di template ini")
	ErrCaptcha      = errors.New("verifikasi anti-spam gagal")
)

type Captcha interface {
	Verify(ctx context.Context, token, ip string) bool
}

type Service struct {
	Store    store.Store
	Limiter  ratelimit.Limiter
	Captcha  Captcha
	PhoneKey []byte // 32 byte AES-256
	Now      func() time.Time
}

// ---------- Slug ----------

var nonSlug = regexp.MustCompile(`[^a-z0-9]+`)

func Slugify(s string) string {
	s = strings.ToLower(s)
	s = strings.Map(func(r rune) rune {
		if r > unicode.MaxASCII {
			return '-'
		}
		return r
	}, s)
	s = strings.Trim(nonSlug.ReplaceAllString(s, "-"), "-")
	if len(s) > 40 {
		s = strings.Trim(s[:40], "-")
	}
	return s
}

var reserved = map[string]bool{"app": true, "api": true, "admin": true, "tema": true, "harga": true, "blog": true, "dev": true, "assets": true, "healthz": true, "sitemap.xml": true, "robots.txt": true, "llms.txt": true, "public": true, "internal": true, "undangan-pernikahan-digital": true, "undangan-khitanan-online": true, "undangan-aqiqah-digital": true, "undangan-ulang-tahun-online": true}

func (s *Service) uniqueSlug(ctx context.Context, base string) string {
	base = Slugify(base)
	if base == "" || reserved[base] {
		base = "undangan-" + base
	}
	slug := base
	for i := 2; ; i++ {
		if _, err := s.Store.GetInvitationBySlug(ctx, slug); errors.Is(err, store.ErrNotFound) {
			return slug
		}
		slug = base + "-" + strconv.Itoa(i)
	}
}

// ---------- Membuat dari tema (US-01: tanpa login dulu) ----------

func (s *Service) CreateFromTheme(ctx context.Context, theme, userID string) (*domain.Invitation, error) {
	t, err := s.Store.GetTheme(ctx, theme)
	if err != nil || !t.Active {
		return nil, ErrUnknownTheme
	}
	inv := &domain.Invitation{
		UserID:   userID,
		Slug:     s.uniqueSlug(ctx, "draft-"+randHex(3)),
		Theme:    theme,
		Palette:  t.DefaultPalette,
		Status:   domain.StatusDraft,
		Package:  domain.PkgCoba,
		Content:  SampleContent(),
		Settings: domain.Settings{ShowBranding: true, WATemplate: DefaultWATemplate},
	}
	return inv, s.Store.CreateInvitation(ctx, inv)
}

const DefaultWATemplate = "Kepada Yth.\n{nama}\n\nTanpa mengurangi rasa hormat, kami mengundang Bapak/Ibu/Saudara/i untuk hadir di acara pernikahan kami.\n\nInfo lengkap acara:\n{link}\n\nMerupakan suatu kehormatan apabila Bapak/Ibu/Saudara/i berkenan hadir dan memberikan doa restu.\n\nTerima kasih.\n{mempelai}"

// Content adalah skema InvitationContent (sama dengan packages/schema/src/index.ts).
type Content struct {
	Couple struct {
		Groom Person `json:"groom"`
		Bride Person `json:"bride"`
	} `json:"couple"`
	City          string    `json:"city"`
	Intro         string    `json:"intro"`
	Quote         *Quote    `json:"quote,omitempty"`
	Salam         *string   `json:"salam,omitempty"`         // nil = salam bawaan template, "" = tanpa salam
	SalamPenutup  *string   `json:"salam_penutup,omitempty"`
	Events        []Event   `json:"events"`
	Cover         *Photo    `json:"cover,omitempty"`
	Gallery       []Photo   `json:"gallery"`
	GalleryNote   string    `json:"gallery_note,omitempty"`
	GalleryCredit string    `json:"gallery_credit,omitempty"`
	Story         []Story   `json:"story,omitempty"`
	Gifts         []Gift    `json:"gifts"`
	DressCode     string    `json:"dress_code,omitempty"`
	Music         *Music    `json:"music,omitempty"`
	RSVPDeadline  string    `json:"rsvp_deadline,omitempty"`
	Wishes        []PubWish `json:"wishes,omitempty"` // diisi server saat render, tidak disimpan
}
type Person struct {
	Name    string `json:"name"`
	Short   string `json:"short"`
	Parents string `json:"parents"`
	Photo   *Photo `json:"photo,omitempty"`
}
type Quote struct{ Text, Source string }
type Event struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Start   string `json:"start"` // RFC3339 dengan offset, mis. 2027-02-13T08:00:00+07:00
	End     string `json:"end,omitempty"`
	TZ      string `json:"tz"` // WIB | WITA | WIT
	Venue   string `json:"venue"`
	Address string `json:"address"`
	MapsURL string `json:"maps_url,omitempty"`
}
type Photo struct {
	PublicID string   `json:"public_id,omitempty"`
	URL      string   `json:"url,omitempty"`
	Alt      string   `json:"alt"`
	FocalX   *float64 `json:"focal_x,omitempty"`
	FocalY   *float64 `json:"focal_y,omitempty"`
}
type Story struct{ Year, Title, Text string }
type Gift struct {
	Provider string `json:"provider"`
	Number   string `json:"number"`
	Holder   string `json:"holder"`
}
type Music struct{ URL, Title string }
type PubWish struct {
	Name    string `json:"name"`
	Message string `json:"message"`
	At      string `json:"at"`
}

func SampleContent() json.RawMessage {
	b, _ := json.Marshal(sample())
	return b
}

func sample() Content {
	var c Content
	c.Couple.Groom = Person{Name: "Raka Aditya Pratama", Short: "Raka", Parents: "Putra pertama Bapak Hendra Pratama & Ibu Wulan Sari"}
	c.Couple.Bride = Person{Name: "Sekar Ayuningtyas", Short: "Sekar", Parents: "Putri kedua Bapak Bambang Suryo & Ibu Ratna Dewi"}
	c.City = "Bandung"
	c.Intro = "Dengan memohon rahmat Allah SWT, kami bermaksud menyelenggarakan pernikahan putra-putri kami."
	c.Quote = &Quote{Text: "Dan di antara tanda-tanda kekuasaan-Nya ialah Dia menciptakan untukmu pasangan hidup dari jenismu sendiri.", Source: "QS. Ar-Rum: 21"}
	c.Events = []Event{
		{ID: "akad", Name: "Akad Nikah", Start: "2027-02-13T08:00:00+07:00", TZ: "WIB", Venue: "Masjid Pusdai", Address: "Jl. Diponegoro No. 63, Bandung", MapsURL: "https://maps.google.com/?q=Masjid+Pusdai+Bandung"},
		{ID: "resepsi", Name: "Resepsi", Start: "2027-02-13T11:00:00+07:00", End: "2027-02-13T13:00:00+07:00", TZ: "WIB", Venue: "Graha Saraswati", Address: "Jl. Ir. H. Juanda No. 120, Bandung", MapsURL: "https://maps.google.com/?q=Graha+Saraswati+Bandung"},
	}
	c.Gallery = []Photo{{Alt: "Foto 1"}, {Alt: "Foto 2"}, {Alt: "Foto 3"}}
	c.GalleryNote = "Bandung, musim hujan 2026."
	c.GalleryCredit = "Foto: Studio Teduh"
	c.Gifts = []Gift{{Provider: "BCA", Number: "1234567890", Holder: "Raka Aditya P."}, {Provider: "Mandiri", Number: "1300012345678", Holder: "Sekar Ayuningtyas"}}
	c.Story = []Story{
		{Year: "2019", Title: "Pertama Bertemu", Text: "Satu kelompok KKN di Garut. Raka lupa membawa jas hujan, Sekar meminjamkan payungnya."},
		{Year: "2024", Title: "Lamaran", Text: "Dua keluarga bertemu di Bandung dan sepakat melangkah bersama."},
		{Year: "2027", Title: "Hari Bahagia", Text: "Kami memutuskan melangkah bersama dalam ikatan pernikahan."},
	}
	c.DressCode = "Busana: batik atau kebaya bernuansa biru dan krem."
	c.RSVPDeadline = "2027-02-06"
	return c
}

// ValidateContent memeriksa batas paket: galeri, rekening, dan jumlah sesi.
func ValidateContent(raw json.RawMessage, pkg domain.Package) (*Content, error) {
	var c Content
	if err := json.Unmarshal(raw, &c); err != nil {
		return nil, fmt.Errorf("konten tidak valid: %w", err)
	}
	spec := domain.Packages[pkg]
	if pkg != domain.PkgCoba { // draft gratis boleh mengisi apa saja untuk preview, batas dicek saat publish
		if len(c.Gallery) > spec.Gallery {
			return nil, fmt.Errorf("%w: galeri maksimal %d foto", ErrFeature, spec.Gallery)
		}
		if spec.GiftAccounts >= 0 && len(c.Gifts) > spec.GiftAccounts {
			return nil, fmt.Errorf("%w: maksimal %d rekening", ErrFeature, spec.GiftAccounts)
		}
		if spec.Sessions >= 0 && len(c.Events) > spec.Sessions {
			return nil, fmt.Errorf("%w: maksimal %d sesi acara", ErrFeature, spec.Sessions)
		}
	}
	for _, e := range c.Events {
		if _, err := time.Parse(time.RFC3339, e.Start); err != nil {
			return nil, fmt.Errorf("waktu acara %q tidak valid", e.Name)
		}
		if e.MapsURL != "" && !SafeLink(e.MapsURL) {
			return nil, fmt.Errorf("link Google Maps %q harus diawali https://", e.Name)
		}
	}
	return &c, nil
}

// SafeLink: hanya https:// dengan nama host. Menolak javascript:, data:, http:, dan alamat relatif.
func SafeLink(s string) bool {
	u, err := url.Parse(s)
	return err == nil && u.Scheme == "https" && u.Hostname() != ""
}

// DropUnsafeLinks mengosongkan link peta lama yang tersimpan sebelum aturan https:// berlaku.
// Dipakai saat render halaman publik; data tersimpan tidak diubah.
func (c *Content) DropUnsafeLinks() {
	for i := range c.Events {
		if !SafeLink(c.Events[i].MapsURL) {
			c.Events[i].MapsURL = ""
		}
	}
}

// Clamp memotong isi halaman publik sesuai batas yang dibayar. Konten bisa diedit selama
// menunggu pembayaran, jadi batas juga ditegakkan saat render. Data tersimpan tidak diubah.
func (c *Content) Clamp(pkg domain.Package) {
	spec := domain.Packages[pkg]
	cut := func(n, max int) int {
		if max >= 0 && n > max {
			return max
		}
		return n
	}
	c.Gallery = c.Gallery[:cut(len(c.Gallery), spec.Gallery)]
	c.Gifts = c.Gifts[:cut(len(c.Gifts), spec.GiftAccounts)]
	c.Events = c.Events[:cut(len(c.Events), spec.Sessions)]
}

// ---------- Tamu ----------

func randHex(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// GuestToken: 10 karakter base32-ish, cukup acak untuk tidak bisa ditebak.
func GuestToken() string {
	const alphabet = "abcdefghjkmnpqrstuvwxyz23456789"
	b := make([]byte, 10)
	_, _ = rand.Read(b)
	for i := range b {
		b[i] = alphabet[int(b[i])%len(alphabet)]
	}
	return string(b)
}

func (s *Service) EncryptPhone(p string) string {
	if p == "" {
		return ""
	}
	blk, _ := aes.NewCipher(s.PhoneKey)
	gcm, _ := cipher.NewGCM(blk)
	nonce := make([]byte, gcm.NonceSize())
	_, _ = rand.Read(nonce)
	return base64.StdEncoding.EncodeToString(gcm.Seal(nonce, nonce, []byte(p), nil))
}

func (s *Service) DecryptPhone(enc string) string {
	raw, err := base64.StdEncoding.DecodeString(enc)
	if err != nil || enc == "" {
		return ""
	}
	blk, _ := aes.NewCipher(s.PhoneKey)
	gcm, _ := cipher.NewGCM(blk)
	if len(raw) < gcm.NonceSize() {
		return ""
	}
	out, err := gcm.Open(nil, raw[:gcm.NonceSize()], raw[gcm.NonceSize():], nil)
	if err != nil {
		return ""
	}
	return string(out)
}

func (s *Service) AddGuest(ctx context.Context, inv *domain.Invitation, name, phone, group string, quota int) (*domain.Guest, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, domain.ErrNameEmpty
	}
	if quota <= 0 {
		quota = domain.DefaultPaxQuota
	}
	if q := domain.Packages[inv.Package].GuestQuota; q > 0 {
		gs, err := s.Store.ListGuests(ctx, inv.ID)
		if err != nil {
			return nil, err
		}
		if len(gs) >= q {
			return nil, fmt.Errorf("%w: kuota %d nama tamu sudah penuh", ErrFeature, q)
		}
	}
	g := &domain.Guest{InvitationID: inv.ID, Name: name, Phone: s.EncryptPhone(normalizeLoose(phone)), Group: group, PaxQuota: quota, Token: GuestToken()}
	if err := s.Store.CreateGuest(ctx, g); err != nil {
		return nil, err
	}
	return g, nil
}

// ErrGuestMissing: tamu tidak ada di undangan ini.
var ErrGuestMissing = fmt.Errorf("%w: tamu", store.ErrNotFound)

// UpdateGuest mengubah isian tamu. Field nil tidak diubah. Lihat Store.UpdateGuest untuk aturan nama.
func (s *Service) UpdateGuest(ctx context.Context, inv *domain.Invitation, guestID string, name, phone, group *string, pax *int) (*domain.Guest, error) {
	gs, err := s.Store.ListGuests(ctx, inv.ID)
	if err != nil {
		return nil, err
	}
	var g *domain.Guest
	for i := range gs {
		if gs[i].ID == guestID {
			g = &gs[i]
			break
		}
	}
	if g == nil {
		return nil, ErrGuestMissing
	}
	if name != nil {
		n := strings.TrimSpace(*name)
		if n == "" {
			return nil, domain.ErrNameEmpty
		}
		if len([]rune(n)) > 120 {
			return nil, domain.ErrTooLong
		}
		g.Name = n
	}
	if phone != nil {
		g.Phone = ""
		if p := normalizeLoose(*phone); p != "" {
			g.Phone = s.EncryptPhone(p)
		}
	}
	if group != nil {
		g.Group = strings.TrimSpace(*group)
		if len([]rune(g.Group)) > 60 {
			return nil, domain.ErrTooLong
		}
	}
	if pax != nil {
		if *pax < 1 || *pax > 20 {
			return nil, fmt.Errorf("%w: kuota orang 1 sampai 20", domain.ErrPaxQuota)
		}
		g.PaxQuota = *pax
	}
	if err := s.Store.UpdateGuest(ctx, inv.ID, g); err != nil {
		return nil, err
	}
	return g, nil
}

func normalizeLoose(p string) string {
	var b strings.Builder
	for _, r := range p {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	s := b.String()
	if strings.HasPrefix(s, "0") {
		s = "62" + s[1:]
	}
	return s
}

type ImportResult struct {
	Added   int      `json:"added"`
	Skipped []string `json:"skipped"`
}

// ImportCSV: kolom nama (wajib), nomor (opsional), grup, kuota. Header boleh ada atau tidak.
// Pemisah koma atau titik koma (Excel Indonesia sering memakai ;).
func (s *Service) ImportCSV(ctx context.Context, inv *domain.Invitation, r io.Reader) (*ImportResult, error) {
	if !domain.Packages[inv.Package].CSVImport && inv.Package != domain.PkgCoba {
		return nil, ErrFeature
	}
	data, err := io.ReadAll(io.LimitReader(r, 2<<20))
	if err != nil {
		return nil, err
	}
	text := strings.TrimPrefix(string(data), "\ufeff")
	cr := csv.NewReader(strings.NewReader(text))
	if first, _, _ := strings.Cut(text, "\n"); strings.Count(first, ";") > strings.Count(first, ",") {
		cr.Comma = ';'
	}
	cr.FieldsPerRecord = -1
	cr.TrimLeadingSpace = true
	rows, err := cr.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("CSV tidak terbaca: %w", err)
	}
	res := &ImportResult{}
	idx := map[string]int{"nama": 0, "nomor": 1, "grup": 2, "kuota": 3}
	if len(rows) > 0 {
		h := strings.ToLower(strings.Join(rows[0], ","))
		if strings.Contains(h, "nama") || strings.Contains(h, "name") {
			for i, col := range rows[0] {
				switch c := strings.ToLower(strings.TrimSpace(col)); {
				case c == "nama" || c == "name":
					idx["nama"] = i
				case strings.Contains(c, "nomor") || strings.Contains(c, "phone") || strings.Contains(c, "hp") || strings.Contains(c, "wa"):
					idx["nomor"] = i
				case c == "grup" || c == "group" || c == "kelompok":
					idx["grup"] = i
				case c == "kuota" || c == "pax":
					idx["kuota"] = i
				}
			}
			rows = rows[1:]
		}
	}
	col := func(row []string, k string) string {
		if i := idx[k]; i < len(row) {
			return strings.TrimSpace(row[i])
		}
		return ""
	}
	for n, row := range rows {
		name := col(row, "nama")
		if name == "" {
			if strings.Join(row, "") != "" {
				res.Skipped = append(res.Skipped, fmt.Sprintf("baris %d: nama kosong", n+2))
			}
			continue
		}
		q, _ := strconv.Atoi(col(row, "kuota"))
		if _, err := s.AddGuest(ctx, inv, name, col(row, "nomor"), col(row, "grup"), q); err != nil {
			res.Skipped = append(res.Skipped, fmt.Sprintf("baris %d: %v", n+2, err))
			continue
		}
		res.Added++
	}
	return res, nil
}

// WAMessage mengisi template pesan WhatsApp untuk satu tamu.
func WAMessage(tpl, guestName, link, couple string) string {
	if tpl == "" {
		tpl = DefaultWATemplate
	}
	r := strings.NewReplacer("{nama}", guestName, "{link}", link, "{mempelai}", couple)
	return r.Replace(tpl)
}

// ---------- RSVP & ucapan (publik) ----------

// Guest mencari tamu dari token link. Nama di luar kuota (ditambahkan sebelum lunas) tidak berlaku.
func (s *Service) Guest(ctx context.Context, inv *domain.Invitation, token string) (*domain.Guest, error) {
	g, err := s.Store.GetGuestByToken(ctx, inv.ID, token)
	if err != nil {
		return nil, err
	}
	if q := domain.Packages[inv.Package].GuestQuota; q > 0 {
		gs, err := s.Store.ListGuests(ctx, inv.ID)
		if err != nil {
			return nil, err
		}
		earlier := 0
		for _, o := range gs {
			if o.CreatedAt.Before(g.CreatedAt) {
				earlier++
			}
		}
		if earlier >= q {
			return nil, store.ErrNotFound
		}
	}
	return g, nil
}

// Locked: paket dengan link wajib bernama menutup isi dan formulir bagi yang tanpa link sah.
func Locked(inv *domain.Invitation) bool {
	return !inv.IsPreview() && domain.Packages[inv.Package].StrictLink
}

var ErrNeedLink = errors.New("buka undangan lewat link pribadi dari mempelai")

func IPHash(ip, salt string) string {
	h := sha256.Sum256([]byte(salt + ip))
	return hex.EncodeToString(h[:8])
}

type RSVPInput struct {
	Name, Token, Message, Captcha, IP string
	Status                            domain.RSVPStatus
	Pax                               int
}

func (s *Service) acceptsPublic(inv *domain.Invitation) error {
	if inv.Status == domain.StatusExpired || inv.Status == domain.StatusArchived {
		return ErrNotOpen
	}
	return nil
}

func (s *Service) guard(ctx context.Context, inv *domain.Invitation, kind, ip, captcha string) error {
	// Per pengunjung per undangan. Batas per IP lebih longgar karena tamu di satu WiFi atau
	// satu operator seluler sering berbagi alamat IP.
	if ok, _, _ := s.Limiter.Allow(kind+":ip:"+ip+":"+inv.ID, 10, 10*time.Minute); !ok {
		return ErrRateLimited
	}
	if ok, _, _ := s.Limiter.Allow(kind+":ip:"+ip, 60, 10*time.Minute); !ok {
		return ErrRateLimited
	}
	if ok, _, _ := s.Limiter.Allow(kind+":inv:"+inv.ID, 600, 10*time.Minute); !ok {
		return ErrRateLimited
	}
	if s.Captcha != nil && !s.Captcha.Verify(ctx, captcha, ip) {
		return ErrCaptcha
	}
	return nil
}

// SubmitRSVP: tamu dengan token personal punya satu jawaban yang bisa diubah, kuota mengikuti tamu.
func (s *Service) SubmitRSVP(ctx context.Context, slug string, in RSVPInput) (*domain.RSVP, error) {
	inv, err := s.Store.GetInvitationBySlug(ctx, slug)
	if err != nil {
		return nil, err
	}
	if err := s.acceptsPublic(inv); err != nil {
		return nil, err
	}
	if err := s.guard(ctx, inv, "rsvp", in.IP, in.Captcha); err != nil {
		return nil, err
	}
	r := &domain.RSVP{InvitationID: inv.ID, Name: strings.TrimSpace(in.Name), Status: in.Status, Pax: in.Pax, Message: strings.TrimSpace(in.Message), IPHash: IPHash(in.IP, inv.ID)}
	quota := 0
	if in.Token != "" {
		g, err := s.Guest(ctx, inv, in.Token)
		if err != nil {
			return nil, ErrNeedLink
		}
		r.GuestID, r.Name, quota = g.ID, g.Name, g.PaxQuota
	} else if Locked(inv) {
		return nil, ErrNeedLink
	}
	if err := domain.NormalizeRSVP(r, quota); err != nil {
		return nil, err
	}
	saved, err := s.Store.UpsertRSVP(ctx, r)
	if err != nil {
		return nil, err
	}
	if r.Message != "" {
		_ = s.Store.CreateWish(ctx, &domain.Wish{InvitationID: inv.ID, GuestID: r.GuestID, Name: r.Name, Message: Clean(r.Message), IPHash: r.IPHash, Hidden: Profane(r.Message)})
	}
	return saved, nil
}

func (s *Service) SubmitWish(ctx context.Context, slug, name, token, msg, captcha, ip string) (*domain.Wish, error) {
	inv, err := s.Store.GetInvitationBySlug(ctx, slug)
	if err != nil {
		return nil, err
	}
	if err := s.acceptsPublic(inv); err != nil {
		return nil, err
	}
	if err := s.guard(ctx, inv, "wish", ip, captcha); err != nil {
		return nil, err
	}
	w := &domain.Wish{InvitationID: inv.ID, Name: strings.TrimSpace(name), Message: strings.TrimSpace(msg), IPHash: IPHash(ip, inv.ID)}
	if token != "" {
		if g, err := s.Guest(ctx, inv, token); err == nil {
			w.GuestID, w.Name = g.ID, g.Name
		}
	}
	if w.GuestID == "" && Locked(inv) {
		return nil, ErrNeedLink
	}
	if w.Name == "" || w.Message == "" {
		return nil, domain.ErrNameEmpty
	}
	if len([]rune(w.Message)) > domain.MaxMessageLen {
		return nil, domain.ErrTooLong
	}
	w.Hidden = Profane(w.Message) // disembunyikan otomatis, pemilik bisa menampilkan
	w.Message = Clean(w.Message)
	return w, s.Store.CreateWish(ctx, w)
}

var badWords = []string{"anjing", "bangsat", "babi", "kontol", "memek", "goblok", "tolol", "bajingan", "jancok", "asu"}

func Profane(s string) bool {
	l := " " + strings.ToLower(s) + " "
	for _, w := range badWords {
		if strings.Contains(l, w) {
			return true
		}
	}
	return false
}

func Clean(s string) string {
	s = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) && r != '\n' {
			return -1
		}
		return r
	}, s)
	return s
}

// ---------- Format tanggal Indonesia ----------

var hari = []string{"Minggu", "Senin", "Selasa", "Rabu", "Kamis", "Jumat", "Sabtu"}
var bulan = []string{"", "Januari", "Februari", "Maret", "April", "Mei", "Juni", "Juli", "Agustus", "September", "Oktober", "November", "Desember"}

// FormatTanggal: "Sabtu, 13 Februari 2027"
func FormatTanggal(t time.Time) string {
	return fmt.Sprintf("%s, %d %s %d", hari[t.Weekday()], t.Day(), bulan[t.Month()], t.Year())
}

// FormatJam: "08.00 WIB"
func FormatJam(t time.Time, tz string) string {
	return fmt.Sprintf("%02d.%02d %s", t.Hour(), t.Minute(), tz)
}
