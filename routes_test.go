package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRegisterRoutes(t *testing.T) {

	// Fresh ServeMux
	http.DefaultServeMux = http.NewServeMux()

	// Register routes
	registerRoutes()

	tests := []struct {
		name string
		path string
	}{
		{
			name: "Users Route",
			path: "/users",
		},
		{
			name: "User By ID Route",
			path: "/users/1",
		},
	}

	for _, tt := range tests {

		t.Run(tt.name, func(t *testing.T) {

			req := httptest.NewRequest(
				http.MethodGet,
				tt.path,
				nil,
			)

			rr := httptest.NewRecorder()

			http.DefaultServeMux.ServeHTTP(rr, req)

			if rr.Code == http.StatusNotFound {
				t.Fatalf("route %s is not registered", tt.path)
			}
		})
	}
}



// Bas ye 3 commands yaad rakho:

// go test -cover
// go test -coverprofile=cover.out
// go tool cover -func=cover.out

// Aur agar visual dekhna ho:

// go tool cover -html=cover.out

// Yehi Go backend development me sabse commonly use hone wale coverage commands hain.