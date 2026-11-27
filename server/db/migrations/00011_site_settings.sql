-- +goose Up
-- +goose StatementBegin
CREATE TABLE site_settings (
    id text PRIMARY KEY DEFAULT gen_random_uuid(),
    brand_name text NOT NULL DEFAULT 'Lirasa',
    brand_tagline text NOT NULL DEFAULT '',
    contact_email text NOT NULL DEFAULT '',
    contact_phone text NOT NULL DEFAULT '',
    contact_address text NOT NULL DEFAULT '',
    blog_title text NOT NULL DEFAULT '',
    blog_url text NOT NULL DEFAULT '',
    footer_text text NOT NULL DEFAULT '',
    updated_at timestamptz NOT NULL DEFAULT now(),
    updated_by text NOT NULL DEFAULT ''
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE site_settings;
-- +goose StatementEnd
