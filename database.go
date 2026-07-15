package main

import (
	"database/sql"
	"log"
	_ "github.com/jackc/pgx/v5/stdlib"

)

// Database connection
var db *sql.DB

// Connect to PostgresSQL database
func connectDB(){

	// PostgresSQL connection string
	connStr := "postgres://er.yashpokhriyal@localhost:5432/user_management?sslmode=disable"

	var err error 

	// Open database connection
	db,err = sql.Open("pgx",connStr)

	// Verify connection
	err = db.Ping()
	if err != nil {
		log.Fatal(err)
	}

	log.Println("Connected to PostgreSQL successfully!")
}
