-- +goose Up
-- Tema romansa, mawar, senja (layout romansa) dihapus. Undangan yang memakainya dipindah dulu.
UPDATE invitations SET theme_id = (SELECT id FROM themes WHERE slug = 'botanikal'), palette = 'sage'
  WHERE theme_id IN (SELECT id FROM themes WHERE slug IN ('romansa', 'mawar', 'senja'));
DELETE FROM themes WHERE slug IN ('romansa', 'mawar', 'senja');

-- +goose Down
-- Tidak dikembalikan otomatis (isi tema ada di migrasi 00003 dan 00004).
SELECT 1;
