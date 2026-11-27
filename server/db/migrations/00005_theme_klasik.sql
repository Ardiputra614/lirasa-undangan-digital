-- +goose Up
-- Koleksi Klasik: Botanikal, Mewah, Kawung Emas (ornamen dibundel lokal, slot registry kosong).
INSERT INTO themes (slug, name, collection, tier, layout, description, palettes, default_palette, sort, is_active)
VALUES ('botanikal', 'Botanikal', 'Klasik', 'essentials', 'botanikal', 'Krem dan hijau sage, bunga cat air di sudut, kelopak berjatuhan di sampul.', '[{"key":"sage","label":"Sage","vars":{}},{"key":"dusty-blue","label":"Biru Debu","vars":{"--bg":"#F1F3F4","--card":"#FAFBFB","--gold":"#A07D3B","--ink":"#28323A","--leaf":"#DFE7EC","--line":"#D3DADF","--muted":"#4E5A63","--sage":"#4F6B80","--sage-d":"#3A5163"}},{"key":"terakota","label":"Terakota","vars":{"--bg":"#F7EFE6","--card":"#FCF7F1","--gold":"#8F6B2B","--ink":"#3A2A22","--leaf":"#F0E0D2","--line":"#E3D2C1","--muted":"#5E4B40","--sage":"#A0583B","--sage-d":"#7F4329"}}]'::jsonb, 'sage', 1, true)
ON CONFLICT (slug) DO NOTHING;
INSERT INTO themes (slug, name, collection, tier, layout, description, palettes, default_palette, sort, is_active)
VALUES ('mewah', 'Mewah', 'Klasik', 'signature', 'mewah', 'Marmer putih, hitam dan emas, huruf Bodoni, tirai marmer yang terbelah.', '[{"key":"emas","label":"Hitam Emas","vars":{}},{"key":"hijau","label":"Zamrud","vars":{"--black":"#0E2A22","--gold":"#8A6A2F","--gold-l":"#E8D29A","--gold-m":"#D9BE7E"}}]'::jsonb, 'emas', 2, true)
ON CONFLICT (slug) DO NOTHING;
INSERT INTO themes (slug, name, collection, tier, layout, description, palettes, default_palette, sort, is_active)
VALUES ('kawung-emas', 'Kawung Emas', 'Klasik', 'signature', 'pawiwahan', 'Biru tua dan emas, motif kawung, gunungan yang membuka panggung, sudut ukir emas.', '[{"key":"navy","label":"Navy Emas","vars":{}},{"key":"marun","label":"Marun Emas","vars":{"--line":"#6A3A44","--navy":"#33121A","--navy2":"#3F1820","--navy3":"#4D202A"}},{"key":"zamrud","label":"Zamrud Emas","vars":{"--line":"#3A5E54","--navy":"#0F2A24","--navy2":"#13342C","--navy3":"#1C4237"}}]'::jsonb, 'navy', 3, true)
ON CONFLICT (slug) DO NOTHING;

-- +goose Down
DELETE FROM themes WHERE slug IN ('botanikal', 'mewah', 'kawung-emas') AND NOT EXISTS (SELECT 1 FROM invitations i WHERE i.theme_id = themes.id);
