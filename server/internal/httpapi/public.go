package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"io"
	"io/fs"
	"net/http"
	"path"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"undangan-lirasa/server/internal/domain"
	"undangan-lirasa/server/internal/invitation"
	"undangan-lirasa/server/internal/media"
	"undangan-lirasa/server/internal/payment"
	"undangan-lirasa/server/internal/store"
)

// ---------- File statis ----------

func immutable(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.RawQuery != "" || strings.Contains(r.URL.Path, "-") {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		} else {
			w.Header().Set("Cache-Control", "no-cache") // HTML selalu revalidate; hanya aset ber-hash yang immutable
		}
		h.ServeHTTP(w, r)
	})
}

// spa melayani dashboard: file bila ada, selain itu index.html (routing di sisi klien).
func (a *App) spa(fsys fs.FS, prefix string) http.Handler {
	files := http.FileServer(http.FS(fsys))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := strings.TrimPrefix(r.URL.Path, prefix)
		w.Header().Set("X-Robots-Tag", "noindex")
		if p != "" && !strings.HasSuffix(p, "/") && fs.ValidPath(p) {
			if st, err := fs.Stat(fsys, p); err == nil && !st.IsDir() {
				r2 := r.Clone(r.Context())
				r2.URL.Path = "/" + p
				w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
				files.ServeHTTP(w, r2)
				return
			}
		}
		w.Header().Set("Cache-Control", "no-cache")
		serveFS(w, r, fsys, "index.html")
	})
}

