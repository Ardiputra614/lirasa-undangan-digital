// Package themes berisi registry tema bawaan: koleksi Klasik (Botanikal, Mewah, Kawung Emas).
// Di produksi, isi awal ini dimasukkan lewat migrasi (00003–00006); setelahnya dikelola dari panel admin.
package themes

import "undangan-niskala/server/internal/domain"

type V = map[string]string

func p(key, label string, vars V) domain.Palette {
	return domain.Palette{Key: key, Label: label, Vars: vars}
}

var Defaults = []domain.Theme{}

func init() {
	Defaults = append(Defaults,
		// Koleksi Klasik — mengikuti tiga template referensi (botanikal, marmer-emas, navy-emas kawung).
		// Ornamen dari Cloudinary (tandang/klasik/*, lihat ORNAMENT_BASE), slot ornamen registry tidak dipakai.
		domain.Theme{Slug: "botanikal", Name: "Botanikal", Collection: "Klasik", Tier: "essentials", Layout: "botanikal", Sort: 1, Active: true,
			Description: "Krem dan hijau sage, bunga cat air di sudut, kelopak berjatuhan di sampul.",
			Palettes: []domain.Palette{p("sage", "Sage", V{}),
				p("dusty-blue", "Biru Debu", V{"--bg": "#F1F3F4", "--card": "#FAFBFB", "--ink": "#28323A", "--muted": "#4E5A63", "--sage": "#4F6B80", "--sage-d": "#3A5163", "--leaf": "#DFE7EC", "--line": "#D3DADF", "--gold": "#A07D3B"}),
				p("terakota", "Terakota", V{"--bg": "#F7EFE6", "--card": "#FCF7F1", "--ink": "#3A2A22", "--muted": "#5E4B40", "--sage": "#A0583B", "--sage-d": "#7F4329", "--leaf": "#F0E0D2", "--line": "#E3D2C1", "--gold": "#8F6B2B"})}},
		domain.Theme{Slug: "mewah", Name: "Mewah", Collection: "Klasik", Tier: "essentials", Layout: "mewah", Sort: 2, Active: true,
			Description: "Marmer putih, hitam dan emas, huruf Bodoni, tirai marmer yang terbelah.",
			Palettes: []domain.Palette{p("emas", "Hitam Emas", V{}),
				p("hijau", "Zamrud", V{"--black": "#0E2A22", "--gold": "#8A6A2F", "--gold-l": "#E8D29A", "--gold-m": "#D9BE7E"})}},
		domain.Theme{Slug: "kawung-emas", Name: "Kawung Emas", Collection: "Klasik", Tier: "signature", Layout: "pawiwahan", Sort: 3, Active: true,
			Description: "Biru tua dan emas, motif kawung, gunungan yang membuka panggung, sudut ukir emas.",
			Palettes: []domain.Palette{p("navy", "Navy Emas", V{}),
				p("marun", "Marun Emas", V{"--navy": "#33121A", "--navy2": "#3F1820", "--navy3": "#4D202A", "--line": "#6A3A44"}),
				p("zamrud", "Zamrud Emas", V{"--navy": "#0F2A24", "--navy2": "#13342C", "--navy3": "#1C4237", "--line": "#3A5E54"})}},
	)
	for i := range Defaults {
		if Defaults[i].DefaultPalette == "" {
			Defaults[i].DefaultPalette = Defaults[i].Palettes[0].Key
		}
	}
}

// KnownLayouts dipakai bila manifest build frontend belum ada (mis. saat test).
var KnownLayouts = []string{"botanikal", "mewah", "pawiwahan"}
