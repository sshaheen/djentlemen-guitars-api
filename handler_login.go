package main

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/sshaheen/djentlemen-guitars-api/internal/auth"
)

func (cfg *apiConfig) handlerLogin(w http.ResponseWriter, r *http.Request) {
	type loginData struct {
		Password         string `json:"password"`
		Email            string `json:"email"`
		ExpiresInSeconds int    `json:"expires_in_seconds"`
	}

	type loginResponse struct {
		ID        uuid.UUID `json:"id"`
		CreatedAt time.Time `json:"created_at"`
		UpdatedAt time.Time `json:"updated_at"`
		Email     string    `json:"email"`
		Token     string    `json:"token"`
	}

	decoder := json.NewDecoder(r.Body)
	userData := loginData{}
	err := decoder.Decode(&userData)
	if err != nil {
		respondWithError(w, 500, "failed to parse user data", err)
		return
	}

	user, err := cfg.db.GetUserByEmail(r.Context(), userData.Email)
	if err != nil {
		respondWithError(w, 500, "failed to get user by email", err)
		return
	}

	valid, err := auth.CheckPasswordHash(userData.Password, user.HashedPassword)
	if err != nil || !valid {
		respondWithError(w, 500, "incorrect email or password", err)
		return
	}

	expirationTime := time.Hour
	if userData.ExpiresInSeconds > 0 && userData.ExpiresInSeconds < 3600 {
		expirationTime = time.Duration(userData.ExpiresInSeconds) * time.Second
	}

	accessToken, err := auth.MakeJWT(user.ID, cfg.secret, expirationTime)
	if err != nil {
		respondWithError(w, 500, "failed to create access token", err)
		return
	}

	responseData := loginResponse{
		user.ID,
		user.CreatedAt,
		user.UpdatedAt,
		user.Email,
		accessToken,
	}

	respondWithJSON(w, 200, responseData)
}
