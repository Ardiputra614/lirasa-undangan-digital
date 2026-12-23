package httpapi

import (
	"context"
	"html"
	"io/fs"
	"net/http"
	"strings"
)

// Halaman /kontak diprerender saat build, padahal kontaknya diisi belakangan di Admin > Pengaturan situs.
// Server mengganti penanda di bawah (ditulis apps/web/src/prerender.tsx) dengan isi pengaturan itu.
const (
	kontakHalaman = "kontak/index.html"
	kontakPenanda = "<p>Alamat kontak sedang disiapkan.</p>"
)

// serveKontak mengembalikan false bila belum ada kontak; halaman statis lalu disajikan apa adanya.
func (a *App) serveKontak(w http.ResponseWriter, r *http.Request) bool {
	isi := a.kontakHTML(r.Context())
	if isi == "" {
		return false
	}
	b, err := fs.ReadFile(a.Files.Web, kontakHalaman)
	if err != nil {
		return false
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	_, _ = w.Write([]byte(strings.Replace(string(b), kontakPenanda, isi, 1)))
	return true
}

func (a *App) kontakHTML(ctx context.Context) string {
	st, err := a.Store.GetSiteSettings(ctx)
	if err != nil || st == nil {
		return ""
	}
	var out strings.Builder
	baris := func(label, teks, href string) {
		out.WriteString("<p>" + label + ": ")
		if href != "" {
			out.WriteString(`<a href="` + html.EscapeString(href) + `">` + html.EscapeString(teks) + "</a>")
		} else {
			out.WriteString(html.EscapeString(teks))
		}
		out.WriteString("</p>")
	}
	if e := strings.TrimSpace(st.ContactEmail); e != "" {
		baris("Email", e, "mailto:"+e)
	}
	if p := strings.TrimSpace(st.ContactPhone); p != "" {
		href := ""
		if n := nomorWA(p); n != "" {
			href = "https://wa.me/" + n
		}
		baris("WhatsApp", p, href)
	}
	if al := strings.TrimSpace(st.ContactAddress); al != "" {
		baris("Alamat", al, "")
	}
	return out.String()
}

// nomorWA mengubah "0812-3456-7890" atau "+62 812..." menjadi bentuk wa.me (62812...). Kosong bila bukan nomor.
func nomorWA(s string) string {
	var d strings.Builder
	for _, c := range s {
		switch {
		case c >= '0' && c <= '9':
			d.WriteRune(c)
		case c == ' ' || c == '-' || c == '+' || c == '(' || c == ')' || c == '.':
		default:
			return ""
		}
	}
	n := d.String()
	if strings.HasPrefix(n, "0") {
		n = "62" + n[1:]
	}
	if len(n) < 9 || len(n) > 15 {
		return ""
	}
	return n
}
