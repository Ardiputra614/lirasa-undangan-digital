-- +goose Up
-- Login email + kata sandi (bcrypt) dengan verifikasi kode lewat email.
ALTER TABLE users
  ADD COLUMN password_hash text NOT NULL DEFAULT '',
  ADD COLUMN email_verified boolean NOT NULL DEFAULT false;
UPDATE users SET email = lower(email) WHERE email IS NOT NULL;
CREATE UNIQUE INDEX IF NOT EXISTS users_email_lower_key ON users (lower(email)) WHERE email IS NOT NULL;

-- +goose Down
DROP INDEX IF EXISTS users_email_lower_key;
ALTER TABLE users DROP COLUMN email_verified, DROP COLUMN password_hash;
