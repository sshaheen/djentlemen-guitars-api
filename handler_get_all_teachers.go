package main

import (
	"net/http"

	"github.com/google/uuid"
	"github.com/sshaheen/djentlemen-guitars-api/internal/auth"
)

func (cfg *apiConfig) handlerGetAllTeachers(w http.ResponseWriter, r *http.Request) {
	type teacherResponse struct {
		TeacherID uuid.UUID `json:"teacher_id"`
		Email     string    `json:"email"`
		FirstName string    `json:"first_name"`
		LastName  string    `json:"last_name"`
	}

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

	responseData := []teacherResponse{}
	for _, teacher := range teachers {
		tRes := teacherResponse{
			teacher.ID,
			teacher.Email,
			teacher.FirstName,
			teacher.LastName,
		}
		responseData = append(responseData, tRes)
	}

	respondWithJSON(w, 200, responseData)
}
