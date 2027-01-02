-- name: CreateOrganization :one
INSERT INTO organizations (id, name, bio, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;


-- name: GetOrganizationById :one
SELECT * FROM organizations WHERE id = $1;

-- name: CreateOrganizationMember :one
INSERT INTO organization_members (id, user_id, organization_id , member_role, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;
