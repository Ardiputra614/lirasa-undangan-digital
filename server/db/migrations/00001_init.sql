-- +goose Up
-- +goose StatementBegin
CREATE EXTENSION IF NOT EXISTS pgcrypto;

-- customer = klien yang memesan paket undangan; superadmin = pemilik platform (refund, kelola role).
CREATE TYPE user_role AS ENUM ('customer', 'reseller', 'admin', 'superadmin');
CREATE TYPE auth_provider AS ENUM ('google', 'otp');
CREATE TYPE invitation_status AS ENUM ('draft', 'pending_payment', 'active', 'expired', 'archived');
CREATE TYPE package_code AS ENUM ('coba', 'esensial', 'signature', 'atelier', 'acara', 'kantor');
CREATE TYPE order_status AS ENUM ('pending', 'paid', 'expired', 'failed', 'refunded');
CREATE TYPE rsvp_status AS ENUM ('hadir', 'tidak', 'ragu');
CREATE TYPE promo_kind AS ENUM ('percent', 'nominal');

CREATE TABLE users (
  id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  email        text UNIQUE,
  phone        text UNIQUE,
  name         text NOT NULL DEFAULT '',
  role         user_role NOT NULL DEFAULT 'customer',
  created_at   timestamptz NOT NULL DEFAULT now(),
  deleted_at   timestamptz
);

CREATE TABLE auth_identities (
  id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id      uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  provider     auth_provider NOT NULL,
  subject      text NOT NULL,
  created_at   timestamptz NOT NULL DEFAULT now(),
  UNIQUE (provider, subject)
);

CREATE TABLE themes (
  id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  slug           text NOT NULL UNIQUE,
  name           text NOT NULL,
  collection     text NOT NULL,
  tier           text NOT NULL DEFAULT 'essentials',
  version        int  NOT NULL DEFAULT 1,
  schema_version int  NOT NULL DEFAULT 1,
  is_active      boolean NOT NULL DEFAULT true
);

