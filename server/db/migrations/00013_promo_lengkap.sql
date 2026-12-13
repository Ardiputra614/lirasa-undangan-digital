-- +goose Up
-- Kode promo lengkap: dikelola superadmin dari panel admin.
-- Kuota NULL = tanpa batas. Kuota yang sudah ada tetap sama artinya (0 tetap tidak bisa dipakai).
ALTER TABLE promo_codes DROP CONSTRAINT IF EXISTS promo_codes_check;
ALTER TABLE promo_codes ALTER COLUMN quota DROP NOT NULL;
ALTER TABLE promo_codes ALTER COLUMN quota DROP DEFAULT;
ALTER TABLE promo_codes
  ADD COLUMN IF NOT EXISTS description    text NOT NULL DEFAULT '',
  ADD COLUMN IF NOT EXISTS active         boolean NOT NULL DEFAULT true,
  ADD COLUMN IF NOT EXISTS max_discount   int,
  ADD COLUMN IF NOT EXISTS min_amount     int NOT NULL DEFAULT 0,
  ADD COLUMN IF NOT EXISTS per_user_limit int,
  ADD COLUMN IF NOT EXISTS packages       text[] NOT NULL DEFAULT '{}',
  ADD COLUMN IF NOT EXISTS created_at     timestamptz NOT NULL DEFAULT now(),
  ADD COLUMN IF NOT EXISTS updated_at     timestamptz NOT NULL DEFAULT now();
-- Data lama: tanggal dibuat diambil dari mulai berlaku, kode jadi huruf besar bila tidak bentrok,
-- dan persen di atas 100 dibatasi 100 agar constraint baru bisa dipasang.
UPDATE promo_codes SET created_at = valid_from, updated_at = valid_from;
UPDATE promo_codes p SET code = upper(p.code)
  WHERE p.code <> upper(p.code)
    AND NOT EXISTS (SELECT 1 FROM promo_codes q WHERE q.id <> p.id AND upper(q.code) = upper(p.code));
UPDATE promo_codes SET value = 100 WHERE kind = 'percent' AND value > 100;
ALTER TABLE promo_codes
  ADD CONSTRAINT promo_codes_quota_check CHECK (quota IS NULL OR (quota >= 0 AND used <= quota)),
  ADD CONSTRAINT promo_codes_max_discount_check CHECK (max_discount IS NULL OR max_discount > 0),
  ADD CONSTRAINT promo_codes_min_amount_check CHECK (min_amount >= 0),
  ADD CONSTRAINT promo_codes_per_user_limit_check CHECK (per_user_limit IS NULL OR per_user_limit > 0),
  ADD CONSTRAINT promo_codes_percent_check CHECK (kind <> 'percent' OR value <= 100);

-- +goose Down
ALTER TABLE promo_codes
  DROP CONSTRAINT IF EXISTS promo_codes_quota_check,
  DROP CONSTRAINT IF EXISTS promo_codes_max_discount_check,
  DROP CONSTRAINT IF EXISTS promo_codes_min_amount_check,
  DROP CONSTRAINT IF EXISTS promo_codes_per_user_limit_check,
  DROP CONSTRAINT IF EXISTS promo_codes_percent_check;
UPDATE promo_codes SET quota = GREATEST(used, 1000000) WHERE quota IS NULL;
ALTER TABLE promo_codes ALTER COLUMN quota SET DEFAULT 0;
ALTER TABLE promo_codes ALTER COLUMN quota SET NOT NULL;
ALTER TABLE promo_codes ADD CONSTRAINT promo_codes_check CHECK (used <= quota);
ALTER TABLE promo_codes
  DROP COLUMN IF EXISTS description,
  DROP COLUMN IF EXISTS active,
  DROP COLUMN IF EXISTS max_discount,
  DROP COLUMN IF EXISTS min_amount,
  DROP COLUMN IF EXISTS per_user_limit,
  DROP COLUMN IF EXISTS packages,
  DROP COLUMN IF EXISTS created_at,
  DROP COLUMN IF EXISTS updated_at;
