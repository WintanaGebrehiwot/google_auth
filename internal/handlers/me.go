package handlers

import (
	"encoding/json"
	"log"
	"net/http"

	"google_test/internal/auth"
	"google_test/internal/db"
)

func MeHandler(w http.ResponseWriter, r *http.Request) {

	// ✅ get user ID from context
	userID, ok := r.Context().Value(auth.UserContextKey).(int)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	var user struct {
		ID    int    `json:"id"`
		Email string `json:"email"`
		Name  string `json:"name"`
	}

	err := db.DB.QueryRow(
		"SELECT id, email, full_name FROM users WHERE id=$1",
		userID,
	).Scan(&user.ID, &user.Email, &user.Name)

	if err != nil {
		log.Println("DB ERROR (me):", err)
		http.Error(w, "User not found", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(user)
}
