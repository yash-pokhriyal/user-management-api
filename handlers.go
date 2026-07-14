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
	"database/sql"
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
// func getUserById(w http.ResponseWriter, r *http.Request) {
// 	// log.Printf("GET %s", r.URL.Path)
// 	// Extract id from url
// 	idStr := strings.TrimPrefix(r.URL.Path, "/users/")

// 	// Convert string ID to integer
// 	// Atoi = ASCII to Integer
// 	id, err := strconv.Atoi(idStr)
// 	if err != nil {
// 		// http.Error(w,"Invalid User ID",http.StatusBadRequest)
// 		writeError(w, http.StatusBadRequest, "Invalid User ID")
// 		return
// 	}
// 	// Search user in user slice
// 	for _, user := range users {
// 		// If user found
// 		if user.ID == id {

// 			writeJSON(w, http.StatusOK, user)
// 			return

// 		}
// 	}

// 	// User not found
// 	// http.Error(w,"User Not Found",http.StatusNotFound)
// 	writeError(w, http.StatusNotFound, "User Not Found")
// }

// Handles GET /users request
// func getUsers(w http.ResponseWriter, r *http.Request) {


// 	// Log incoming request
// 	// log.Println("GET /users")

// 	writeJSON(w, http.StatusOK, users)
// }

// // Handles POST /users
// func createUser(w http.ResponseWriter, r *http.Request) {

// 	// log.Println("POST /users")

// 	// Create an empty User struct
// 	var user User

// 	// Decode JSON request body into User struct
// 	err := json.NewDecoder(r.Body).Decode(&user)
// 	if err != nil {
// 		// http.Error(w, "Invalid JSON", http.StatusBadRequest)
// 		writeError(w, http.StatusBadRequest, "Invalid JSON")
// 		return
// 	}

// 	// Validate user data
// 	err = validateUser(user)
// 	if err != nil {
// 		// http.Error(w, err.Error(), http.StatusBadRequest)
// 		writeError(w, http.StatusBadRequest, err.Error())
// 		return
// 	}
// 	// Generate a new ID
// 	user.ID = getNextID()

// 	// Add new user to users slice
// 	users = append(users, user)

// 	// Save updated users into file
// 	err = saveUsersFunc()
// 	if err != nil {
// 		writeError(w, http.StatusInternalServerError, "Failed to save users")
// 		return
// 	}
    
// 	log.Printf("User created (ID: %d)", user.ID)

// 	writeJSON(w, http.StatusCreated, user)
// }


// Handles PUT /users/{id}
// func updateUser(w http.ResponseWriter, r *http.Request) {
// 	// log.Printf("PUT %s", r.URL.Path)

// 	// Extract ID from URL
// 	idStr := strings.TrimPrefix(r.URL.Path, "/users/")

// 	// Convert string ID to integer
// 	id, err := strconv.Atoi(idStr)
// 	if err != nil {
// 		writeError(w, http.StatusBadRequest, "Invalid User ID")
// 		return
// 	}

// 	// Create empty User struct
// 	var updatedUser User

// 	// Decode JSON request body
// 	err = json.NewDecoder(r.Body).Decode(&updatedUser)
// 	if err != nil {
// 		writeError(w, http.StatusBadRequest, "Invalid JSON")
// 		return
// 	}

// 	// Validate user data
// 	err = validateUser(updatedUser)
// 	if err != nil {
// 		writeError(w, http.StatusBadRequest, err.Error())
// 		return
// 	}

// 	// Search user by ID
// 	for i := range users {

// 		// User found
// 		if users[i].ID == id {

// 			// Keep original ID
// 			updatedUser.ID = id

// 			// Replace old user
// 			users[i] = updatedUser

// 			// Save updated data
// 			err = saveUsersFunc()
// 			if err != nil {
// 				writeError(w, http.StatusInternalServerError, "Failed to save users")
// 				return
// 			}
//             // Log successful update
// 			log.Printf("User updated (ID: %d)", id)
// 			// Send updated user
// 			writeJSON(w, http.StatusOK, updatedUser)
// 			return
// 		}
// 	}

// 	// User not found
// 	writeError(w, http.StatusNotFound, "User Not Found")
// }

// Go me slice se element delete karne ke liye koi delete() function nahi hota.

// Isliye hum ye trick use karte hain.

// users = append(users[:i], users[i+1:]...)

// Handles DELETE /users/{id}
// func deleteUser(w http.ResponseWriter, r *http.Request) {

// 	// log.Printf("DELETE %s", r.URL.Path)

// 	// Extract ID from URL
// 	idStr := strings.TrimPrefix(r.URL.Path, "/users/")

