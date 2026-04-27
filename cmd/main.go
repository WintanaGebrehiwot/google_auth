package main

import (
	"google_test/internal/db"
	"google_test/internal/handlers"
	"log"
	"net/http"

	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	db.Init()

	http.HandleFunc("/api/v1/auth/google/login", handlers.GoogleLoginHandler)
	http.HandleFunc("/api/v1/auth/google/callback", handlers.GoogleCallbackHandler)
	http.HandleFunc("/api/v1/auth/logout", handlers.LogoutHandler)

	log.Println("Server running on :8080")
	http.ListenAndServe(":8080", nil)
}
