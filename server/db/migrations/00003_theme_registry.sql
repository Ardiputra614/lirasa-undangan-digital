-- +goose Up
-- Registry tema: tema dikelola dari panel admin. "layout" = komponen React di packages/themes/src/layouts/.
ALTER TABLE themes
  ADD COLUMN layout text NOT NULL DEFAULT 'majalah',
  ADD COLUMN description text NOT NULL DEFAULT '',
  ADD COLUMN palettes jsonb NOT NULL DEFAULT '[]'::jsonb,
  ADD COLUMN default_palette text NOT NULL DEFAULT '',
  ADD COLUMN sort int NOT NULL DEFAULT 100,
  ADD COLUMN updated_at timestamptz NOT NULL DEFAULT now();

INSERT INTO themes (slug, name, collection, tier, layout, description, palettes, default_palette, sort, is_active)
VALUES ('majalah', 'Majalah', 'Kertas', 'essentials', 'majalah', 'Editorial dan banyak ruang putih, seperti halaman majalah. Ranting melati gambar tangan di sampul.', '[{"key":"kertas","label":"Kertas","vars":{}},{"key":"malam","label":"Malam","vars":{"--accent":"#D9785A","--ink":"#EFE8DC","--leaf":"#4A5640","--line":"#36312A","--muted":"#A79E90","--on":"#171512","--paper":"#171512","--raised":"#211E1A","--sage":"#9DAE8A"}},{"key":"zaitun","label":"Zaitun","vars":{"--accent":"#4F5D2F","--ink":"#1F2119","--leaf":"#B9C29B","--line":"#D3D2C3","--muted":"#575A4C","--on":"#F7F6F0","--paper":"#EEEDE4","--raised":"#F7F6F0","--sage":"#4F5D2F"}}]'::jsonb, 'kertas', 10, true)
ON CONFLICT (slug) DO UPDATE SET name=EXCLUDED.name, collection=EXCLUDED.collection, tier=EXCLUDED.tier, layout=EXCLUDED.layout,
  description=EXCLUDED.description, palettes=EXCLUDED.palettes, default_palette=EXCLUDED.default_palette, sort=EXCLUDED.sort;
INSERT INTO themes (slug, name, collection, tier, layout, description, palettes, default_palette, sort, is_active)
VALUES ('surat', 'Surat', 'Kertas', 'essentials', 'majalah', 'Surat bertinta biru di atas kertas krem, hangat dan personal.', '[{"key":"tinta","label":"Tinta Biru","vars":{"--accent":"#2F4A8A","--ink":"#1E2A44","--leaf":"#C6D0C0","--line":"#D8D2C4","--muted":"#56607A","--on":"#FAF7F0","--paper":"#F3EEE3","--raised":"#FAF7F0","--sage":"#4E6B5C"}},{"key":"sepia","label":"Sepia","vars":{"--accent":"#8A4B2A","--ink":"#3A2A1E","--leaf":"#CBC6A4","--line":"#D7C8B0","--muted":"#6E5A48","--on":"#F8F2E7","--paper":"#EFE6D6","--raised":"#F8F2E7","--sage":"#5E6B45"}}]'::jsonb, 'tinta', 20, true)
ON CONFLICT (slug) DO UPDATE SET name=EXCLUDED.name, collection=EXCLUDED.collection, tier=EXCLUDED.tier, layout=EXCLUDED.layout,
  description=EXCLUDED.description, palettes=EXCLUDED.palettes, default_palette=EXCLUDED.default_palette, sort=EXCLUDED.sort;
INSERT INTO themes (slug, name, collection, tier, layout, description, palettes, default_palette, sort, is_active)
VALUES ('koran', 'Koran', 'Kertas', 'signature', 'majalah', 'Halaman koran 1998: hitam-putih tegas dengan satu merah berita.', '[{"key":"cetak","label":"Cetak","vars":{"--accent":"#B3261E","--ink":"#121212","--leaf":"#D2D4C8","--line":"#CFCBC2","--muted":"#4D4B47","--on":"#FFFFFF","--paper":"#F1EFEA","--raised":"#FAF9F6","--sage":"#3F5A3A"}}]'::jsonb, 'cetak', 30, true)
ON CONFLICT (slug) DO UPDATE SET name=EXCLUDED.name, collection=EXCLUDED.collection, tier=EXCLUDED.tier, layout=EXCLUDED.layout,
  description=EXCLUDED.description, palettes=EXCLUDED.palettes, default_palette=EXCLUDED.default_palette, sort=EXCLUDED.sort;
