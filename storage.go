// Abhi tak humhara data sirf RAM me hai.

// var users = []User{}

// Server restart...

// ↓

// Sab data delete. ❌

// Production me aisa nahi hota.

// Now 

// Client
//    │
//    ▼
// Handler
//    │
//    ▼
// users slice
//    │
//    ▼
// users.json

package main

import (
	"encoding/json"
	"os"
)

// File where users will be stored
const dataFile = "users.json"

// Function variables (used for testing)
var saveUsersFunc = saveUsers
var loadUsersFunc = loadUsers

// Load users from JSON file into memory
func loadUsers() error {

	// Read complete file
	data, err := os.ReadFile(dataFile)
	if err != nil {
		return err
	}

	// Convert JSON -> []User
	err = json.Unmarshal(data, &users)
	if err != nil {
		return err
	}

	return nil
}

// Save users from memory into JSON file
func saveUsers() error {

	// Convert []User -> formatted JSON
	data, err := json.MarshalIndent(users, "", "    ")
	if err != nil {
		return err
	}

	// Write JSON into file
	err = os.WriteFile(dataFile, data, 0644)
	if err != nil {
		return err
	}

	return nil
}

// 0644 kya hota hai?

// Ye Linux file permission hai.

// Owner
// Read + Write

// Others
// Read only

// Abhi ke liye bas yaad rakho:

// 0644

// Go me almost har jagah yehi use hota hai.


// Client
//    │
//    ▼
// createUser()
//    │
//    ▼
// append(users)
//    │
//    ▼
// saveUsers()
//    │
//    ▼
// MarshalIndent()
//    │
//    ▼
// WriteFile()
//    │
//    ▼
// users.json



// Aur server start hone par

// main()
//    │
//    ▼
// loadUsers()
//    │
//    ▼
// ReadFile()
//    │
//    ▼
// Unmarshal()
//    │
//    ▼
// users slice


// Unmarshal
// JSON
//    │
//    ▼
// Go Struct


// Marshal

// Ye iska opposite hai.

// Go Struct
//     │
//     ▼
// JSON

// MarshalIndent

// Same kaam karta hai, bas JSON ko pretty format me likhta hai.