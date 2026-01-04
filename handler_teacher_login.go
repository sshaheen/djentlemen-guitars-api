package main

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/sshaheen/djentlemen-guitars-api/internal/auth"
	"github.com/sshaheen/djentlemen-guitars-api/internal/database"
)

func (cfg *apiConfig) handlerTeacherLogin(w http.ResponseWriter, r *http.Request) {
	type loginData struct {
		Password string `json:"password"`
		Email    string `json:"email"`
	}

	type loginResponse struct {
		Email        string `json:"email"`
		FirstName    string `json:"first_name"`
		LastName     string `json:"last_name"`
		Token        string `json:"token"`
		RefreshToken string `json:"refresh_token"`
	}

	decoder := json.NewDecoder(r.Body)
	userData := loginData{}
	err := decoder.Decode(&userData)
	if err != nil {
		respondWithError(w, 500, "failed to parse user data", err)
		return
	}

	user, err := cfg.db.GetTeacherByEmail(r.Context(), userData.Email)
	if err != nil {
		respondWithError(w, 500, "a user doesn't exist for that email", err)
		return
	}

	valid, err := auth.CheckPasswordHash(userData.Password, user.HashedPassword)
	if err != nil || !valid {
		respondWithError(w, 500, "the password you entered is incorrect", err)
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
		TeacherID: uuid.NullUUID{UUID: user.ID, Valid: true},
		Token:     refreshToken,
		ExpiresAt: time.Now().UTC().Add(refreshTokExpTime),
	})

	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "couldn't save refresh token", err)
		return
	}

	responseData := loginResponse{
		user.Email,
		user.FirstName,
		user.LastName,
		accessToken,
		refreshToken,
	}

	respondWithJSON(w, 200, responseData)
}
