-- name: CreateTeacher :one
INSERT INTO teachers (id, created_at, updated_at, email, hashed_password, first_name, last_name, age)
VALUES (
  gen_random_uuid(),
  NOW(),
  NOW(),
  $1,
  $2,
  $3,
  $4,
  $5
)
RETURNING *;