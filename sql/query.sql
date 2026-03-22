-- name: GetUserByID :one
SELECT * FROM users where id = @id;

-- name: ListUsers :many
SELECT * FROM users;

-- name: InsertUser :one
INSERT INTO users (name, email, phone) VALUES (
        @name, @email, @phone
) RETURNING *;

-- name: DeleteUserByID :exec
DELETE FROM users WHERE id = @id;