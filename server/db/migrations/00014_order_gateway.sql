-- +goose Up
-- Gateway pembayaran per order (ipaymu | midtrans). Order lama dibuat lewat iPaymu.
ALTER TABLE orders ADD COLUMN IF NOT EXISTS gateway text NOT NULL DEFAULT 'ipaymu';

-- +goose Down
ALTER TABLE orders DROP COLUMN IF EXISTS gateway;
