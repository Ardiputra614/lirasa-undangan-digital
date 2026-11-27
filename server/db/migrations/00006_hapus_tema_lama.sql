-- +goose Up
-- Tema lama (layout Majalah, Nusantara, Arsip) dihapus. Undangan yang masih memakainya
-- dipindah ke tema Klasik terdekat dulu, lalu temanya dihapus.
UPDATE invitations SET theme_id = (SELECT id FROM themes WHERE slug = 'botanikal')
  WHERE theme_id IN (SELECT id FROM themes WHERE slug IN ('majalah', 'surat', 'koran', 'tiket', 'kartu-pos'));
UPDATE invitations SET theme_id = (SELECT id FROM themes WHERE slug = 'kawung-emas')
  WHERE theme_id IN (SELECT id FROM themes WHERE slug IN ('kawung', 'parang', 'tenun'));
DELETE FROM themes WHERE slug IN ('majalah', 'surat', 'koran', 'kawung', 'parang', 'tenun', 'tiket', 'kartu-pos');
ALTER TABLE themes ALTER COLUMN layout SET DEFAULT 'botanikal';

-- +goose Down
-- Tidak dikembalikan otomatis (isi tema lama ada di migrasi 00002–00004).
ALTER TABLE themes ALTER COLUMN layout SET DEFAULT 'majalah';
