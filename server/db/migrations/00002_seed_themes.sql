-- +goose Up
INSERT INTO themes (slug, name, collection, tier) VALUES
  ('majalah',   'Majalah',   'kertas',    'essentials'),
  ('surat',     'Surat',     'kertas',    'essentials'),
  ('koran',     'Koran',     'kertas',    'signature'),
  ('kawung',    'Kawung',    'nusantara', 'essentials'),
  ('parang',    'Parang',    'nusantara', 'signature'),
  ('tenun',     'Tenun',     'nusantara', 'signature'),
  ('tiket',     'Tiket',     'arsip',     'essentials'),
  ('kartu-pos', 'Kartu Pos', 'arsip',     'essentials');

-- +goose Down
DELETE FROM themes;
