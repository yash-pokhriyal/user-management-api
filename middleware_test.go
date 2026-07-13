package main

import (
	"bytes"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestLoggingMiddleware(t *testing.T) {

	// Fake handler
	handler := http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {

			w.WriteHeader(http.StatusOK)

			w.Write([]byte("Hello"))
		},
	)

	// Wrap handler with middleware
	middleware := loggingMiddleware(handler)


	// Create request
	req := httptest.NewRequest(
		http.MethodGet,
		"/users",
		nil,
	)


	// Create recorder
	rr := httptest.NewRecorder()


	// Execute middleware
	middleware.ServeHTTP(rr, req)


	// Check status code
	if rr.Code != http.StatusOK {

		t.Fatalf(
			"expected status %d, got %d",
			http.StatusOK,
			rr.Code,
		)
	}


	// Check response body
	if rr.Body.String() != "Hello" {

		t.Fatalf(
			"expected Hello, got %s",
			rr.Body.String(),
		)
	}
}
func TestLoggingMiddleware_CapturesLog(t *testing.T) {

	// Buffer to store logs
	var logBuffer bytes.Buffer

	// Save original logger output
	originalOutput := log.Writer()

	// Restore after test
	defer log.SetOutput(originalOutput)

	// Redirect logs to buffer
	log.SetOutput(&logBuffer)


	// Fake handler
	handler := http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {

			w.WriteHeader(http.StatusOK)
			w.Write([]byte("OK"))
		},
	)


	// Apply middleware
	middleware := loggingMiddleware(handler)


	// Create request
	req := httptest.NewRequest(
		http.MethodGet,
		"/users",
		nil,
	)


	// Create recorder
	rr := httptest.NewRecorder()


	// Execute middleware
	middleware.ServeHTTP(rr, req)


	// Get captured logs
	logOutput := logBuffer.String()


	// Verify log contains method
	if !strings.Contains(logOutput, "GET") {

		t.Errorf(
			"expected log to contain GET, got %s",
			logOutput,
		)
	}


	// Verify log contains path
	if !strings.Contains(logOutput, "/users") {

		t.Errorf(
			"expected log to contain /users, got %s",
			logOutput,
		)
	}
}


func TestLoggingMiddleware_CallsNextHandler(t *testing.T) {

	handlerCalled := false

	// Fake handler
	handler := http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {

			handlerCalled = true

			w.WriteHeader(http.StatusOK)
		},
	)

	// Wrap middleware
	middleware := loggingMiddleware(handler)


	req := httptest.NewRequest(
		http.MethodGet,
		"/test",
		nil,
	)

	rr := httptest.NewRecorder()


	// Execute middleware
	middleware.ServeHTTP(rr, req)


	// Check handler executed
	if !handlerCalled {
		t.Error("expected next handler to be called")
	}


	// Check response
	if rr.Code != http.StatusOK {
		t.Errorf(
			"expected status %d, got %d",
			http.StatusOK,
			rr.Code,
		)
	}
}
// Abhi tumhara middleware:

// log.Printf("%s %s - %v", r.Method, r.URL.Path, duration)

// direct terminal me print karta hai.

// Testing me hume terminal check nahi karna hota. Hum log output ko capture karte hain.

// Go me iske liye log.SetOutput() use karte hain.



// Normal application:
// Middleware
//     |
//     ▼
// log.Printf()
//     |
//     ▼
// Terminal
// Test me:
// Middleware
//     |
//     ▼
// log.Printf()
//     |
//     ▼
// bytes.Buffer
//     |
//     ▼
// Test checks string