package main

// handlers.go

// Request handle karna aur response bhejna

// Handler = Woh function jo request receive karta hai aur response bhejta hai.

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"log"
)

// // Temporary database (in-memory RAM)
// var users = []User{
// 	{
// 		ID:   1,
// 		Name: "yash",
// 		Age:  22,
// 	},
// 	{
// 		ID:   2,
// 		Name: "Rahul",
// 		Age:  19,
// 	},
// }

// In-memory users loaded from users.json
var users=[]User{}

// Handle Get /users/{id}
func getUserById(w http.ResponseWriter, r *http.Request) {
	// log.Printf("GET %s", r.URL.Path)
	// Extract id from url
	idStr := strings.TrimPrefix(r.URL.Path, "/users/")

	// Convert string ID to integer
	// Atoi = ASCII to Integer
	id, err := strconv.Atoi(idStr)
	if err != nil {
		// http.Error(w,"Invalid User ID",http.StatusBadRequest)
		writeError(w, http.StatusBadRequest, "Invalid User ID")
		return
	}
	// Search user in user slice
	for _, user := range users {
		// If user found
		if user.ID == id {

			writeJSON(w, http.StatusOK, user)
			return

		}
	}

	// User not found
	// http.Error(w,"User Not Found",http.StatusNotFound)
	writeError(w, http.StatusNotFound, "User Not Found")
}

// Handles GET /users request
func getUsers(w http.ResponseWriter, r *http.Request) {


	// Log incoming request
	// log.Println("GET /users")

	writeJSON(w, http.StatusOK, users)
}

// Handles POST /users
func createUser(w http.ResponseWriter, r *http.Request) {

	// log.Println("POST /users")

	// Create an empty User struct
	var user User

	// Decode JSON request body into User struct
	err := json.NewDecoder(r.Body).Decode(&user)
	if err != nil {
		// http.Error(w, "Invalid JSON", http.StatusBadRequest)
		writeError(w, http.StatusBadRequest, "Invalid JSON")
		return
	}

	// Validate user data
	err = validateUser(user)
	if err != nil {
		// http.Error(w, err.Error(), http.StatusBadRequest)
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	// Generate a new ID
	user.ID = getNextID()

	// Add new user to users slice
	users = append(users, user)

	// Save updated users into file
	err = saveUsersFunc()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to save users")
		return
	}
    
	log.Printf("User created (ID: %d)", user.ID)

	writeJSON(w, http.StatusCreated, user)
}


// Handles PUT /users/{id}
func updateUser(w http.ResponseWriter, r *http.Request) {
	// log.Printf("PUT %s", r.URL.Path)

	// Extract ID from URL
	idStr := strings.TrimPrefix(r.URL.Path, "/users/")

	// Convert string ID to integer
	id, err := strconv.Atoi(idStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Invalid User ID")
		return
	}

	// Create empty User struct
	var updatedUser User

	// Decode JSON request body
	err = json.NewDecoder(r.Body).Decode(&updatedUser)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Invalid JSON")
		return
	}

	// Validate user data
	err = validateUser(updatedUser)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	// Search user by ID
	for i := range users {

		// User found
		if users[i].ID == id {

			// Keep original ID
			updatedUser.ID = id

			// Replace old user
			users[i] = updatedUser

			// Save updated data
			err = saveUsersFunc()
			if err != nil {
				writeError(w, http.StatusInternalServerError, "Failed to save users")
				return
			}
            // Log successful update
			log.Printf("User updated (ID: %d)", id)
			// Send updated user
			writeJSON(w, http.StatusOK, updatedUser)
			return
		}
	}

	// User not found
	writeError(w, http.StatusNotFound, "User Not Found")
}

// Go me slice se element delete karne ke liye koi delete() function nahi hota.

// Isliye hum ye trick use karte hain.

// users = append(users[:i], users[i+1:]...)

// Handles DELETE /users/{id}
func deleteUser(w http.ResponseWriter, r *http.Request) {

	// log.Printf("DELETE %s", r.URL.Path)

	// Extract ID from URL
	idStr := strings.TrimPrefix(r.URL.Path, "/users/")

	// Convert string ID to integer
	id, err := strconv.Atoi(idStr)
	if err != nil {
		// http.Error(w, "Invalid User ID", http.StatusBadRequest)
		writeError(w, http.StatusBadRequest, "Invalid User ID")
		return
	}

	// Search user
	for i, user := range users {

		// User found
		if user.ID == id {

			// Remove user from slice
			users = append(users[:i], users[i+1:]...)

			// Save updated users
			err = saveUsersFunc()
			if err != nil {
				writeError(w, http.StatusInternalServerError, "Failed to save users")
				return
			}
            // Log successful deletion
			log.Printf("User deleted (ID: %d)", id)
			writeJSON(w, http.StatusOK, map[string]string{
				"message": "User deleted successfully",
			})
			return

		}
	}

	// User not found
	// http.Error(w, "User Not Found", http.StatusNotFound)
	writeError(w, http.StatusNotFound, "User Not Found")
}

// curl -X DELETE http://localhost:8000/users/2

//usersHandler

// Ye collection handle karega.
// Handles /users
func usersHandler(w http.ResponseWriter, r *http.Request) {

	switch r.Method {

	case http.MethodGet:
		getUsers(w, r)

	case http.MethodPost:
		createUser(w, r)

	default:
		writeError(w, http.StatusMethodNotAllowed, "Method Not Allowed")
	}
}

// single user handle karega
// Handles /users/{id}
func userHandler(w http.ResponseWriter, r *http.Request) {

	switch r.Method {

	case http.MethodGet:
		getUserById(w, r)

	case http.MethodPut:
		updateUser(w, r)

	case http.MethodDelete:
		deleteUser(w, r)

	default:
		writeError(w, http.StatusMethodNotAllowed, "Method Not Allowed")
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

// Method	URL	Kaam
// GET	/users	Saare users lao
// POST	/users	Naya user banao
// PUT	/users/1	User update karo
// DELETE	/users/1	User delete karo

//      /users
//                    │
//                    ▼
//             usersHandler()
//                    │
//           switch(r.Method)
//          ┌─────────┴──────────┐
//          │                    │
//        GET                  POST
//          │                    │
//          ▼                    ▼
//    getUsers()          createUser()
//          │                    │
//          ▼                    ▼
//      JSON List         New User JSON

// to check create user

// curl -X POST http://localhost:8000/users \
// -H "Content-Type: application/json" \
// -d '{"name":"Aman","age":21}'

// Terminal 1                  Terminal 2

// go run .                    curl -X POST ...

// Server Running   <------    Request

//         │
//         ▼
// createUser()

//         │
//         ▼
// JSON Response

//         │
//         ▼

// Terminal 2 me output

// Browser
//     │
//     ▼
// GET /users
//     │
//     ▼
// usersHandler()
//     │
//     ▼
// getUsers()

// ──────────────────────────

// POST /users
//     │
//     ▼
// usersHandler()
//     │
//     ▼
// createUser()

// ──────────────────────────

// GET /users/1
//     │
//     ▼
// userHandler()
//     │
//     ▼
// getUserByID()

// ──────────────────────────

// PUT /users/1
//     │
//     ▼
// userHandler()
//     │
//     ▼
// updateUser()

// ──────────────────────────

// DELETE /users/1
//     │
//     ▼
// userHandler()
//     │
//     ▼
// deleteUser()
