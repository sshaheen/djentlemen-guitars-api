package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
	"github.com/sshaheen/djentlemen-guitars-api/internal/database"
)

type apiConfig struct {
	db        *database.Queries
	jwtSecret string
}

func main() {
	const filepathRoot = "."
	const port = "8080"

	godotenv.Load()
	dbURL := os.Getenv("DB_URL")
	if dbURL == "" {
		log.Fatal("DB_URL must be set")
	}

	secret := os.Getenv("SECRET")
	if secret == "" {
		log.Fatal("SECRET must be set")
	}

	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatalf("Error opening database: %s", err)
	}

	dbQueries := database.New(db)

	apiCfg := apiConfig{
		db:        dbQueries,
		jwtSecret: secret,
	}

	mux := http.NewServeMux()

	srv := &http.Server{
		Addr:    ":" + port,
		Handler: mux,
	}

	mux.Handle("/", http.FileServer(http.Dir(filepathRoot)))
	mux.HandleFunc("POST /users", apiCfg.handlerCreateUser)
	mux.HandleFunc("POST /lessons", apiCfg.handlerBookLesson)
	mux.HandleFunc("GET /lessons", apiCfg.handlerGetAllLessonsForUser)
	mux.HandleFunc("POST /login", apiCfg.handlerLogin)
	mux.HandleFunc("POST /refresh", apiCfg.handlerRefresh)
	mux.HandleFunc("POST /revoke", apiCfg.handlerRevoke)
	mux.HandleFunc("PUT /users", apiCfg.handlerUserUpdate)
	mux.HandleFunc("POST /teacher_login", apiCfg.handlerTeacherLogin)
	mux.HandleFunc("POST /teachers", apiCfg.handlerCreateTeacher)
	mux.HandleFunc("GET /teacher_lessons", apiCfg.handlerGetAllLessonsForTeacher)
	mux.HandleFunc("GET /teachers", apiCfg.handlerGetAllTeachers)
	mux.HandleFunc("PUT /teachers", apiCfg.handlerTeacherUpdate)

	log.Printf("Serving on port: %s\n", port)
	log.Fatal(srv.ListenAndServe())
}