// serveFS menyajikan satu file dari fs.FS (embed atau disk) tanpa redirect index.html bawaan net/http.
func serveFS(w http.ResponseWriter, r *http.Request, fsys fs.FS, name string) bool {
	f, err := fsys.Open(name)
	if err != nil {
		return false
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil || st.IsDir() {
		return false
	}
	rs, ok := f.(io.ReadSeeker)
	if !ok {
		b, err := io.ReadAll(f)
		if err != nil {
			return false
		}
		rs = bytes.NewReader(b)
	}
	http.ServeContent(w, r, name, st.ModTime(), rs)
	return true
}

// root: halaman marketing prerender (apps/web/dist) lebih dulu, lalu /{slug} undangan.
func (a *App) root(w http.ResponseWriter, r *http.Request) {
	p := path.Clean(r.URL.Path)
	rel := strings.TrimPrefix(p, "/")
	if (rel == "kontak" || rel == kontakHalaman) && a.serveKontak(w, r) {
		return
	}
	try := []string{path.Join(rel, "index.html"), rel + ".html", rel}
	if rel == "" {
		try = []string{"index.html"}
	}
	for _, f := range try {
		if !fs.ValidPath(f) {
			continue
		}
		if st, err := fs.Stat(a.Files.Web, f); err == nil && !st.IsDir() {
			if strings.HasSuffix(f, ".html") {
				w.Header().Set("Cache-Control", "no-cache") // HTML selalu revalidate; aset statis tetap lama di-cache
			} else {
				w.Header().Set("Cache-Control", "public, max-age=86400")
			}
			serveFS(w, r, a.Files.Web, f)
			return
		}
	}
	slug := strings.Trim(p, "/")
	if slug == "" || strings.Contains(slug, "/") || strings.Contains(slug, ".") {
		a.notFound(w)
		return
	}
	a.invitationPage(w, r, slug)
}

func (a *App) notFound(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(404)
	if b, err := fs.ReadFile(a.Files.Web, "404.html"); err == nil {
		_, _ = w.Write(b)
		return
	}
	_, _ = w.Write([]byte("<h1>Halaman tidak ditemukan</h1>"))
}

// ---------- Manifest build frontend undangan ----------

type manifest struct {
	Main   string                       `json:"main"`
	Themes map[string]map[string]string `json:"themes"` // theme -> {js, css}
}

var (
	mfMu    sync.Mutex
	mfCache *manifest
	mfAt    time.Time
)

func (a *App) manifest() *manifest {
	mfMu.Lock()
	defer mfMu.Unlock()
	if mfCache != nil && (!a.Cfg.Dev() || time.Since(mfAt) < 2*time.Second) {
		return mfCache
	}
	m := &manifest{Main: "main.js", Themes: map[string]map[string]string{}}
	if b, err := fs.ReadFile(a.Files.Invite, "manifest.json"); err == nil {
		_ = json.Unmarshal(b, m)
	}
	mfCache, mfAt = m, time.Now()
	return m
}

// ---------- Halaman undangan publik (PRD 7.2) ----------

// defaultLayout dipakai bila tema undangan tidak ditemukan / dinonaktifkan.
const defaultLayout = "botanikal"

var themeFonts = map[string]string{
	"botanikal": "family=Cormorant+Garamond:ital,wght@0,400;0,600;1,400&family=Dancing+Script:wght@500;700&family=Jost:wght@400;500",
	"mewah":     "family=Bodoni+Moda:ital,opsz,wght@0,6..96,400;0,6..96,600;1,6..96,400&family=Inter:wght@400;500;600",
	"pawiwahan": "family=Cinzel:wght@400;600&family=Cormorant+Garamond:ital,wght@0,400;0,600;1,400&family=Dancing+Script:wght@500;700",
}

type pageGuest struct {
	Name     string `json:"name"`
	PaxQuota int    `json:"pax_quota"`
	Token    string `json:"token"`
}

type pageData struct {
	Slug      string             `json:"slug"`
	Theme     string             `json:"theme"`
	Palette   string             `json:"palette"`
	Vars      map[string]string  `json:"vars"`
	Ornaments map[string]string  `json:"ornaments,omitempty"`
	Preview   bool               `json:"preview"`
	Branding  bool               `json:"branding"`
	Content   invitation.Content `json:"content"`
	Guest     *pageGuest         `json:"guest"`
	API       string             `json:"api"`
	Cloud     string             `json:"cloud"`
	Assets    string             `json:"assets,omitempty"` // base URL ornamen Klasik (ORNAMENT_BASE)
}

type shellVars struct {
	Title, Description, Image, URL, Robots, Theme, CoverPreload, OrnPreload, Lang string
	ImageType                                                                     string
	ImageW, ImageH                                                                int
	Fonts                                                                         template.URL
	JS, CSS, ThemeJS                                                              string
	Data                                                                          template.JS
	Couple, DateLine                                                              string
	Expired, Locked, PreviewEnded                                                 bool
}

// demoInvitation: /demo-{tema} dibuat saat diminta, tanpa baris di database (RSVP tidak disimpan).
func (a *App) demoInvitation(ctx context.Context, slug string) (*domain.Invitation, error) {
	theme, ok := strings.CutPrefix(slug, "demo-")
	if !ok {
		return nil, store.ErrNotFound
	}
	t, err := a.Store.GetTheme(ctx, theme)
	if err != nil || !t.Active {
		return nil, store.ErrNotFound
	}
	return &domain.Invitation{Slug: slug, Theme: t.Slug, Palette: t.DefaultPalette, Status: domain.StatusActive, Package: domain.PkgSignature,
		Content: invitation.SampleContent(), Settings: domain.Settings{ShowBranding: true}}, nil
}

var previewBot = regexp.MustCompile(`(?i)^whatsapp|facebookexternalhit|telegrambot|twitterbot|slackbot|discordbot`)

func (a *App) invitationPage(w http.ResponseWriter, r *http.Request, slug string) {
	inv, err := a.Store.GetInvitationBySlug(r.Context(), slug)
	if errors.Is(err, store.ErrNotFound) {
		inv, err = a.demoInvitation(r.Context(), slug)
	}
	if errors.Is(err, store.ErrNotFound) {
		a.notFound(w)
		return
	} else if err != nil {
		a.fail(w, err)
		return
	}
	var c invitation.Content
	_ = json.Unmarshal(inv.Content, &c)
	c.DropUnsafeLinks()

	// Privasi: noindex default kecuali pasangan memilih "tampilkan di Google" dan undangan aktif.
	robots := "noindex, nofollow"
	if inv.Indexable && inv.Status == domain.StatusActive {
		robots = "index, follow"
	}
	w.Header().Set("X-Robots-Tag", robots)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	// ?to=TOKEN di-resolve di server. Nama tamu hanya muncul bila token valid.
	var guest *pageGuest
	if tok := r.URL.Query().Get("to"); tok != "" {
		if g, err := a.Inv.Guest(r.Context(), inv, tok); err == nil {
			guest = &pageGuest{Name: g.Name, PaxQuota: g.PaxQuota, Token: g.Token}
			// Pembuat pratinjau link (WhatsApp, Telegram) bukan tamu yang membuka.
			if !previewBot.MatchString(r.UserAgent()) {
				_ = a.Store.MarkGuestOpened(r.Context(), g.ID)
			}
		}
	}
	if r.URL.Query().Has("to") {
		// Respons berisi nama tamu: jangan disimpan CDN/proxy bersama.
		w.Header().Set("Cache-Control", "private, no-store")
	} else {
		// Cloudflare cache per slug (s-maxage), di-purge lewat /internal/purge/{slug} saat konten berubah.
		w.Header().Set("Cache-Control", "public, max-age=60, s-maxage=86400, stale-while-revalidate=604800")
		w.Header().Set("Cache-Tag", "inv-"+inv.Slug)
	}

	couple := strings.TrimSpace(c.Couple.Groom.Short + " & " + c.Couple.Bride.Short)
	dateLine := ""
	if len(c.Events) > 0 {
		if t, err := time.Parse(time.RFC3339, c.Events[0].Start); err == nil {
			dateLine = invitation.FormatTanggal(t)
		}
	}
	v := shellVars{
		Title:       "Undangan Pernikahan " + couple,
		Description: strings.TrimSpace(fmt.Sprintf("%s · %s. Dengan hormat kami mengundang Anda untuk hadir.", dateLine, c.City)),
		URL:         a.Cfg.PublicURL + "/" + inv.Slug,
		Robots:      robots,
		Couple:      couple,
		DateLine:    dateLine,
		Lang:        "id",
	}
	// Pratinjau link (WhatsApp dan lainnya): foto cover; tanpa cover, gambar pratinjau tema yang dipilih.
	v.Image, v.ImageType, v.ImageW, v.ImageH = a.Cfg.PublicURL+"/og/undangan.png", "image/png", 1200, 630
	if c.Cover != nil && c.Cover.PublicID != "" {
		v.Image = fmt.Sprintf("https://res.cloudinary.com/%s/image/upload/c_fill,g_auto,h_630,w_1200/f_jpg/q_auto/%s", a.Cfg.CloudName, c.Cover.PublicID)
		v.ImageType = "image/jpeg"
		v.CoverPreload = media.URL(a.Cfg.CloudName, c.Cover.PublicID, 960, c.Cover.FocalX, c.Cover.FocalY)
	} else if img, typ, iw, ih := a.themePreview(inv.Theme); img != "" {
		v.Image, v.ImageType, v.ImageW, v.ImageH = img, typ, iw, ih
	}
	if inv.Status == domain.StatusExpired || inv.Status == domain.StatusArchived {
		v.Expired = true
		_ = shellTpl.Execute(w, v)
		return
	}
	if inv.PreviewExpired(a.Now()) {
		v.PreviewEnded = true
		_ = shellTpl.Execute(w, v)
		return
	}

	if guest == nil && invitation.Locked(inv) {
		v.Locked, v.CoverPreload = true, ""
		v.Description = "Buka undangan lewat link pribadi dari mempelai."
		_ = shellTpl.Execute(w, v)
		return
	}

	// Tema dinonaktifkan/dihapus tetap dirender agar undangan yang sudah terkirim tidak rusak.
	theme, vars, palette, orns := defaultLayout, map[string]string(nil), inv.Palette, map[string]string(nil)
	if t, err := a.Store.GetTheme(r.Context(), inv.Theme); err == nil {
		theme = t.Layout
		palette, vars = t.PaletteVars(inv.Palette)
		orns = t.Ornaments
	}
	if _, ok := a.manifest().Themes[theme]; !ok && len(a.manifest().Themes) > 0 {
		theme = defaultLayout
	}
	if inv.ID != "" {
		c.Wishes = a.pubWishes(r, inv, 50)
	}
	if !inv.IsPreview() {
		c.Clamp(inv.Package)
	}
	pd := pageData{Slug: inv.Slug, Theme: theme, Palette: palette, Vars: vars, Ornaments: orns, Preview: inv.IsPreview(),
		Branding: inv.Settings.ShowBranding || inv.IsPreview(), Content: c, Guest: guest,
		API: "/api/v1/public/" + inv.Slug, Cloud: a.Cfg.CloudName, Assets: a.Cfg.OrnamentBase}
	js, _ := json.Marshal(pd) // json.Marshal meng-escape <, >, & sehingga aman di dalam <script>
	mf := a.manifest()
	v.Theme, v.Fonts, v.Data = theme, template.URL("https://fonts.googleapis.com/css2?"+themeFonts[theme]+"&display=swap"), template.JS(js)
	v.JS = "/assets/invite/" + mf.Main
	if t, ok := mf.Themes[theme]; ok {
		v.CSS = "/assets/invite/" + t["css"]
		v.ThemeJS = "/assets/invite/" + t["js"]
	}
	v.OrnPreload = orns["cover_main"]
	_ = shellTpl.Execute(w, v)
}

var shellTpl = template.Must(template.New("shell").Parse(`<!doctype html>
<html lang="{{.Lang}}">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1, viewport-fit=cover">
<title>{{.Title}}</title>
<meta name="description" content="{{.Description}}">
<meta name="robots" content="{{.Robots}}">
<meta property="og:type" content="website">
<meta property="og:title" content="{{.Title}}">
<meta property="og:description" content="{{.Description}}">
<meta property="og:image" content="{{.Image}}">
<meta property="og:image:type" content="{{.ImageType}}">
<meta property="og:image:width" content="{{.ImageW}}">
<meta property="og:image:height" content="{{.ImageH}}">
<meta property="og:url" content="{{.URL}}">
<meta property="og:locale" content="id_ID">
<meta name="twitter:card" content="summary_large_image">
<meta name="theme-color" content="#F4EFE6">
{{if .CoverPreload}}<link rel="preload" as="image" href="{{.CoverPreload}}" fetchpriority="high">{{end}}
{{if .OrnPreload}}<link rel="preconnect" href="https://res.cloudinary.com" crossorigin><link rel="preload" as="image" href="{{.OrnPreload}}">{{end}}
{{if .Fonts}}<link rel="preconnect" href="https://fonts.googleapis.com"><link rel="preconnect" href="https://fonts.gstatic.com" crossorigin>
<link rel="stylesheet" href="{{.Fonts}}">{{end}}
{{if .CSS}}<link rel="stylesheet" href="{{.CSS}}">{{end}}
{{if .JS}}<link rel="modulepreload" href="{{.JS}}">{{end}}
{{if .ThemeJS}}<link rel="modulepreload" href="{{.ThemeJS}}">{{end}}
<style>html,body{margin:0;background:#F4EFE6;color:#1D1B18}body{min-height:100vh;min-height:100dvh}
.tg-end{min-height:100vh;display:flex;align-items:center;justify-content:center;padding:24px;box-sizing:border-box;font-family:Geist,"DM Sans",system-ui,sans-serif}
.tg-end div{max-width:420px;border-top:1px solid #D9D0C1;padding-top:16px}
.tg-end small{font-family:"Geist Mono","DejaVu Sans Mono",monospace;font-size:12px;color:#A8462A}
.tg-end h1{font-family:"Instrument Serif","Crimson Text",serif;font-weight:400;font-size:56px;line-height:.95;margin:12px 0}
.tg-end p{font-size:15px;line-height:24px;color:#5E574D}
.tg-boot{min-height:100vh}</style>
</head>
<body>
{{if .Expired}}<main class="tg-end"><div><small>Terima kasih</small><h1>{{.Couple}}</h1><p>Acara sudah berlalu. Terima kasih atas doa, kehadiran, dan ucapan yang telah Anda kirimkan.</p><p style="font-size:12px">Dibuat dengan Lirasa</p></div></main>
{{else if .PreviewEnded}}<main class="tg-end"><div><small>Pratinjau berakhir</small><h1>{{.Couple}}</h1><p>Link pratinjau gratis hanya aktif 3 hari. Pemilik undangan dapat mengaktifkannya dari dashboard.</p></div></main>
{{else if .Locked}}<main class="tg-end"><div><small>Undangan pernikahan</small><h1>{{.Couple}}</h1><p>Undangan ini hanya bisa dibuka lewat link pribadi yang dikirim mempelai kepada Anda.</p><p style="font-size:12px">Dibuat dengan Lirasa</p></div></main>
{{else}}<div id="root" class="tg-boot" data-theme="{{.Theme}}" data-js="{{.ThemeJS}}"></div>
<noscript><main class="tg-end"><div><small>Undangan</small><h1>{{.Couple}}</h1><p>{{.DateLine}}</p><p>Aktifkan JavaScript untuk membuka undangan lengkap.</p></div></main></noscript>
<script id="tg-data" type="application/json">{{.Data}}</script>
<script type="module" src="{{.JS}}"></script>{{end}}
</body>
</html>`))

// ---------- SEO teknis ----------

func (a *App) sitemap(w http.ResponseWriter, r *http.Request) {
	base := a.Cfg.PublicURL
	static := []string{"/", "/harga", "/tema", "/blog", "/undangan-pernikahan-digital", "/kontak", "/kebijakan-privasi", "/syarat-ketentuan", "/kebijakan-refund"}
	seen := map[string]bool{}
	for _, u := range static {
		seen[u] = true
	}
	var more []string
	add := func(u string) {
		if !seen[u] {
			seen[u] = true
			more = append(more, u)
		}
	}
	// Halaman tema dan blog yang benar-benar ada di hasil prerender, ditambah tema aktif di registry.
	for _, dir := range []string{"tema", "blog"} {
		if entries, err := fs.ReadDir(a.Files.Web, dir); err == nil {
			for _, e := range entries {
				if e.IsDir() {
					add("/" + dir + "/" + e.Name())
				}
			}
		}
	}
	if ts, err := a.Store.ListThemes(r.Context(), false); err == nil {
		for _, t := range ts {
			if t.Active {
				add("/tema/" + t.Slug)
			}
		}
	}
	// Undangan yang dipilih pasangan untuk tampil di Google.
	if invs, err := a.Store.ListInvitations(r.Context(), ""); err == nil {
		for _, i := range invs {
			if i.Indexable && i.Status == domain.StatusActive {
				add("/" + i.Slug)
			}
		}
	}
	sort.Strings(more)
	urls := append(static, more...)
	// Tanpa <lastmod>: tanggal yang selalu "hari ini" membuat Google mengabaikan lastmod.
	w.Header().Set("Content-Type", "application/xml; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=3600")
	fmt.Fprint(w, `<?xml version="1.0" encoding="UTF-8"?>`+"\n"+`<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">`+"\n")
	for _, u := range urls {
		fmt.Fprintf(w, "  <url><loc>%s%s</loc></url>\n", base, u)
	}
	fmt.Fprint(w, "</urlset>\n")
}

func (a *App) robots(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	fmt.Fprintf(w, "User-agent: *\nAllow: /\nDisallow: /app\nDisallow: /api\nDisallow: /dev\nDisallow: /*?to=\nDisallow: /*&to=\n\nSitemap: %s/sitemap.xml\n", a.Cfg.PublicURL)
}

// ---------- Simulator iPaymu (IPAYMU_MODE=fake) ----------

var fakeTpl = template.Must(template.New("f").Parse(`<!doctype html><html lang="id"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>Simulator iPaymu</title>
<style>body{margin:0;font-family:"DM Sans",system-ui,sans-serif;background:#EEF1F5;color:#1c2430}.w{max-width:420px;margin:0 auto;padding:24px}
.c{background:#fff;border:1px solid #d6dbe3;border-radius:8px;padding:20px;margin-top:12px}.b{font-size:12px;letter-spacing:.08em;text-transform:uppercase;color:#6b7686}
h1{font-size:18px;margin:0 0 4px}.amt{font-size:32px;font-weight:700;margin:8px 0}.q{width:180px;height:180px;margin:16px auto;background:
repeating-conic-gradient(#1c2430 0 25%,#fff 0 50%) 0 0/24px 24px;border:8px solid #fff;outline:1px solid #d6dbe3}
button{width:100%;height:48px;border:0;border-radius:6px;background:#0b63ce;color:#fff;font:inherit;font-weight:600;font-size:15px;margin-top:8px;cursor:pointer}
button.s{background:#fff;color:#1c2430;border:1px solid #d6dbe3}.n{font-size:12px;color:#6b7686;margin-top:12px;line-height:18px}</style></head>
<body><div class="w"><div class="b">Sandbox · simulator lokal</div><h1>Pembayaran QRIS</h1>
<div class="c"><div class="b">Ref {{.ReferenceID}}</div><div class="amt">Rp{{.AmountFmt}}</div><div class="q" aria-label="QR contoh"></div>
<div class="b" style="text-align:center">Status: {{.StatusDesc}}</div>
<form method="post"><button name="act" value="pay">Simulasikan bayar berhasil</button><button class="s" name="act" value="expire">Simulasikan kedaluwarsa</button></form>
<p class="n">Halaman ini hanya ada di mode IPAYMU_MODE=fake. Tombol di atas mengubah status transaksi lalu mengirim callback ke /api/v1/webhooks/ipaymu, persis seperti iPaymu. Backend tetap mengecek ulang status lewat API cek transaksi.</p></div></div></body></html>`))

func rupiah(n int) string {
	s := fmt.Sprint(n)
	var out []byte
	for i := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			out = append(out, '.')
		}
		out = append(out, s[i])
	}
	return string(out)
}

