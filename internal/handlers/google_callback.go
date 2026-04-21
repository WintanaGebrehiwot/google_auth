package handlers

import (
	"encoding/json"
	"fmt"
	"google_test/internal/auth"
	"net/http"
)

func GoogleCallbackHandler(w http.ResponseWriter, r *http.Request) {

	code := r.URL.Query().Get("code")

	token, err := auth.GoogleOAuthConfig.Exchange(r.Context(), code)
	if err != nil {
		http.Error(w, "Token exchange failed", http.StatusInternalServerError)
		return
	}

	client := auth.GoogleOAuthConfig.Client(r.Context(), token)

	resp, err := client.Get("https://www.googleapis.com/oauth2/v2/userinfo")
	if err != nil {
		http.Error(w, "Failed to get user info", http.StatusInternalServerError)
		return
	}
	defer resp.Body.Close()

	var user map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&user)

	fmt.Fprintf(w, "User Info: %+v\n", user)
}
