package main

import (
	"log"
	"net/http"
)

// func main() {

// 	// Load users from file when server starts
// 	err := loadUsers()
// 	if err != nil {
// 		log.Println("No existing data found, starting with empty database")
// 	}

// 	registerRoutes()

// 	// Apply middleware to all routes
// 	handler := loggingMiddleware(http.DefaultServeMux)

// 	log.Println("Server running on :8000")
// 	log.Fatal(http.ListenAndServe(":8000", handler))
// }

// log.Fatal() do kaam karta hai:

// Error ko print karta hai (timestamp ke saath).
// Program ko turant band (exit) kar deta hai.

// Middleware sirf request aayi batata hai.

// Simple language me:

// DefaultServeMux Go ka default router hai.


// http.HandleFunc("/users", usersHandler)

// Ye actually route ko DefaultServeMux me register karta hai.

// http.DefaultServeMux is Go's default HTTP request multiplexer (router). It matches incoming request paths to their registered handlers.

// nil yhan vhi listener mai


func main() {

	connectDB()

	registerRoutes()

	log.Println("Server started at :8000")

	log.Fatal(http.ListenAndServe(":8000", nil))
}


// go run .
//      │
//      ▼
// main()
//      │
//      ▼
// connectDB()
//      │
//      ▼
// sql.Open()
//      │
//      ▼
// db.Ping()
//      │
//      ▼
// Connected ✅
//      │
//      ▼
// registerRoutes()
//      │
//      ▼
// ListenAndServe()