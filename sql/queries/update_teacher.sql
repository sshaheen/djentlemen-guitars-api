-- name: UpdateTeacher :one
UPDATE teachers SET email = $2, hashed_password = $3, updated_at = NOW()
WHERE id = $1
RETURNING *;