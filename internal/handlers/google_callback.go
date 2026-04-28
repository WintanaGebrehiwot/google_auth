package handlers

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"

	"google_test/internal/auth"
	"google_test/internal/db"
)

func GoogleCallbackHandler(w http.ResponseWriter, r *http.Request) {

	// ✅ Validate state (CSRF protection)
	state := r.URL.Query().Get("state")
	cookie, err := r.Cookie("oauth_state")
	if err != nil || cookie.Value != state {
		http.Error(w, "Invalid state", http.StatusBadRequest)
		return
	}

	code := r.URL.Query().Get("code")
	if code == "" {
		http.Error(w, "No code provided", http.StatusBadRequest)
		return
	}

	// ✅ Exchange code for token
	token, err := auth.GetGoogleOAuthConfig().Exchange(r.Context(), code)
	if err != nil {
		log.Println("OAuth token error:", err)
		http.Error(w, "Token exchange failed", http.StatusInternalServerError)
		return
	}

	// ✅ Get user info from Google
	client := auth.GetGoogleOAuthConfig().Client(r.Context(), token)

	resp, err := client.Get("https://www.googleapis.com/oauth2/v2/userinfo")
	if err != nil {
		log.Println("User info error:", err)
		http.Error(w, "Failed to get user info", http.StatusInternalServerError)
		return
	}
	defer resp.Body.Close()

	// ✅ Check HTTP status
	if resp.StatusCode != http.StatusOK {
		log.Println("Google API error:", resp.Status)
		http.Error(w, "Failed to fetch user info", http.StatusInternalServerError)
		return
	}

	// ✅ Decode JSON
	var user map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&user); err != nil {
		log.Println("JSON decode error:", err)
		http.Error(w, "Invalid user data", http.StatusInternalServerError)
		return
	}

	// ✅ Extract required fields
	googleID, ok1 := user["id"].(string)
	email, ok2 := user["email"].(string)
	name, _ := user["name"].(string)
	picture, _ := user["picture"].(string)

	if !ok1 || !ok2 {
		log.Println("Invalid Google response:", user)
		http.Error(w, "Invalid Google response", http.StatusUnauthorized)
		return
	}

	var id int

	// ✅ 1. Find by google_id
	err = db.DB.QueryRow(
		"SELECT id FROM users WHERE google_id=$1",
		googleID,
	).Scan(&id)

	if err == sql.ErrNoRows {

		// ✅ 2. Find by email (account linking)
		err = db.DB.QueryRow(
			"SELECT id FROM users WHERE email=$1",
			email,
		).Scan(&id)

		if err == sql.ErrNoRows {

			// ✅ 3. Create new user
			err = db.DB.QueryRow(
				`INSERT INTO users 
				(google_id, email, full_name, picture, auth_provider, password_hash, role_id)
				VALUES ($1, $2, $3, $4, 'google', '', 1)
				RETURNING id`,
				googleID, email, name, picture,
			).Scan(&id)

			if err != nil {
				log.Println("DB ERROR (insert):", err)
				http.Error(w, "DB insert failed", http.StatusInternalServerError)
				return
			}

		} else if err == nil {

			// ✅ 4. Link Google to existing user
			_, err = db.DB.Exec(
				`UPDATE users
				SET google_id=$1, auth_provider='google', picture=$2
				WHERE id=$3`,
				googleID, picture, id,
			)

			if err != nil {
				log.Println("DB ERROR (update):", err)
				http.Error(w, "Failed to link account", http.StatusInternalServerError)
				return
			}

		} else {
			log.Println("DB ERROR (email lookup):", err)
			http.Error(w, "DB error", http.StatusInternalServerError)
			return
		}

	} else if err != nil {
		log.Println("DB ERROR (google_id lookup):", err)
		http.Error(w, "DB error", http.StatusInternalServerError)
		return
	}

	// ✅ Generate JWT
	jwtToken, err := auth.GenerateJWT(id)
	if err != nil {
		log.Println("JWT error:", err)
		http.Error(w, "JWT failed", http.StatusInternalServerError)
		return
	}

	// ✅ Set cookie
	http.SetCookie(w, &http.Cookie{
		Name:     "auth_token",
		Value:    jwtToken,
		HttpOnly: true,
		Secure:   false, // ⚠️ set to true in production (HTTPS)
		SameSite: http.SameSiteLaxMode,
		Path:     "/",
		MaxAge:   86400, // 1 day
	})

	// ✅ Fetch user info for response
	var userData struct {
		ID    int    `json:"id"`
		Email string `json:"email"`
		Name  string `json:"name"`
	}

	err = db.DB.QueryRow(
		"SELECT id, email, full_name FROM users WHERE id=$1",
		id,
	).Scan(&userData.ID, &userData.Email, &userData.Name)

	if err != nil {
		log.Println("DB ERROR (fetch user):", err)
		http.Error(w, "Failed to fetch user", http.StatusInternalServerError)
		return
	}

	// ✅ Final response
	response := map[string]interface{}{
		"message": "Login successful",
		"user":    userData,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
