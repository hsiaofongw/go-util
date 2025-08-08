package util

import (
	"encoding/json"
	"net/http"
)

func RespondWithSetCookie(w http.ResponseWriter, cookie *http.Cookie, httpStatus int, data interface{}) {
	http.SetCookie(w, cookie)
	w.WriteHeader(httpStatus)
	response := map[string]interface{}{
		"success": true,
		"data":    data,
	}

	json.NewEncoder(w).Encode(response)
}

// RespondSuccess sends a successful JSON response with the given data
func RespondSuccess(w http.ResponseWriter, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	response := map[string]interface{}{
		"success": true,
		"data":    data,
	}

	json.NewEncoder(w).Encode(response)
}

// RespondError sends an error JSON response with the given error message
func RespondError(w http.ResponseWriter, message string, httpStatus int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(httpStatus)

	response := map[string]interface{}{
		"success": false,
		"error":   message,
	}

	json.NewEncoder(w).Encode(response)
}
