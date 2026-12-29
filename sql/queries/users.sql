-- name: CreateUser :one
INSERT INTO users (id, name, email, password,user_role,  created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING *;

-- name: GetUsersById :one
SELECT id, name, email, password, user_role, created_at, updated_at
FROM users
WHERE id = $1 AND deleted_at IS NULL;

-- name: GetAllUsers :many
SELECT id, name, email, password, user_role, created_at, updated_at FROM users
WHERE deleted_at IS NULL
LIMIT $1 OFFSET $2;