// 	// Convert string ID to integer
// 	id, err := strconv.Atoi(idStr)
// 	if err != nil {
// 		// http.Error(w, "Invalid User ID", http.StatusBadRequest)
// 		writeError(w, http.StatusBadRequest, "Invalid User ID")
// 		return
// 	}

// 	// Search user
// 	for i, user := range users {

// 		// User found
// 		if user.ID == id {

// 			// Remove user from slice
// 			users = append(users[:i], users[i+1:]...)

// 			// Save updated users
// 			err = saveUsersFunc()
// 			if err != nil {
// 				writeError(w, http.StatusInternalServerError, "Failed to save users")
// 				return
// 			}
//             // Log successful deletion
// 			log.Printf("User deleted (ID: %d)", id)
// 			writeJSON(w, http.StatusOK, map[string]string{
// 				"message": "User deleted successfully",
// 			})
// 			return

// 		}
// 	}

// 	// User not found
// 	// http.Error(w, "User Not Found", http.StatusNotFound)
// 	writeError(w, http.StatusNotFound, "User Not Found")
// }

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



// Handles GET /users
func getUsers(w http.ResponseWriter, r *http.Request) {

	// Execute SQL query to fetch all users
	rows, err := db.Query("SELECT id, name, age FROM users")
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to fetch users")
		return
	}

	// Close the result set after function completes
	// Important to avoid memory/resource leaks
	defer rows.Close()

	// Slice to store all users fetched from database
	var users []User

	// Read rows one by one
	for rows.Next() {

		// Temporary user variable for current row
		var user User

		// Copy current row values into user struct
		err := rows.Scan(&user.ID, &user.Name, &user.Age)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "Failed to read user")
			return
		}

		// Add current user into slice
		users = append(users, user)
	}

	// Check if any error occurred while reading rows
	if err := rows.Err(); err != nil {
		writeError(w, http.StatusInternalServerError, "Database error")
		return
	}

	// Send all users as JSON response
	writeJSON(w, http.StatusOK, users)
}

// Line by line explanation
// 1.
// rows, err := db.Query("SELECT id, name, age FROM users")

// Ye SQL query execute karta hai.

// SQL me yehi likhte:

// SELECT id, name, age FROM users;
// 2.
// defer rows.Close()

// Database ne result bheja hai.

// Uske resources release karna zaroori hai.

// Jaise file kholte waqt:

// file.Close()

// waise hi

// rows.Close()

// Aur defer ki wajah se function ke end me automatically close ho jayega.

// 3.
// var users []User

// Database se jitne bhi users milenge unhe is slice me store karenge.

// 4.
// for rows.Next()

// Ye sabse important line hai.

// Database ek-ek row deta hai.

// Suppose table:

// id	name	age
// 1	Yash	22
// 2	Rahul	20
// 3	Aman	24

// To loop 3 baar chalega.

// 5.
// var user User

// Current row ke liye temporary struct.

// 6.
// rows.Scan(&user.ID, &user.Name, &user.Age)

// Current row ka data Go struct me copy karta hai.

// Example:

// Database row:

// id	name	age
// 1	Yash	22

// Ban jayega:

// user.ID = 1
// user.Name = "Yash"
// user.Age = 22
// 7.
// users = append(users, user)

// Temporary user ko final slice me add kar dete hain.

// 8.
// rows.Err()

// Loop ke baad check karte hain ki rows read karte time koi error to nahi aaya.

// 9.
// writeJSON(w, http.StatusOK, users)

// Final response:

// [
//   {
//     "id": 1,
//     "name": "Yash",
//     "age": 22
//   },
//   {
//     "id": 2,
//     "name": "Rahul",
//     "age": 20
//   }
// ]
// Flow
// Client
//    │
//    ▼
// GET /users
//    │
//    ▼
// db.Query()
//    │
//    ▼
// PostgreSQL
//    │
//    ▼
// rows
//    │
//    ▼
// rows.Next()
//    │
//    ▼
// rows.Scan()
//    │
//    ▼
// []User
//    │
//    ▼
// writeJSON()
//    │
//    ▼
// JSON Response


// Handles POST /users
func createUser(w http.ResponseWriter, r *http.Request) {

	// Create an empty User struct
	var user User

	// Decode JSON request body into User struct
	err := json.NewDecoder(r.Body).Decode(&user)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Invalid JSON")
		return
	}

	// Validate user data
	err = validateUser(user)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	// Insert user into PostgreSQL
	// RETURNING id gives us the auto-generated ID
	err = db.QueryRow(
		"INSERT INTO users (name, age) VALUES ($1, $2) RETURNING id",
		user.Name,
		user.Age,
	).Scan(&user.ID)

	// Check if insert failed
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to create user")
		return
	}

	// Log successful creation
	log.Printf("User created (ID: %d)", user.ID)

	// Send created user as JSON response
	writeJSON(w, http.StatusCreated, user)
}

