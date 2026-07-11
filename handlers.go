package main

// handlers.go

// Request handle karna aur response bhejna

// Handler = Woh function jo request receive karta hai aur response bhejta hai.

import (
	"encoding/json"
	"net/http"
)

// Temporary database (in-memory RAM)
var users = []User{
	{
		ID: 1,
		Name:"yash",
		Age: 22,
	},
	{
		ID: 2,
		Name:"Rahul",
		Age: 19,

	},

}

// Handles GET /users request
func getUsers(w http.ResponseWriter,r *http.Request){
	// Tell the client that the response is in JSOM
	w.Header().Set("Content-Type","application/json")

	// Set http status code to 200 ok
	w.WriteHeader(http.StatusOK)

	// Convert users slice to JSON and send it to client
	err:=json.NewEncoder(w).Encode(users)
	if err!=nil{
		// If JSON encoding fails, send 500 Internal Server Error
		http.Error(w,"Internal Server Error",http.StatusInternalServerError)
		return
	}
}

// Flow of code

//  go run .
//                      │
//                      ▼
//                main.go starts
//                      │
//                      ▼
//             registerRoutes()
//                      │
//                      ▼
//      "/users"  ───►  getUsers()
//                      │
//                      ▼
//      ListenAndServe(":8000")
//                      │
//           Server waits for requests...
//                      │
// ────────────────────────────────────────────

// Browser:
// http://localhost:8000/users
//                      │
//                      ▼
//       Request reaches Go Server
//                      │
//                      ▼
//        Route matched: "/users"
//                      │
//                      ▼
//         getUsers() handler runs
//                      │
//                      ▼
//       users ([]User slice) fetched
//                      │
//                      ▼
// Content-Type = application/json
//                      │
//                      ▼
// Status = 200 OK
//                      │
//                      ▼
// json.NewEncoder(w).Encode(users)
//                      │
//                      ▼
// []User  →  JSON
//                      │
//                      ▼
// Browser receives response



// 📄 main.go

// Server start karta hai.

// 📄 routes.go

// URL ko handler se connect karta hai.

// 📄 handlers.go

// Request process karta hai aur response bhejta hai.

// 📄 models.go

// User ka structure define karta hai.


// main.go → routes.go → handler → response