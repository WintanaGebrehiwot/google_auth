package handlers

import (
	"net/http"

	"google_test/internal/auth"
)

func GoogleLoginHandler(w http.ResponseWriter, r *http.Request) {

	state := "random-state" // TODO: generate securely

	http.SetCookie(w, &http.Cookie{
		Name:  "oauth_state",
		Value: state,
		Path:  "/",
	})

	url := auth.GetGoogleOAuthConfig().AuthCodeURL(state)

	http.Redirect(w, r, url, http.StatusTemporaryRedirect)
}
