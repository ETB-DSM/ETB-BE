-- name: CreateGuardian :one
INSERT INTO guardians (user_id, name, phone, email)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: ListGuardiansByUser :many
SELECT * FROM guardians WHERE user_id = $1 ORDER BY created_at ASC;

-- name: GetGuardian :one
SELECT * FROM guardians WHERE id = $1 AND user_id = $2 LIMIT 1;

-- name: DeleteGuardian :exec
DELETE FROM guardians WHERE id = $1 AND user_id = $2;

-- name: CountGuardiansByUser :one
SELECT COUNT(*) FROM guardians WHERE user_id = $1;

-- name: UpdateGuardian :one
UPDATE guardians SET name = $3, phone = $4, email = $5
WHERE id = $1 AND user_id = $2
RETURNING *;

-- name: ListGuardianEmailsByUser :many
SELECT name, email FROM guardians
WHERE user_id = $1 AND email IS NOT NULL AND email <> ''
ORDER BY created_at ASC;
