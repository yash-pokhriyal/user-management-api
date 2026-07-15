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

