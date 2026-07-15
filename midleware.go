package main


import (
	"log"
	"net/http"
	"time"
)

// Logs every request and its execution time
func loggingMiddleware(next http.Handler) http.Handler {

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		// Record start time
		start := time.Now()

		// Execute actual handler
		next.ServeHTTP(w, r)

		// Calculate total time taken
		duration := time.Since(start)

		// Print request log
		log.Printf("%s %s - %v", r.Method, r.URL.Path, duration)
	})
}


