package main

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/sshaheen/djentlemen-guitars-api/internal/auth"
	"github.com/sshaheen/djentlemen-guitars-api/internal/database"
)

func (cfg *apiConfig) handlerBookLesson(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		LessonTime time.Time `json:"lesson_time"`
		Email      string    `json:"email"`
		FirstName  string    `json:"first_name"`
		LastName   string    `json:"last_name"`
		Teacher    string    `json:"teacher"`
		TeacherID  string    `json:"teacher_id"`
	}

	type returnVals struct {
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

	decoder := json.NewDecoder(r.Body)
	params := parameters{}
	err = decoder.Decode(&params)
	if err != nil {
		respondWithError(w, 500, "failed to decode json", err)
		return
	}

	teacherID, err := uuid.Parse(params.TeacherID)
	if err != nil {
		respondWithError(w, 500, "failed to parse teacher id", err)
		return
	}

	args := database.CreateLessonParams{
		LessonTime: params.LessonTime,
		Email:      params.Email,
		FirstName:  params.FirstName,
		LastName:   params.LastName,
		Teacher:    params.Teacher,
		UserID:     userID,
		TeacherID:  teacherID,
	}

	lesson, err := cfg.db.CreateLesson(r.Context(), args)
	if err != nil {
		respondWithError(w, 500, "failed to create lesson", err)
		return
	}

	res := returnVals{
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

	respondWithJSON(w, 200, res)
}
