package main

import (
	"encoding/json"
	"net/http"

	"github.com/sshaheen/djentlemen-guitars-api/internal/auth"
	"github.com/sshaheen/djentlemen-guitars-api/internal/database"
)

func (cfg *apiConfig) handlerTeacherUpdate(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		Password string `json:"password"`
		Email    string `json:"email"`
	}

	type response struct {
		Teacher
	}

	token, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Couldn't find JWT", err)
		return
	}

	teacherID, err := auth.ValidateJWT(token, cfg.jwtSecret)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Couldn't validate JWT", err)
		return
	}

	decoder := json.NewDecoder(r.Body)
	params := parameters{}
	err = decoder.Decode(&params)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't decode parameters", err)
		return
	}

	hashedPassword, err := auth.HashPassword(params.Password)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't hash password", err)
		return
	}

	teacher, err := cfg.db.UpdateTeacher(r.Context(), database.UpdateTeacherParams{
		ID:             teacherID,
		Email:          params.Email,
		HashedPassword: hashedPassword,
	})

	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't update user", err)
		return
	}

	respondWithJSON(w, http.StatusOK, response{
		Teacher: Teacher{
			ID:        teacher.ID,
			CreatedAt: teacher.CreatedAt,
			UpdatedAt: teacher.UpdatedAt,
			Email:     teacher.Email,
		},
	})
}
