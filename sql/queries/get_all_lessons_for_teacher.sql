-- name: GetAllLessonsForTeacher :many
SELECT *
FROM lessons
WHERE teacher_id = $1
ORDER BY user_id ASC, lesson_time ASC;