-- name: GetAllLessonsForUser :many
SELECT *
FROM lessons
WHERE user_id = $1
ORDER BY lesson_time ASC;