func (a *App) fakePayPage(w http.ResponseWriter, r *http.Request) {
	t, ok := a.Fake.Get(r.PathValue("id"))
	if !ok {
		a.notFound(w)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_ = fakeTpl.Execute(w, map[string]any{"ReferenceID": t.ReferenceID, "AmountFmt": rupiah(t.Amount), "StatusDesc": t.StatusDesc})
}

func (a *App) fakePay(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	t, ok := a.Fake.Get(id)
	if !ok {
		a.notFound(w)
		return
	}
	code := "1"
	if r.FormValue("act") == "expire" {
		a.Fake.SetStatus(id, -2)
		code = "-2"
	} else {
		a.Fake.SetStatus(id, 1)
	}
	cb := &payment.Callback{TrxID: id, SID: "SID-" + id, ReferenceID: t.ReferenceID, Status: map[string]string{"1": "berhasil", "-2": "expired"}[code], StatusCode: code, Amount: fmt.Sprint(t.Amount)}
	raw, _ := json.Marshal(cb)
	if err := a.Pay.HandleCallback(r.Context(), cb, raw); err != nil {
		a.Log.Error("fake callback", "err", err)
	}
	http.Redirect(w, r, "/app/bayar/"+t.ReferenceID, http.StatusSeeOther)
}

// ---------- Simulator Midtrans (MIDTRANS_MODE=fake) ----------

var fakeMidtransTpl = template.Must(template.New("m").Parse(`<!doctype html><html lang="id"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>Simulator Midtrans</title>
<style>body{margin:0;font-family:"DM Sans",system-ui,sans-serif;background:#EEF1F5;color:#1c2430}.w{max-width:420px;margin:0 auto;padding:24px}
.c{background:#fff;border:1px solid #d6dbe3;border-radius:8px;padding:20px;margin-top:12px}.b{font-size:12px;letter-spacing:.08em;text-transform:uppercase;color:#6b7686}
h1{font-size:18px;margin:0 0 4px}.amt{font-size:32px;font-weight:700;margin:8px 0}
button{width:100%;height:48px;border:0;border-radius:6px;background:#0b63ce;color:#fff;font:inherit;font-weight:600;font-size:15px;margin-top:8px;cursor:pointer}
button.s{background:#fff;color:#1c2430;border:1px solid #d6dbe3}.n{font-size:12px;color:#6b7686;margin-top:12px;line-height:18px}</style></head>
<body><div class="w"><div class="b">Sandbox · simulator lokal</div><h1>Midtrans Snap</h1>
<div class="c"><div class="b">Order {{.ReferenceID}}</div><div class="amt">Rp{{.AmountFmt}}</div>
<form method="post"><button name="act" value="settlement">Simulasikan bayar berhasil</button><button class="s" name="act" value="pending">Simulasikan pending</button><button class="s" name="act" value="expire">Simulasikan kedaluwarsa</button></form>
<p class="n">Halaman ini hanya ada di mode MIDTRANS_MODE=fake. Tombol di atas mengubah status lalu mengirim notifikasi bertanda tangan ke /api/v1/webhooks/midtrans. Backend tetap mengecek ulang lewat GET Status.</p></div></div></body></html>`))

func (a *App) fakeMidtransPage(w http.ResponseWriter, r *http.Request) {
	ref := r.PathValue("ref")
	amt, ok := a.FakeMidtrans.Created(ref)
	if !ok {
		a.notFound(w)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_ = fakeMidtransTpl.Execute(w, map[string]any{"ReferenceID": ref, "AmountFmt": rupiah(amt)})
}

func (a *App) fakeMidtransPay(w http.ResponseWriter, r *http.Request) {
	ref := r.PathValue("ref")
	if _, ok := a.FakeMidtrans.Created(ref); !ok {
		a.notFound(w)
		return
	}
	act := r.FormValue("act")
	if act != "expire" && act != "pending" {
		act = "settlement"
	}
	fraud := ""
	if act == "settlement" {
		fraud = "accept"
	}
	n := a.FakeMidtrans.SetStatus(ref, act, fraud)
	raw, _ := json.Marshal(n)
	if _, err := a.Pay.HandleMidtransNotification(r.Context(), raw); err != nil {
		a.Log.Error("fake notifikasi midtrans", "err", err)
	}
	http.Redirect(w, r, "/app/bayar/"+ref+"?order_id="+ref, http.StatusSeeOther)
}

// ---------- Simulator Tripay (TRIPAY_MODE=fake) ----------

func (a *App) fakeTripayPage(w http.ResponseWriter, r *http.Request) {
	t, ok := a.FakeTripay.Get(r.PathValue("ref"))
	if !ok {
		a.notFound(w)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	// Tampilan sama dengan simulator iPaymu: tombol bayar dan kedaluwarsa mengirim callback bertanda tangan.
	_ = fakeTpl.Execute(w, map[string]any{"ReferenceID": t.MerchantRef, "AmountFmt": rupiah(t.Amount), "StatusDesc": "Tripay " + t.Status})
}

func (a *App) fakeTripayPay(w http.ResponseWriter, r *http.Request) {
	ref := r.PathValue("ref")
	t, ok := a.FakeTripay.Get(ref)
	if !ok {
		a.notFound(w)
		return
	}
	status := "PAID"
	if r.FormValue("act") == "expire" {
		status = "EXPIRED"
	}
	raw, sig := a.FakeTripay.SetStatus(ref, status)
	if _, err := a.Pay.HandleTripayCallback(r.Context(), raw, sig, "payment_status"); err != nil {
		a.Log.Error("fake callback tripay", "err", err)
	}
	http.Redirect(w, r, "/app/bayar/"+t.MerchantRef, http.StatusSeeOther)
}

// /dev/themes: ketiga tema dengan data contoh (Prompt 3).
func (a *App) devThemes(w http.ResponseWriter, r *http.Request) {
	if !a.Cfg.Dev() {
		a.notFound(w)
		return
	}
	serveFS(w, r, a.Files.Invite, "dev-themes.html")
}

// themePreview: gambar pratinjau link untuk tema. Utamakan og/tema/{slug}.jpg (1200x630, JPG agar
// terbaca semua aplikasi chat), lalu pratinjau/{slug}.webp. Kosong bila tema tidak punya gambar.
func (a *App) themePreview(slug string) (url, typ string, w, h int) {
	if slug == "" || strings.ContainsAny(slug, "/\\.") {
		return "", "", 0, 0
	}
	for _, c := range []struct {
		name, typ string
		w, h      int
	}{{"og/tema/" + slug + ".jpg", "image/jpeg", 1200, 630}, {"pratinjau/" + slug + ".webp", "image/webp", 480, 1039}} {
		if st, err := fs.Stat(a.Files.Web, c.name); err == nil && !st.IsDir() {
			return a.Cfg.PublicURL + "/" + c.name, c.typ, c.w, c.h
		}
	}
	return "", "", 0, 0
}
