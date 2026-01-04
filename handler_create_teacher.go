package main

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/sshaheen/djentlemen-guitars-api/internal/auth"
	"github.com/sshaheen/djentlemen-guitars-api/internal/database"
)

type Teacher struct {
	ID        uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Email     string    `json:"email"`
	Password  string    `json:"password"`
	FirstName string    `json:"first_name"`
	LastName  string    `json:"last_name"`
	Age       int       `json:"age"`
}

func (cfg *apiConfig) handlerCreateTeacher(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		Email     string `json:"email"`
		Password  string `json:"password"`
		FirstName string `json:"first_name"`
		LastName  string `json:"last_name"`
		Age       int    `json:"age"`
	}

	type returnVals struct {
		ID        uuid.UUID `json:"id"`
		CreatedAt time.Time `json:"created_at"`
		UpdatedAt time.Time `json:"updated_at"`
		Email     string    `json:"email"`
		FirstName string    `json:"first_name"`
		LastName  string    `json:"last_name"`
		Age       int       `json:"age"`
	}

	decoder := json.NewDecoder(r.Body)
	params := parameters{}
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, 500, "failed to decode json", err)
		return
	}

	hashedPassword, err := auth.HashPassword(params.Password)
	if err != nil {
		respondWithError(w, 500, "failed to hash password", err)
		return
	}

	args := database.CreateTeacherParams{
		Email:          params.Email,
		HashedPassword: hashedPassword,
		FirstName:      params.FirstName,
		LastName:       params.LastName,
		Age:            int32(params.Age),
	}

	user, err := cfg.db.CreateTeacher(r.Context(), args)
	if err != nil {
		respondWithError(w, 500, "failed to create user in db", err)
		return
	}

	res := returnVals{
		user.ID,
		user.CreatedAt,
		user.UpdatedAt,
		user.Email,
		user.FirstName,
		user.LastName,
		int(user.Age),
	}

	respondWithJSON(w, 200, res)
}
