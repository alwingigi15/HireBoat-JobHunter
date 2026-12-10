package utils

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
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

// BoolToInt stores a bool in SQLite (1 / 0).
func BoolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
