package main

import (
	"net/http"
	"time"

	"github.com/google/uuid"
)

func (cfg *apiConfig) handlerGetAllLessonsForUser(w http.ResponseWriter, r *http.Request) {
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

	userId := r.URL.Query().Get("user_id")
	userUUID, err := uuid.Parse(userId)
	if err != nil {
		respondWithError(w, 500, "failed to parse user id", err)
		return
	}

	lessons, err := cfg.db.GetAllLessonsForUser(r.Context(), userUUID)
	if err != nil {
		respondWithError(w, 500, "failed to get lessons from db", err)
		return
	}

	responses := []lessonRes{}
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
		responses = append(responses, res)
	}

	respondWithJSON(w, 200, responses)
}
