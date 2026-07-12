package main

import "net/http"

// Register all application routes
// Ye function application ke saare routes register karega.
func registerRoutes() {

	// http.HandleFunc("/users", getUsers)
	http.HandleFunc("/users/", userHandler)
	http.HandleFunc("/users", usersHandler)

}
