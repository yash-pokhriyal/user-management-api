// Request
//     │
//     ▼
// Decode JSON
//     │
//     ▼
// Validate Data
//     │
//  ┌──┴────┐
//  │        │
// Valid   Invalid
//  │        │
//  ▼        ▼
// Save    400 Bad Request

// Validation : never trust client request blindly

package main

import (
	"errors"
	"strings"
)

// Validate user data

func validateUser(user User) error {
	// Name should not ne empty
	if strings.TrimSpace(user.Name) == "" {
		return errors.New("name cannot be empty")
	}

	// Age should be be between 1 and 120
	if user.Age < 1 || user.Age > 120 {
		return errors.New("age must be between 1 and 120")
	}

	// All validations passed
	return nil
}

// Command
// curl -X POST http://localhost:8000/users \
// -H "Content-Type: application/json" \
// -d '{"name":"Yash","age":500}'

// curl -X POST http://localhost:8000/users \
// -H "Content-Type: application/json" \
// -d '{"name":"Yash","age":500}'
