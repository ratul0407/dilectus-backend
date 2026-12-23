-- name: CreateUser :one
INSERT INTO users (id, name, email, password, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: GetUsersById :one
SELECT id, name, email, password, created_at, updated_at
FROM users
WHERE id = $1 AND deleted_at IS NULL;
