-- +goose Up
-- Versi sesi per pengguna: naik saat logout dan ganti kata sandi, sehingga cookie lama langsung tidak berlaku.
ALTER TABLE users ADD COLUMN IF NOT EXISTS session_version integer NOT NULL DEFAULT 0;

-- +goose Down
ALTER TABLE users DROP COLUMN IF EXISTS session_version;
