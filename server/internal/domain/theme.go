package domain

import (
	"errors"
	"fmt"
	"regexp"
	"time"
)

// Theme adalah entri registry tema. "Layout" menunjuk komponen React di
// packages/themes/src/layouts/ (mis. botanikal, mewah, pawiwahan). Banyak tema boleh
// memakai layout yang sama dengan palet, nama, dan tier berbeda, jadi tema baru
// bisa ditambah dari panel admin tanpa menulis kode.
type Theme struct {
	Slug           string    `json:"slug"`
	Name           string    `json:"name"`
	Collection     string    `json:"collection"`
	Tier           string    `json:"tier"` // tidak dipakai lagi: harga dan batasan ada di paket
	Layout         string    `json:"layout"`
	Description    string    `json:"description"`
	Palettes       []Palette `json:"palettes"`
	DefaultPalette string    `json:"default_palette"`
	Active         bool      `json:"active"`
	// Ornaments: slot -> URL gambar ornamen foto (PNG/WebP transparan di Cloudinary).
	// Slot kosong = layout memakai ornamen SVG bawaannya.
	Ornaments map[string]string `json:"ornaments,omitempty"`
	Sort      int               `json:"sort"`
	UpdatedAt time.Time         `json:"updated_at"`
	InUse     int               `json:"in_use,omitempty"` // diisi untuk admin
}

type Palette struct {
	Key   string            `json:"key"`
	Label string            `json:"label"`
	Vars  map[string]string `json:"vars"` // CSS variable -> warna
}

var (
	reSlug   = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
	reVar    = regexp.MustCompile(`^--[a-z][a-z0-9-]{0,30}$`)
	reColor  = regexp.MustCompile(`^(#[0-9a-fA-F]{3,8}|rgba?\([0-9., %]+\))$`)
	ErrTheme = errors.New("tema tidak valid")
	reOrnURL = regexp.MustCompile(`^https://res\.cloudinary\.com/[a-z0-9_-]+/image/upload/[A-Za-z0-9_,:./%-]+$`)
	ErrInUse = errors.New("tema masih dipakai undangan; nonaktifkan saja")
)

// OrnamentSlots: posisi ornamen foto yang dikenali semua layout.
var OrnamentSlots = map[string]bool{"cover_main": true, "cover_accent": true, "divider": true, "closing": true}

// Validate memeriksa entri tema. layouts = daftar layout yang benar-benar ada di build frontend.
func (t *Theme) Validate(layouts []string) error {
	if !reSlug.MatchString(t.Slug) || len(t.Slug) > 40 {
		return fmt.Errorf("%w: slug hanya huruf kecil, angka, dan tanda hubung", ErrTheme)
	}
	if t.Name == "" || len(t.Name) > 60 {
		return fmt.Errorf("%w: nama wajib diisi (maks. 60 karakter)", ErrTheme)
	}
	if t.Tier == "" {
		t.Tier = "essentials"
	}
	ok := false
	for _, l := range layouts {
		ok = ok || l == t.Layout
	}
	if !ok {
		return fmt.Errorf("%w: layout %q tidak tersedia di build frontend", ErrTheme, t.Layout)
	}
	if len(t.Palettes) == 0 || len(t.Palettes) > 8 {
		return fmt.Errorf("%w: perlu 1 sampai 8 palet", ErrTheme)
	}
	seen := map[string]bool{}
	for _, p := range t.Palettes {
		if !reSlug.MatchString(p.Key) || seen[p.Key] || p.Label == "" {
			return fmt.Errorf("%w: kunci/label palet %q tidak valid atau ganda", ErrTheme, p.Key)
		}
		seen[p.Key] = true
		for k, v := range p.Vars {
			// Hanya variabel CSS dan nilai warna: mencegah injeksi CSS lewat inline style.
			if !reVar.MatchString(k) || !reColor.MatchString(v) {
				return fmt.Errorf("%w: palet %s: %s: %s bukan warna yang valid", ErrTheme, p.Key, k, v)
			}
		}
	}
	for slot, u := range t.Ornaments {
		if !OrnamentSlots[slot] {
			return fmt.Errorf("%w: slot ornamen %q tidak dikenal", ErrTheme, slot)
		}
		if u == "" {
			delete(t.Ornaments, slot)
			continue
		}
		if !reOrnURL.MatchString(u) || len(u) > 400 {
			return fmt.Errorf("%w: ornamen %s harus URL https://res.cloudinary.com/...", ErrTheme, slot)
		}
	}
	if !seen[t.DefaultPalette] {
		t.DefaultPalette = t.Palettes[0].Key
	}
	return nil
}

// PaletteVars mengembalikan variabel CSS untuk palet terpilih (atau default).
func (t *Theme) PaletteVars(key string) (string, map[string]string) {
	for _, p := range t.Palettes {
		if p.Key == key {
			return p.Key, p.Vars
		}
	}
	for _, p := range t.Palettes {
		if p.Key == t.DefaultPalette {
			return p.Key, p.Vars
		}
	}
	if len(t.Palettes) > 0 {
		return t.Palettes[0].Key, t.Palettes[0].Vars
	}
	return "", nil
}
