package main

import (
	"net/http"

	"github.com/sshaheen/djentlemen-guitars-api/internal/auth"
)

func (cfg *apiConfig) handlerGetAllTeachers(w http.ResponseWriter, r *http.Request) {
	token, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Couldn't find JWT", err)
		return
	}

	_, err = auth.ValidateJWT(token, cfg.jwtSecret)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Couldn't validate JWT", err)
		return
	}

	teachers, err := cfg.db.GetAllTeachers(r.Context())
	if err != nil {
		respondWithError(w, 500, "failed to get lessons from db", err)
		return
	}

	respondWithJSON(w, 200, teachers)
}
