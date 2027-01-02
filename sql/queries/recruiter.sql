-- name: FindRecruiterById :one
SELECT (id, name, email, password, created_at, updated_at) FROM users WHERE Id = $1 AND user_role = 'recruiter';