INSERT INTO themes (slug, name, collection, tier, layout, description, palettes, default_palette, sort, is_active)
VALUES ('kawung', 'Kawung', 'Nusantara Kini', 'essentials', 'nusantara', 'Motif kawung digeometrikan, roncean melati, monogram aksara Jawa.', '[{"key":"indigo","label":"Indigo","vars":{}},{"key":"sogan","label":"Sogan","vars":{"--bg":"#3A2418","--bg2":"#47301F","--cream":"#F3E7D3","--gold":"#D2A960","--leaf":"#6B5A2E","--line":"#5C4330","--muted":"#C2B09A"}},{"key":"hijau","label":"Hijau Daun","vars":{"--bg":"#18302A","--bg2":"#1F3B33","--cream":"#EFE9DA","--gold":"#C9A96E","--leaf":"#3F6B4E","--line":"#34524A","--muted":"#AFB7A6"}}]'::jsonb, 'indigo', 40, true)
ON CONFLICT (slug) DO UPDATE SET name=EXCLUDED.name, collection=EXCLUDED.collection, tier=EXCLUDED.tier, layout=EXCLUDED.layout,
  description=EXCLUDED.description, palettes=EXCLUDED.palettes, default_palette=EXCLUDED.default_palette, sort=EXCLUDED.sort;
INSERT INTO themes (slug, name, collection, tier, layout, description, palettes, default_palette, sort, is_active)
VALUES ('parang', 'Parang', 'Nusantara Kini', 'signature', 'nusantara', 'Cokelat sogan dan emas, semangat parang yang tak putus.', '[{"key":"sogan","label":"Sogan","vars":{"--bg":"#2E1C12","--bg2":"#3B2618","--cream":"#F3E7D3","--gold":"#D6AE62","--leaf":"#6B5A2E","--line":"#5A402C","--muted":"#C2B09A"}}]'::jsonb, 'sogan', 50, true)
ON CONFLICT (slug) DO UPDATE SET name=EXCLUDED.name, collection=EXCLUDED.collection, tier=EXCLUDED.tier, layout=EXCLUDED.layout,
  description=EXCLUDED.description, palettes=EXCLUDED.palettes, default_palette=EXCLUDED.default_palette, sort=EXCLUDED.sort;
INSERT INTO themes (slug, name, collection, tier, layout, description, palettes, default_palette, sort, is_active)
VALUES ('tenun', 'Tenun', 'Nusantara Kini', 'signature', 'nusantara', 'Merah marun tenun ikat dengan benang emas.', '[{"key":"marun","label":"Marun","vars":{"--bg":"#3B1418","--bg2":"#4A1C21","--cream":"#F4E8DC","--gold":"#D9B26A","--leaf":"#5E5A2E","--line":"#64303A","--muted":"#C9AFA6"}}]'::jsonb, 'marun', 60, true)
ON CONFLICT (slug) DO UPDATE SET name=EXCLUDED.name, collection=EXCLUDED.collection, tier=EXCLUDED.tier, layout=EXCLUDED.layout,
  description=EXCLUDED.description, palettes=EXCLUDED.palettes, default_palette=EXCLUDED.default_palette, sort=EXCLUDED.sort;
INSERT INTO themes (slug, name, collection, tier, layout, description, palettes, default_palette, sort, is_active)
VALUES ('tiket', 'Tiket', 'Arsip', 'essentials', 'arsip', 'Swiss dan boarding pass: grid tegas, prangko bunga, cap pos.', '[{"key":"biru","label":"Biru Pos","vars":{}},{"key":"merah","label":"Merah Prangko","vars":{"--accent":"#C8341F"}},{"key":"hijau","label":"Hijau Tiket","vars":{"--accent":"#1E7A4C"}}]'::jsonb, 'biru', 70, true)
ON CONFLICT (slug) DO UPDATE SET name=EXCLUDED.name, collection=EXCLUDED.collection, tier=EXCLUDED.tier, layout=EXCLUDED.layout,
  description=EXCLUDED.description, palettes=EXCLUDED.palettes, default_palette=EXCLUDED.default_palette, sort=EXCLUDED.sort;
