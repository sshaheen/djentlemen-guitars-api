-- name: GetAllLessonsForUser :many
SELECT *
FROM lessons
WHERE user_id = $1;