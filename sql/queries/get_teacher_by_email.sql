-- name: GetTeacherByEmail :one
SELECT *
FROM teachers
WHERE email = $1;