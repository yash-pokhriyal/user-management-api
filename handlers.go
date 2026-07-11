package main

// handlers.go

// Request handle karna aur response bhejna

// Handler = Woh function jo request receive karta hai aur response bhejta hai.

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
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

// Handle Get /users/{id}
func getUserById(w http.ResponseWriter,r *http.Request){
	// Extract id from url
	idStr:= strings.TrimPrefix(r.URL.Path,"/users/")

	// Convert string ID to integer
	// Atoi = ASCII to Integer
	id,err:=strconv.Atoi(idStr)
	if err!=nil{
		http.Error(w,"Invalid User ID",http.StatusBadRequest)
		return
	}
	// Search user in user slice
	for _,user :=range users{
		// If user found
		if user.ID == id{
			// Tell client response in json
			w.Header().Set("Content-Type","application/json")

			// Send 200 ok
			w.WriteHeader(http.StatusOK)

			// Send user as json
			err:=json.NewEncoder(w).Encode(user)
			if err!=nil{
				http.Error(w,"Internal Server Error",http.StatusInternalServerError)
				return
			}
			// User mil gaya, function yahin khatam
			return
			
		}
	}

	// User not found
	http.Error(w,"User Not Found",http.StatusNotFound)
}

// Handles GET /users request
func getUsers(w http.ResponseWriter,r *http.Request){
	// Tell the client that the response is in JSON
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

// Handles POST /users
func createUser(w http.ResponseWriter, r *http.Request) {

	// Create an empty User struct
	var user User

	// Decode JSON request body into User struct
	err := json.NewDecoder(r.Body).Decode(&user)
	if err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	// Generate a new ID
	user.ID = len(users) + 1

	// Add new user to users slice
	users = append(users, user)

	// Tell client response is JSON
	w.Header().Set("Content-Type", "application/json")

	// Send 201 Created
	w.WriteHeader(http.StatusCreated)

	// Send newly created user back to client
	err = json.NewEncoder(w).Encode(user)
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
}

// Handles PUT /users/{id}
func updateUser(w http.ResponseWriter, r *http.Request) {

	// Extract ID from URL
	idStr := strings.TrimPrefix(r.URL.Path, "/users/")

	// Convert string ID to integer
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid User ID", http.StatusBadRequest)
		return
	}

	// Create empty User struct
	var updatedUser User

	// Decode JSON request body
	err = json.NewDecoder(r.Body).Decode(&updatedUser)
	if err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	// Search user by ID
	for i, user := range users {

		// User found
		if user.ID == id {

			// Keep original ID from URL
			updatedUser.ID = id

			// Replace old user with updated user
			users[i] = updatedUser

			// Tell client response is JSON
			w.Header().Set("Content-Type", "application/json")

			// Send 200 OK
			w.WriteHeader(http.StatusOK)

			// Send updated user
			err = json.NewEncoder(w).Encode(updatedUser)
			if err != nil {
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
				return
			}

			return
		}
	}

	// User not found
	http.Error(w, "User Not Found", http.StatusNotFound)
}
// Go me slice se element delete karne ke liye koi delete() function nahi hota.

// Isliye hum ye trick use karte hain.

// users = append(users[:i], users[i+1:]...)

// Handles DELETE /users/{id}
func deleteUser(w http.ResponseWriter, r *http.Request) {

	// Extract ID from URL
	idStr := strings.TrimPrefix(r.URL.Path, "/users/")

	// Convert string ID to integer
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid User ID", http.StatusBadRequest)
		return
	}

	// Search user
	for i, user := range users {

		// User found
		if user.ID == id {

			// Remove user from slice
			users = append(users[:i], users[i+1:]...)

			// Send success message
			w.WriteHeader(http.StatusOK)

			err = json.NewEncoder(w).Encode(map[string]string{
				"message": "User deleted successfully",
			})

			if err != nil {
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
				return
			}

			return
		}
	}

	// User not found
	http.Error(w, "User Not Found", http.StatusNotFound)
}

// curl -X DELETE http://localhost:8000/users/2

//usersHandler

// Ye collection handle karega.
func usersHandler(w http.ResponseWriter, r *http.Request) {

	switch r.Method {

	case http.MethodGet:
		getUsers(w, r)

	case http.MethodPost:
		createUser(w, r)
    case http.MethodPut:
		updateUser(w, r)
	default:
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
	}
}

// single user handle karega
func userHandler(w http.ResponseWriter, r *http.Request) {

	switch r.Method {

	case http.MethodGet:
		getUserById(w, r)

	case http.MethodPut:
		updateUser(w, r)

	case http.MethodDelete:
		deleteUser(w, r)

	default:
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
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



