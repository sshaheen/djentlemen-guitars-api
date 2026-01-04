-- name: CreateLesson :one
INSERT INTO lessons (id, created_at, updated_at, lesson_time, email, first_name, last_name, teacher, user_id, teacher_id)
VALUES (
  gen_random_uuid(),
  NOW(),
  NOW(),
  $1,
  $2,
  $3,
  $4,
  $5,
  $6,
  $7
)
RETURNING *;