-- +goose Up
-- Draft yang pernah "dihapus" kontennya dikosongkan ({}) tetapi tetap tampil di daftar dan membuat editor kosong.
-- Sembunyikan: arsipkan dan bebaskan slug (sama seperti hapus undangan).
UPDATE invitations
SET status = 'archived', slug = id::text
WHERE status = 'draft' AND content = '{}'::jsonb AND first_paid_at IS NULL;

-- +goose Down
SELECT 1;