INSERT INTO themes (slug, name, collection, tier, layout, description, palettes, default_palette, sort, is_active)
VALUES ('kartu-pos', 'Kartu Pos', 'Arsip', 'essentials', 'arsip', 'Kartu pos dari Bandung: krem, oranye pos, dan cap bergelombang.', '[{"key":"pos","label":"Oranye Pos","vars":{"--accent":"#D2591E","--leaf":"#C3C79F","--paper":"#F2EBDD","--soft":"#E3DACA"}}]'::jsonb, 'pos', 80, true)
ON CONFLICT (slug) DO UPDATE SET name=EXCLUDED.name, collection=EXCLUDED.collection, tier=EXCLUDED.tier, layout=EXCLUDED.layout,
  description=EXCLUDED.description, palettes=EXCLUDED.palettes, default_palette=EXCLUDED.default_palette, sort=EXCLUDED.sort;
INSERT INTO themes (slug, name, collection, tier, layout, description, palettes, default_palette, sort, is_active)
VALUES ('romansa', 'Romansa', 'Romansa', 'essentials', 'romansa', 'Amplop bersegel lilin yang terbuka, lengkung mawar dan peony, nuansa blush.', '[{"key":"blush","label":"Blush","vars":{}},{"key":"lavender","label":"Lavender Kabut","vars":{"--accent":"#8C5A8E","--bg":"#F3EEF3","--bg2":"#FBF8FB","--ink":"#3A2E3D","--leaf":"#A9B79A","--line":"#E2D6E3","--muted":"#776A7A","--rose":"#C9A2CB","--rose-deep":"#8C5A8E"}}]'::jsonb, 'blush', 5, true)
ON CONFLICT (slug) DO UPDATE SET name=EXCLUDED.name, collection=EXCLUDED.collection, tier=EXCLUDED.tier, layout=EXCLUDED.layout,
  description=EXCLUDED.description, palettes=EXCLUDED.palettes, default_palette=EXCLUDED.default_palette, sort=EXCLUDED.sort;
INSERT INTO themes (slug, name, collection, tier, layout, description, palettes, default_palette, sort, is_active)
VALUES ('mawar', 'Mawar', 'Romansa', 'signature', 'romansa', 'Merah mawar tua di atas krem, untuk resepsi malam.', '[{"key":"mawar","label":"Mawar Tua","vars":{"--accent":"#8E1F2F","--bg":"#F6EEE9","--bg2":"#FFFAF6","--ink":"#3B1A1F","--leaf":"#7E9270","--line":"#E8D5D0","--muted":"#7A5A5E","--rose":"#C4455A","--rose-deep":"#8E1F2F"}}]'::jsonb, 'mawar', 6, true)
ON CONFLICT (slug) DO UPDATE SET name=EXCLUDED.name, collection=EXCLUDED.collection, tier=EXCLUDED.tier, layout=EXCLUDED.layout,
  description=EXCLUDED.description, palettes=EXCLUDED.palettes, default_palette=EXCLUDED.default_palette, sort=EXCLUDED.sort;
INSERT INTO themes (slug, name, collection, tier, layout, description, palettes, default_palette, sort, is_active)
VALUES ('senja', 'Senja', 'Romansa', 'essentials', 'romansa', 'Peach dan jingga senja, hangat untuk acara sore di taman.', '[{"key":"peach","label":"Peach","vars":{"--accent":"#C0583A","--bg":"#FBF0E8","--bg2":"#FFF8F2","--ink":"#3D2418","--leaf":"#9BAA82","--line":"#EFD9CB","--muted":"#7D6152","--rose":"#F0A585","--rose-deep":"#C0583A"}}]'::jsonb, 'peach', 7, true)
ON CONFLICT (slug) DO UPDATE SET name=EXCLUDED.name, collection=EXCLUDED.collection, tier=EXCLUDED.tier, layout=EXCLUDED.layout,
  description=EXCLUDED.description, palettes=EXCLUDED.palettes, default_palette=EXCLUDED.default_palette, sort=EXCLUDED.sort;

-- +goose Down
ALTER TABLE themes DROP COLUMN layout, DROP COLUMN description, DROP COLUMN palettes,
  DROP COLUMN default_palette, DROP COLUMN sort, DROP COLUMN updated_at;
