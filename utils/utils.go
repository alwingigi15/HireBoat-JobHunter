package utils

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gorilla/mux"

	"hireboat/config"
)

// HandleError sends {"error": message}. If message is empty, the error text itself is shown to the user.
func HandleError(w http.ResponseWriter, err error, message string, statusCode int) {
	if err != nil {
		log.Println(message, err)
	}
	if message == "" && err != nil {
		message = err.Error()
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(map[string]string{"error": message})
}

// SuccessResponse sends {"message": message, "data": data}.
func SuccessResponse(w http.ResponseWriter, message string, data interface{}, statusCode int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	response := map[string]interface{}{
		"message": message,
		"data":    data,
	}
	json.NewEncoder(w).Encode(response)
}

// DecodeBody reads a JSON request body (max 5 MB) into v.
func DecodeBody(r *http.Request, v interface{}) error {
	defer r.Body.Close()
	if err := json.NewDecoder(http.MaxBytesReader(nil, r.Body, 5<<20)).Decode(v); err != nil {
		return errors.New("invalid JSON body")
	}
	return nil
}

// GetIdFromVars returns the {id} from the URL, e.g. /api/jobs/{id}.
func GetIdFromVars(r *http.Request) (int64, error) {
	idStr, ok := mux.Vars(r)["id"]
	if !ok {
		return 0, errors.New("ID is missing in parameters")
	}
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		return 0, errors.New("invalid ID")
	}
	return id, nil
}

// Today is today's date (YYYY-MM-DD) in your time zone.
func Today() string {
	return time.Now().In(config.Location()).Format("2006-01-02")
}

// ---------------- Logged-in user ----------------

type ctxKey int

const userIdKey ctxKey = 1

// SessionCookie is the name of the login cookie.
const SessionCookie = "hb_session"

// WithUserId stores the logged-in user in the request context (done by the auth middleware).
func WithUserId(r *http.Request, userId int64) *http.Request {
	return r.WithContext(context.WithValue(r.Context(), userIdKey, userId))
}

// GetUserId returns the logged-in user of the request (0 if the route is not behind the auth middleware).
func GetUserId(r *http.Request) int64 {
	id, _ := r.Context().Value(userIdKey).(int64)
	return id
}

// SetSessionCookie sends the login cookie (HttpOnly: JavaScript can't read it). maxAge < 0 deletes it.
func SetSessionCookie(w http.ResponseWriter, token string, maxAge int) {
	secure, sameSite := false, http.SameSiteLaxMode
	if cfg, err := config.LoadConfig(); err == nil {
		secure = cfg.CookieSecure
		if strings.EqualFold(strings.TrimSpace(cfg.CookieSameSite), "none") {
			sameSite, secure = http.SameSiteNoneMode, true // browsers require Secure with SameSite=None
		}
	}
	http.SetCookie(w, &http.Cookie{
		Name:     SessionCookie,
		Value:    token,
		Path:     "/",
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   secure,
		SameSite: sameSite,
	})
}

// BoolToInt stores a bool as 1 / 0.
func BoolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