// Decode JSON
// var user User

// err := json.NewDecoder(r.Body).Decode(&user)

// Client bhejta hai:

// {
//   "name": "Yash",
//   "age": 22
// }

// Ye convert ho jata hai:

// user.Name = "Yash"
// user.Age = 22
// Validation
// err = validateUser(user)

// Ye wahi validation hai jo pehle thi.

// Name empty nahi hona chahiye.
// Age 1–120 ke beech honi chahiye.
// SQL INSERT
// err = db.QueryRow(
//     "INSERT INTO users (name, age) VALUES ($1, $2) RETURNING id",
//     user.Name,
//     user.Age,
// ).Scan(&user.ID)

// Ye sabse important part hai.

// Equivalent SQL:

// INSERT INTO users(name, age)
// VALUES ('Yash',22)
// RETURNING id;
// $1 aur $2 kya hain?

// Ye placeholders hain.

// $1 → user.Name
// $2 → user.Age

// Agar:

// user.Name = "Yash"
// user.Age = 22

// To database ko milega:

// INSERT INTO users(name, age)
// VALUES ('Yash',22);
// Placeholder kyu?

// Kabhi aisa mat likhna:

// fmt.Sprintf(
//     "INSERT INTO users VALUES('%s',%d)",
//     user.Name,
//     user.Age,
// )

// Ye SQL Injection ka risk create karta hai.

// Isliye hamesha:

// $1
// $2

// use karte hain.

// RETURNING id

// Tumhari table me:

// id SERIAL PRIMARY KEY

// Database khud ID banata hai.

// Jaise:

// 1
// 2
// 3
// 4

// Us generated ID ko wapas lane ke liye:

// RETURNING id

// use karte hain.

// QueryRow()

// Kyuki sirf ek hi row return hogi.

// Isliye:

// db.QueryRow(...)

// na ki:

// db.Query(...)
// Scan()
// .Scan(&user.ID)

// Database:

// id = 7

// Go:

// user.ID = 7
// Final response

// Client ko milega:

// {
//     "id":7,
//     "name":"Yash",
//     "age":22
// }
// Flow
// Client
//     │
// POST /users
//     │
//     ▼
// Decode JSON
//     │
//     ▼
// Validate
//     │
//     ▼
// INSERT INTO users
//     │
//     ▼
// RETURNING id
//     │
//     ▼
// Scan(&user.ID)
//     │
//     ▼
// JSON Response


// Handle GET /users/{id}
func getUserById(w http.ResponseWriter, r *http.Request) {

	// Extract user ID from URL
	idStr := strings.TrimPrefix(r.URL.Path, "/users/")

	// Convert string ID into integer
	id, err := strconv.Atoi(idStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Invalid User ID")
		return
	}

	// Create empty user struct
	var user User

	// Execute SQL query to fetch one user by ID
	err = db.QueryRow(
		"SELECT id, name, age FROM users WHERE id = $1",
		id,
	).Scan(&user.ID, &user.Name, &user.Age)

	// If no user exists with given ID
	if err == sql.ErrNoRows {
		writeError(w, http.StatusNotFound, "User Not Found")
		return
	}

	// Any other database error
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to fetch user")
		return
	}

	// Send user as JSON response
	writeJSON(w, http.StatusOK, user)
}



// Line-by-line Explanation
// 1. URL se ID nikalna
// idStr := strings.TrimPrefix(r.URL.Path, "/users/")

// Agar request hai:

// /users/5

// To:

// idStr = "5"
// 2. Integer me convert
// id, err := strconv.Atoi(idStr)

// Ab:

// id = 5
// 3. SQL Query
// err = db.QueryRow(
//     "SELECT id, name, age FROM users WHERE id = $1",
//     id,
// ).Scan(...)

// Equivalent SQL:

// SELECT id, name, age
// FROM users
// WHERE id = 5;
// 4. QueryRow()

// Query() tab use hota hai jab multiple rows expected ho.

// QueryRow() tab use hota hai jab sirf ek row expected ho.

// Yahan ID unique hai.

// Isliye:

// db.QueryRow(...)
// 5. Scan()

// Database:

// id	name	age
// 2	Yash	22

// Ban jayega:

// user.ID = 2
// user.Name = "Yash"
// user.Age = 22
// 6. sql.ErrNoRows

// Agar ID exist nahi karti.

// Example:

// GET /users/999

// Database:

// No rows found

// Tab:

// err == sql.ErrNoRows

// Hum response bhejte hain:

// 404 Not Found
// 7. Success
// writeJSON(w, http.StatusOK, user)

// Response:

