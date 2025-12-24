package main

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/sshaheen/djentlemen-guitars-api/internal/auth"
	"github.com/sshaheen/djentlemen-guitars-api/internal/database"
)

func (cfg *apiConfig) handlerLogin(w http.ResponseWriter, r *http.Request) {
	type loginData struct {
		Password string `json:"password"`
		Email    string `json:"email"`
	}

	type loginResponse struct {
		ID           uuid.UUID `json:"id"`
		CreatedAt    time.Time `json:"created_at"`
		UpdatedAt    time.Time `json:"updated_at"`
		Email        string    `json:"email"`
		Token        string    `json:"token"`
		RefreshToken string    `json:"refresh_token"`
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

	tokenExpirationTime := time.Hour
	refreshTokExpTime := time.Hour * 24 * 60

	accessToken, err := auth.MakeJWT(user.ID, cfg.jwtSecret, tokenExpirationTime)
	if err != nil {
		respondWithError(w, 500, "failed to create access token", err)
		return
	}

	refreshToken := auth.MakeRefreshToken()

	_, err = cfg.db.CreateRefreshToken(r.Context(), database.CreateRefreshTokenParams{
		UserID:    user.ID,
		Token:     refreshToken,
		ExpiresAt: time.Now().UTC().Add(refreshTokExpTime),
	})

	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't save refresh token", err)
		return
	}

	responseData := loginResponse{
		user.ID,
		user.CreatedAt,
		user.UpdatedAt,
		user.Email,
		accessToken,
		refreshToken,
	}

	respondWithJSON(w, 200, responseData)
}
