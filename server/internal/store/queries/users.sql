-- name: CreateUser :one
INSERT INTO users (email, password_hash)
VALUES ($1, $2)
RETURNING *;

-- name: GetUserByEmail :one
SELECT * FROM users
WHERE lower(email) = lower(sqlc.arg(email));

-- name: GetUserByID :one
SELECT * FROM users
WHERE id = $1;

-- name: CreateFirstUser :one
INSERT INTO users (email, password_hash)
SELECT sqlc.arg(email), sqlc.arg(password_hash)
WHERE NOT EXISTS (SELECT 1 FROM users)
RETURNING id;

-- name: CountUsers :one
SELECT count(*) FROM users;
