-- queries/users.sql
-- Write your SQLC-annotated SQL queries here.
-- Format: -- name: FunctionName :modifier
-- Modifiers: :one (single row), :many (multiple rows), :exec (no return)
-- After writing, run: sqlc generate

-- name: CreateUser :one
INSERT INTO users (name, dob)
VALUES ($1, $2)
RETURNING id, name, dob;


-- name: GetUserById :one
SELECT * FROM users WHERE id = $1;


-- name: UpdateUser :one
UPDATE users SET name = $1, dob = $2 WHERE id = $3 RETURNING id, name, dob;

-- name: DeleteUser :exec
DELETE FROM users WHERE id = $1;

-- name: GetUsersPaginated :many
SELECT * FROM users ORDER BY id LIMIT $1 OFFSET $2;

-- name: CountUsers :one
SELECT COUNT(*) FROM users;