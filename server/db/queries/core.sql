-- Query sqlc. Generate dengan `sqlc generate` (lihat sqlc.yaml).

-- name: GetInvitationBySlug :one
SELECT * FROM invitations WHERE slug = $1;

-- name: GetInvitation :one
SELECT * FROM invitations WHERE id = $1;

-- name: CreateInvitation :one
INSERT INTO invitations (user_id, slug, theme_id, content, settings)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: UpdateInvitationContent :one
UPDATE invitations SET content = $2, settings = $3, palette = $4, updated_at = now()
WHERE id = $1 RETURNING *;

-- name: SetInvitationStatus :exec
UPDATE invitations SET status = $2, package = $3, expires_at = $4,
  first_paid_at = COALESCE(first_paid_at, $5), updated_at = now()
WHERE id = $1;

-- name: ListExpiringInvitations :many
SELECT * FROM invitations WHERE status = 'active' AND expires_at < $1;

-- name: ListGuests :many
SELECT * FROM guests WHERE invitation_id = $1 ORDER BY created_at;

-- name: CreateGuest :one
INSERT INTO guests (invitation_id, name, phone_enc, "group", pax_quota, token)
VALUES ($1, $2, $3, $4, $5, $6) RETURNING *;

-- name: GetGuestByToken :one
SELECT g.* FROM guests g JOIN invitations i ON i.id = g.invitation_id
WHERE i.slug = $1 AND g.token = $2;

-- name: UpsertGuestRSVP :one
INSERT INTO rsvps (invitation_id, guest_id, name, status, pax, message, ip_hash)
VALUES ($1, $2, $3, $4, $5, $6, $7)
ON CONFLICT (guest_id) WHERE guest_id IS NOT NULL
DO UPDATE SET status = EXCLUDED.status, pax = EXCLUDED.pax, message = EXCLUDED.message, updated_at = now()
RETURNING *;

-- name: ListRSVPs :many
SELECT * FROM rsvps WHERE invitation_id = $1 ORDER BY updated_at DESC;

-- name: CreateWish :one
INSERT INTO wishes (invitation_id, guest_id, name, message, ip_hash)
VALUES ($1, $2, $3, $4, $5) RETURNING *;

-- name: ListVisibleWishes :many
SELECT * FROM wishes WHERE invitation_id = $1 AND NOT is_hidden ORDER BY created_at DESC LIMIT 50;

-- name: CreateOrder :one
INSERT INTO orders (reference_id, invitation_id, user_id, package, kind, amount, discount, promo_id, expires_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9) RETURNING *;

-- name: GetOrderByReference :one
SELECT * FROM orders WHERE reference_id = $1 FOR UPDATE;

-- name: MarkOrderPaid :execrows
UPDATE orders SET status = 'paid', paid_at = now(), gateway_ref = $2
WHERE id = $1 AND status = 'pending';

-- name: ListPendingOrders :many
SELECT * FROM orders WHERE status = 'pending' AND created_at > $1;

-- name: InsertPaymentEvent :one
INSERT INTO payment_events (order_id, idempotency_key, payload)
VALUES ($1, $2, $3)
ON CONFLICT (idempotency_key) DO NOTHING
RETURNING *;

-- name: SetUserRole :exec
UPDATE users SET role = $2 WHERE id = $1;

-- name: ConsumePromo :execrows
UPDATE promo_codes SET used = used + 1
WHERE id = $1 AND used < quota AND (valid_until IS NULL OR valid_until > now());
