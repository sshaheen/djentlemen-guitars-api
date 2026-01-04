package main

import (
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/sshaheen/djentlemen-guitars-api/internal/auth"
)

func (cfg *apiConfig) handlerGetAllLessonsForTeacher(w http.ResponseWriter, r *http.Request) {
	type lessonRes struct {
		ID         uuid.UUID `json:"id"`
		CreatedAt  time.Time `json:"created_at"`
		UpdatedAt  time.Time `json:"updated_at"`
		LessonTime time.Time `json:"lesson_time"`
		Email      string    `json:"email"`
		FirstName  string    `json:"first_name"`
		LastName   string    `json:"last_name"`
		Teacher    string    `json:"teacher"`
		UserID     uuid.UUID `json:"user_id"`
	}

	token, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Couldn't find JWT", err)
		return
	}

	userID, err := auth.ValidateJWT(token, cfg.jwtSecret)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Couldn't validate JWT", err)
		return
	}

	lessons, err := cfg.db.GetAllLessonsForTeacher(r.Context(), userID)
	if err != nil {
		respondWithError(w, 500, "failed to get lessons from db", err)
		return
	}

	mapOfLessons := make(map[uuid.UUID][]lessonRes)
	for _, lesson := range lessons {
		res := lessonRes{
			lesson.ID,
			lesson.CreatedAt,
			lesson.UpdatedAt,
			lesson.LessonTime,
			lesson.Email,
			lesson.FirstName,
			lesson.LastName,
			lesson.Teacher,
			lesson.UserID,
		}
		mapOfLessons[lesson.UserID] = append(mapOfLessons[lesson.UserID], res)
	}

	respondWithJSON(w, 200, mapOfLessons)
}
