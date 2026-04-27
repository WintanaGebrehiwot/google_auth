package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"

	"google_test/internal/auth"
	"google_test/internal/db"
)

func GoogleCallbackHandler(w http.ResponseWriter, r *http.Request) {

	// ✅ Validate state
	state := r.URL.Query().Get("state")
	cookie, err := r.Cookie("oauth_state")
	if err != nil || cookie.Value != state {
		http.Error(w, "Invalid state", http.StatusBadRequest)
		return
	}

	code := r.URL.Query().Get("code")

	token, err := auth.GetGoogleOAuthConfig().Exchange(r.Context(), code)
	if err != nil {
		http.Error(w, "Token exchange failed", http.StatusInternalServerError)
		return
	}

	client := auth.GetGoogleOAuthConfig().Client(r.Context(), token)

	resp, err := client.Get("https://www.googleapis.com/oauth2/v2/userinfo")
	if err != nil {
		http.Error(w, "Failed to get user info", http.StatusInternalServerError)
		return
	}
	defer resp.Body.Close()

	var user map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&user)

	googleID, _ := user["id"].(string)
	email, _ := user["email"].(string)
	name, _ := user["name"].(string)
	picture, _ := user["picture"].(string)

	var id int

	// 1. Try find by google_id
	err = db.DB.QueryRow(
		"SELECT id FROM users WHERE google_id=$1",
		googleID,
	).Scan(&id)

	if err == sql.ErrNoRows {

		// 2. Try find by email (account linking)
		err = db.DB.QueryRow(
			"SELECT id FROM users WHERE email=$1",
			email,
		).Scan(&id)

		if err == sql.ErrNoRows {

			// 3. Create new user
			err = db.DB.QueryRow(
				`INSERT INTO users (google_id, email, full_name, picture, auth_provider)
				 VALUES ($1, $2, $3, $4, 'google')
				 RETURNING id`,
				googleID, email, name, picture,
			).Scan(&id)

			if err != nil {
				http.Error(w, "DB insert failed", http.StatusInternalServerError)
				return
			}

		} else if err == nil {

			// 4. Link Google to existing user
			_, err = db.DB.Exec(
				`UPDATE users
				 SET google_id=$1, auth_provider='google', picture=$2
				 WHERE id=$3`,
				googleID, picture, id,
			)

			if err != nil {
				http.Error(w, "Failed to link account", http.StatusInternalServerError)
				return
			}

		} else {
			http.Error(w, "DB error", http.StatusInternalServerError)
			return
		}

	} else if err != nil {
		http.Error(w, "DB error", http.StatusInternalServerError)
		return
	}

	// ✅ Generate JWT
	jwtToken, err := auth.GenerateJWT(id)
	if err != nil {
		http.Error(w, "JWT failed", http.StatusInternalServerError)
		return
	}

	// ✅ Set cookie
	http.SetCookie(w, &http.Cookie{
		Name:     "auth_token",
		Value:    jwtToken,
		HttpOnly: true,
		Secure:   false, // true in production
		SameSite: http.SameSiteLaxMode,
		Path:     "/",
		MaxAge:   86400,
	})

	w.Write([]byte("Login successful"))
}
