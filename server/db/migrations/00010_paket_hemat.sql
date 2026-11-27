-- +goose Up
ALTER TYPE package_code ADD VALUE IF NOT EXISTS 'hemat' BEFORE 'esensial';

-- +goose Down
-- Nilai enum tidak bisa dihapus di PostgreSQL.
SELECT 1;
