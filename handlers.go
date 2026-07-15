package main


import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"log"
	"database/sql"
)


// In-memory users loaded from users.json
var users=[]User{}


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