CREATE TABLE invitations (
  id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id      uuid REFERENCES users(id) ON DELETE SET NULL,
  slug         text NOT NULL UNIQUE,
  theme_id     uuid NOT NULL REFERENCES themes(id),
  palette      text NOT NULL DEFAULT 'default',
  status       invitation_status NOT NULL DEFAULT 'draft',
  package      package_code NOT NULL DEFAULT 'coba',
  content      jsonb NOT NULL DEFAULT '{}'::jsonb,
  settings     jsonb NOT NULL DEFAULT '{}'::jsonb,
  indexable    boolean NOT NULL DEFAULT false,
  first_paid_at timestamptz,
  expires_at   timestamptz,
  created_at   timestamptz NOT NULL DEFAULT now(),
  updated_at   timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX invitations_user_idx ON invitations(user_id);
CREATE INDEX invitations_expiry_idx ON invitations(status, expires_at);

CREATE TABLE events (
  id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  invitation_id uuid NOT NULL REFERENCES invitations(id) ON DELETE CASCADE,
  name          text NOT NULL,
  start_at      timestamptz NOT NULL,
  end_at        timestamptz,
  timezone      text NOT NULL DEFAULT 'Asia/Jakarta',
  venue         text NOT NULL DEFAULT '',
  address       text NOT NULL DEFAULT '',
  lat           double precision,
  lng           double precision,
  maps_url      text NOT NULL DEFAULT '',
  position      int NOT NULL DEFAULT 0
);

CREATE TABLE media (
  id                   uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  invitation_id        uuid NOT NULL REFERENCES invitations(id) ON DELETE CASCADE,
  cloudinary_public_id text NOT NULL UNIQUE,
  width                int NOT NULL,
  height               int NOT NULL,
  focal_x              real,
  focal_y              real,
  variants             jsonb NOT NULL DEFAULT '[]'::jsonb,
  created_at           timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE guests (
  id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  invitation_id uuid NOT NULL REFERENCES invitations(id) ON DELETE CASCADE,
  name          text NOT NULL,
  phone_enc     bytea,                -- nomor tamu dienkripsi at-rest (UU PDP)
  "group"       text NOT NULL DEFAULT '',
  pax_quota     int NOT NULL DEFAULT 2 CHECK (pax_quota BETWEEN 1 AND 20),
  token         text NOT NULL UNIQUE,
  opened_at     timestamptz,
  created_at    timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX guests_invitation_idx ON guests(invitation_id);

CREATE TABLE rsvps (
  id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  invitation_id uuid NOT NULL REFERENCES invitations(id) ON DELETE CASCADE,
  guest_id      uuid REFERENCES guests(id) ON DELETE SET NULL,
  name          text NOT NULL,
  status        rsvp_status NOT NULL,
  pax           int NOT NULL DEFAULT 1 CHECK (pax BETWEEN 0 AND 20),
  message       text NOT NULL DEFAULT '',
  ip_hash       text NOT NULL DEFAULT '',
  created_at    timestamptz NOT NULL DEFAULT now(),
  updated_at    timestamptz NOT NULL DEFAULT now()
);
-- Tamu dengan link personal hanya punya satu jawaban (bisa diubah).
CREATE UNIQUE INDEX rsvps_guest_uniq ON rsvps(guest_id) WHERE guest_id IS NOT NULL;

CREATE TABLE wishes (
  id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  invitation_id uuid NOT NULL REFERENCES invitations(id) ON DELETE CASCADE,
  guest_id      uuid REFERENCES guests(id) ON DELETE SET NULL,
  name          text NOT NULL,
  message       text NOT NULL,
  is_hidden     boolean NOT NULL DEFAULT false,
  ip_hash       text NOT NULL DEFAULT '',
  created_at    timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE gift_accounts (
  id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  invitation_id uuid NOT NULL REFERENCES invitations(id) ON DELETE CASCADE,
  provider      text NOT NULL,
  number        text NOT NULL,
  holder        text NOT NULL,
  qris_media_id uuid REFERENCES media(id) ON DELETE SET NULL,
  position      int NOT NULL DEFAULT 0
);

CREATE TABLE promo_codes (
  id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  code        text NOT NULL UNIQUE,
  kind        promo_kind NOT NULL,
  value       int NOT NULL CHECK (value > 0),
  quota       int NOT NULL DEFAULT 0,
  used        int NOT NULL DEFAULT 0,
  valid_from  timestamptz NOT NULL DEFAULT now(),
  valid_until timestamptz,
  CHECK (used <= quota)
);

CREATE TABLE orders (
  id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  reference_id   text NOT NULL UNIQUE,
  invitation_id  uuid NOT NULL REFERENCES invitations(id),
  user_id        uuid REFERENCES users(id),
  package        package_code NOT NULL,
  kind           text NOT NULL DEFAULT 'new',  -- new | upgrade | extend
  amount         int NOT NULL CHECK (amount >= 0),
  discount       int NOT NULL DEFAULT 0,
  promo_id       uuid REFERENCES promo_codes(id),
  status         order_status NOT NULL DEFAULT 'pending',
  gateway_ref    text,
  payment_url    text,
  paid_at        timestamptz,
  expires_at     timestamptz NOT NULL,
  refunded_at    timestamptz,
  created_at     timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX orders_pending_idx ON orders(status, created_at);

CREATE TABLE payment_events (
  id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  order_id        uuid REFERENCES orders(id),
  idempotency_key text NOT NULL UNIQUE,
  payload         jsonb NOT NULL,
  verified        boolean NOT NULL DEFAULT false,
  note            text NOT NULL DEFAULT '',
  received_at     timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE referrals (
  id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  owner_user_id  uuid NOT NULL REFERENCES users(id),
  code           text NOT NULL UNIQUE,
  cashback       int NOT NULL DEFAULT 25000,
  uses           int NOT NULL DEFAULT 0
);

CREATE TABLE reseller_credits (
  id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id     uuid NOT NULL REFERENCES users(id),
  balance     int NOT NULL DEFAULT 0 CHECK (balance >= 0),
  commission  int NOT NULL DEFAULT 0,
  updated_at  timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE audit_logs (
  id         bigserial PRIMARY KEY,
  actor      text NOT NULL,
  action     text NOT NULL,
  target     text NOT NULL,
  diff       jsonb NOT NULL DEFAULT '{}'::jsonb,
  created_at timestamptz NOT NULL DEFAULT now()
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS audit_logs, reseller_credits, referrals, payment_events, orders, promo_codes,
  gift_accounts, wishes, rsvps, guests, media, events, invitations, themes, auth_identities, users CASCADE;
DROP TYPE IF EXISTS promo_kind, rsvp_status, order_status, package_code, invitation_status, auth_provider, user_role;
-- +goose StatementEnd
