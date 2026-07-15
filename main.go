package main

import (
	"log"
	"net/http"
)

func main() {

	connectDB()

	registerRoutes()

	log.Println("Server started at :8000")

	log.Fatal(http.ListenAndServe(":8000", nil))
}


