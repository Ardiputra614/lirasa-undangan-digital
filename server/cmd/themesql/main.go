// themesql mencetak SQL upsert registry tema bawaan (dipakai untuk migrasi 00003).
// go run ./cmd/themesql > db/migrations/00003_theme_registry.sql
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"undangan-niskala/server/internal/themes"
)

func q(s string) string { return "'" + strings.ReplaceAll(s, "'", "''") + "'" }

func main() {
	if len(os.Args) > 1 && os.Args[1] == "-ornaments" {
		ornamentSQL()
		return
	}
	if len(os.Args) > 2 && os.Args[1] == "-add" {
		addSQL(strings.Split(os.Args[2], ","))
		return
	}
	if len(os.Args) > 1 && os.Args[1] == "-json" {
		b, _ := json.MarshalIndent(themes.Defaults, "", "  ")
		fmt.Println(string(b))
		return
	}
	fmt.Println(`-- +goose Up
-- Registry tema: tema dikelola dari panel admin. "layout" = komponen React di packages/themes/src/layouts/.
ALTER TABLE themes
  ADD COLUMN layout text NOT NULL DEFAULT 'majalah',
  ADD COLUMN description text NOT NULL DEFAULT '',
  ADD COLUMN palettes jsonb NOT NULL DEFAULT '[]'::jsonb,
  ADD COLUMN default_palette text NOT NULL DEFAULT '',
  ADD COLUMN sort int NOT NULL DEFAULT 100,
  ADD COLUMN updated_at timestamptz NOT NULL DEFAULT now();`)
	fmt.Println()
	for _, t := range themes.Defaults {
		pal, _ := json.Marshal(t.Palettes)
		fmt.Printf("INSERT INTO themes (slug, name, collection, tier, layout, description, palettes, default_palette, sort, is_active)\nVALUES (%s, %s, %s, %s, %s, %s, %s::jsonb, %s, %d, true)\nON CONFLICT (slug) DO UPDATE SET name=EXCLUDED.name, collection=EXCLUDED.collection, tier=EXCLUDED.tier, layout=EXCLUDED.layout,\n  description=EXCLUDED.description, palettes=EXCLUDED.palettes, default_palette=EXCLUDED.default_palette, sort=EXCLUDED.sort;\n",
			q(t.Slug), q(t.Name), q(t.Collection), q(t.Tier), q(t.Layout), q(t.Description), q(string(pal)), q(t.Palettes[0].Key), t.Sort)
	}
	fmt.Println(`
-- +goose Down
ALTER TABLE themes DROP COLUMN layout, DROP COLUMN description, DROP COLUMN palettes,
  DROP COLUMN default_palette, DROP COLUMN sort, DROP COLUMN updated_at;`)
}

// addSQL: migrasi untuk tema bawaan baru (go run ./cmd/themesql -add a,b,c > db/migrations/0000N_x.sql).
// Tidak menimpa tema yang sudah diubah admin (ON CONFLICT DO NOTHING).
func addSQL(slugs []string) {
	fmt.Println("-- +goose Up\n-- Koleksi Klasik: Botanikal, Mewah, Kawung Emas (ornamen dibundel lokal, slot registry kosong).")
	want := map[string]bool{}
	for _, s := range slugs {
		want[s] = true
	}
	for _, t := range themes.Defaults {
		if !want[t.Slug] {
			continue
		}
		pal, _ := json.Marshal(t.Palettes)
		fmt.Printf("INSERT INTO themes (slug, name, collection, tier, layout, description, palettes, default_palette, sort, is_active)\nVALUES (%s, %s, %s, %s, %s, %s, %s::jsonb, %s, %d, true)\nON CONFLICT (slug) DO NOTHING;\n",
			q(t.Slug), q(t.Name), q(t.Collection), q(t.Tier), q(t.Layout), q(t.Description), q(string(pal)), q(t.DefaultPalette), t.Sort)
	}
	fmt.Println("\n-- +goose Down")
	q2 := make([]string, len(slugs))
	for i, s := range slugs {
		q2[i] = q(s)
	}
	fmt.Printf("DELETE FROM themes WHERE slug IN (%s) AND NOT EXISTS (SELECT 1 FROM invitations i WHERE i.theme_id = themes.id);\n", strings.Join(q2, ", "))
}
