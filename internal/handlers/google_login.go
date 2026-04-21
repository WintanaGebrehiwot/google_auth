package handlers

import (
	"fmt"
	"google_test/internal/auth"
	"net/http"
)

/*import (
	"google_test/internal/auth"
	"net/http"
)

func GoogleLoginHandler(w http.ResponseWriter, r *http.Request) {
	url := auth.GoogleOAuthConfig.AuthCodeURL("state-token")
	http.Redirect(w, r, url, http.StatusTemporaryRedirect)
}*/

func GoogleLoginHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Println("LOGIN HANDLER HIT") // 👈 debug line

	url := auth.GoogleOAuthConfig.AuthCodeURL("state-token")
	fmt.Println("Redirect URL:", url) // 👈 debug line

	http.Redirect(w, r, url, http.StatusTemporaryRedirect)
}
