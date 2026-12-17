// Package middleware holds HTTP middleware (login check).
package middleware

import (
	"net/http"

	mservice "hireboat/service"
	"hireboat/utils"
)

// RequireLogin lets the request through only with a valid session cookie,
// and puts the logged-in user's id in the request (read it with utils.GetUserId).
func RequireLogin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie(utils.SessionCookie)
		if err != nil || cookie.Value == "" {
			utils.HandleError(w, nil, "please log in", http.StatusUnauthorized)
			return
		}
		AuthService := mservice.AuthServiceInterface(&mservice.AuthService{})
		userId, err := AuthService.UserIdFromToken(cookie.Value)
		if err != nil {
			utils.SetSessionCookie(w, "", -1) // expired or unknown: remove it
			utils.HandleError(w, nil, "your session has expired, please log in again", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, utils.WithUserId(r, userId))
	})
}
