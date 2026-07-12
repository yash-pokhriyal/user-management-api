package main

import (
	"log"
	"net/http"
)

func main() {
	registerRoutes()
	// industry relevant log msg with time date
	log.Println("Server running :8000")
	err := http.ListenAndServe(":8000", nil)
	if err != nil {
		log.Fatal(err)
	}

}

// log.Fatal() do kaam karta hai:

// Error ko print karta hai (timestamp ke saath).
// Program ko turant band (exit) kar deta hai.
