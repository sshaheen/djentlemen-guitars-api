package main

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/sshaheen/djentlemen-guitars-api/internal/database"
)

func (cfg *apiConfig) handlerBookLesson(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		Email     string `json:"email"`
		FirstName string `json:"first_name"`
		LastName  string `json:"last_name"`
		Teacher   string `json:"teacher"`
	}

	type returnVals struct {
		ID        uuid.UUID `json:"id"`
		CreatedAt time.Time `json:"created_at"`
		UpdatedAt time.Time `json:"updated_at"`
		Email     string    `json:"email"`
		FirstName string    `json:"first_name"`
		LastName  string    `json:"last_name"`
		Teacher   string    `json:"teacher"`
	}

	decoder := json.NewDecoder(r.Body)
	params := parameters{}
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, 500, "failed to decode json", err)
	}

	args := database.CreateLessonParams{
		Email:     params.Email,
		FirstName: params.FirstName,
		LastName:  params.LastName,
		Teacher:   params.Teacher,
	}

	lesson, err := cfg.db.CreateLesson(r.Context(), args)
	if err != nil {
		respondWithError(w, 500, "failed to create lesson", err)
	}

	res := returnVals{
		lesson.ID,
		lesson.CreatedAt,
		lesson.UpdatedAt,
		lesson.Email,
		lesson.FirstName,
		lesson.LastName,
		lesson.Teacher,
	}

	respondWithJSON(w, 200, res)
}