// {
//     "id":2,
//     "name":"Yash",
//     "age":22
// }
// Flow
// GET /users/2
//       │
//       ▼
// Extract ID
//       │
//       ▼
// QueryRow()
//       │
//       ▼
// Scan()
//       │
//       ▼
// User Struct
//       │
//       ▼
// JSON Response


// Handles PUT /users/{id}
func updateUser(w http.ResponseWriter, r *http.Request) {

	// Extract ID from URL
	idStr := strings.TrimPrefix(r.URL.Path, "/users/")

	// Convert string ID into integer
	id, err := strconv.Atoi(idStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Invalid User ID")
		return
	}

	// Create empty user struct
	var user User

	// Decode JSON request body
	err = json.NewDecoder(r.Body).Decode(&user)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Invalid JSON")
		return
	}

	// Validate user data
	err = validateUser(user)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	// Execute UPDATE query
	result, err := db.Exec(
		"UPDATE users SET name = $1, age = $2 WHERE id = $3",
		user.Name,
		user.Age,
		id,
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to update user")
		return
	}

	// Check how many rows were updated
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Database error")
		return
	}

	// If no row was updated, user doesn't exist
	if rowsAffected == 0 {
		writeError(w, http.StatusNotFound, "User Not Found")
		return
	}

	// Keep original ID in response
	user.ID = id

	// Log successful update
	log.Printf("User updated (ID: %d)", id)

	// Send updated user
	writeJSON(w, http.StatusOK, user)
}


// db.Exec()
// result, err := db.Exec(...)

// Exec() use hota hai jab query koi rows return nahi karti.

// Ye queries ke liye use hota hai:

// UPDATE
// DELETE
// INSERT (agar RETURNING use na ho)
// SQL

// Equivalent SQL:

// UPDATE users
// SET name = 'Yash',
//     age = 23
// WHERE id = 2;
// result.RowsAffected()
// rowsAffected, err := result.RowsAffected()

// Ye batata hai:

// Kitni rows update hui?

// Example:

// ID 2 exist karti hai:

// rowsAffected = 1

// ID 999:

// rowsAffected = 0

// Tab hum bhejte hain:

// 404 User Not Found
// Flow
// PUT /users/2
//       │
//       ▼
// Decode JSON
//       │
//       ▼
// Validate
//       │
//       ▼
// UPDATE users
//       │
//       ▼
// RowsAffected()
//       │
//       ▼
// 1 ?
//  │
//  ├── Yes → JSON Response
//  │
//  └── No → 404


// Handles DELETE /users/{id}
func deleteUser(w http.ResponseWriter, r *http.Request) {

	// Extract user ID from URL
	idStr := strings.TrimPrefix(r.URL.Path, "/users/")

	// Convert string ID into integer
	id, err := strconv.Atoi(idStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Invalid User ID")
		return
	}

	// Execute DELETE query
	result, err := db.Exec(
		"DELETE FROM users WHERE id = $1",
		id,
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to delete user")
		return
	}

	// Check how many rows were deleted
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Database error")
		return
	}

	// If no rows were deleted, user doesn't exist
	if rowsAffected == 0 {
		writeError(w, http.StatusNotFound, "User Not Found")
		return
	}

	// Log successful deletion
	log.Printf("User deleted (ID: %d)", id)

	// Send success response
	writeJSON(w, http.StatusOK, map[string]string{
		"message": "User deleted successfully",
	})
}


// 1. URL se ID nikalna
// idStr := strings.TrimPrefix(r.URL.Path, "/users/")

// Agar request hai:

// DELETE /users/2

// To:

// idStr = "2"
// 2. Integer me convert
// id, err := strconv.Atoi(idStr)

// Ab:

// id = 2
// 3. SQL Query
// result, err := db.Exec(
//     "DELETE FROM users WHERE id = $1",
//     id,
// )

// Equivalent SQL:

// DELETE FROM users
// WHERE id = 2;
// 4. Exec()

// DELETE query koi row return nahi karti.

// Isliye:

// db.Exec(...)
// 5. RowsAffected()
// rowsAffected, err := result.RowsAffected()

// Agar:

// ID exist karti hai:

// rowsAffected = 1

// ID nahi hai:

// rowsAffected = 0

// Tab:

// writeError(...)
// 6. Success
// writeJSON(...)

// Response:

// {
//     "message":"User deleted successfully"
// }
// Flow
// DELETE /users/2
//         │
//         ▼
// Extract ID
//         │
//         ▼
// DELETE FROM users
//         │
//         ▼
// RowsAffected()
//         │
//         ▼
// 1 ?
//  │
//  ├── Yes
//  │      ▼
//  │   Success JSON
//  │
//  └── No
//         ▼
//    User Not Found