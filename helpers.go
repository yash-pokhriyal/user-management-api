package main

import (
	"encoding/json"
	"net/http"
)

// Send json error response
type ErrorResponse struct {
	Error string `json:"error"`
}

// Send json error response
func writeError(w http.ResponseWriter, statusCode int, message string) {

	// Tell client response in JSON
	w.Header().Set("Content-Type", "application/json")

	// Set http status code
	w.WriteHeader(statusCode)

	// Send json error
	err := json.NewEncoder(w).Encode(ErrorResponse{
		Error: message,
	})

	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}

}

// Sends any JSON response
func writeJSON(w http.ResponseWriter, statusCode int, data any) {

	// Tell client response is JSON
	w.Header().Set("Content-Type", "application/json")

	// Set HTTP status
	w.WriteHeader(statusCode)

	// Encode any Go value into JSON
	err := json.NewEncoder(w).Encode(data)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Internal Server Error")
		return
	}
}

// checking code
// curl http://localhost:8000/users/abc
// curl http://localhost:8000/users/100

// curl -X POST http://localhost:8000/users \
// -H "Content-Type: application/json" \
// -d '{"name":"Yash","age":"abc"}'

// curl -X POST http://localhost:8000/users \
// -H "Content-Type: application/json" \
// -d '{"name":"","age":22}'

// curl -X PATCH http://localhost:8000/users
