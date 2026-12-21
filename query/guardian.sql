-- name: CreateGuardian :one
INSERT INTO guardians (user_id, name, email, email_verified)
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
UPDATE guardians SET name = $3, email = $4, email_verified = $5
WHERE id = $1 AND user_id = $2
RETURNING *;

-- name: ListGuardianEmailsByUser :many
SELECT name, email FROM guardians
WHERE user_id = $1 AND email IS NOT NULL AND email <> '' AND email_verified
ORDER BY created_at ASC;

-- name: ExistsGuardianEmail :one
-- 이 사용자에게 같은 이메일(대소문자 무시)의 다른 보호자가 있는지. exclude_id는 수정 중인 보호자 자신.
SELECT EXISTS (
    SELECT 1 FROM guardians
    WHERE user_id = sqlc.arg(user_id)
      AND lower(email) = lower(sqlc.arg(email)::text)
      AND id <> sqlc.arg(exclude_id)::uuid
);
