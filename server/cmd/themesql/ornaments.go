package main

import (
	"encoding/json"
	"fmt"

	"undangan-niskala/server/internal/themes"
)

// ornamentSQL mencetak migrasi 00004 (kolom ornaments + isi bawaan).
func ornamentSQL() {
	fmt.Println("-- +goose Up\n-- Ornamen foto per tema (slot -> URL Cloudinary). Kosong = ornamen SVG bawaan layout.\nALTER TABLE themes ADD COLUMN ornaments jsonb NOT NULL DEFAULT '{}'::jsonb;")
	for _, t := range themes.Defaults {
		if len(t.Ornaments) == 0 {
			continue
		}
		b, _ := json.Marshal(t.Ornaments)
		fmt.Printf("UPDATE themes SET ornaments = %s::jsonb WHERE slug = %s;\n", q(string(b)), q(t.Slug))
	}
	fmt.Println("\n-- +goose Down\nALTER TABLE themes DROP COLUMN ornaments;")
}
