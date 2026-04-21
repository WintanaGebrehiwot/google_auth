package main

import (
	"fmt"
	"log"
	"net/http"

	"google_test/internal/handlers"

	"github.com/go-chi/chi/v5"
)

func main() {

	r := chi.NewRouter()

	// Home page
	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, `<a href="/api/v1/auth/google/login">Login with Google</a>`)
	})

	// Google auth routes
	r.Get("/api/v1/auth/google/login", handlers.GoogleLoginHandler)
	r.Get("/api/v1/auth/google/callback", handlers.GoogleCallbackHandler)

	fmt.Println("Server running on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", r))
}
