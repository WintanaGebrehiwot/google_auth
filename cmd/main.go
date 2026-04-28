package main

import (
	"log"
	"net/http"

	"google_test/internal/auth"
	"google_test/internal/db"
	"google_test/internal/handlers"

	"github.com/joho/godotenv"
)

func main() {

	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found (OK in production)")
	}

	// Initialize database
	db.Init()

	// Routes
	http.HandleFunc("/api/v1/auth/google/login", handlers.GoogleLoginHandler)
	http.HandleFunc("/api/v1/auth/google/callback", handlers.GoogleCallbackHandler)
	http.HandleFunc("/api/v1/auth/logout", handlers.LogoutHandler)

	http.Handle(
		"/api/v1/me",
		auth.AuthMiddleware(http.HandlerFunc(handlers.MeHandler)),
	)

	log.Println("Server running on :8080")

	// Start server
	log.Fatal(http.ListenAndServe(":8080", nil))
}
