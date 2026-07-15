package main

// import (
// 	"database/sql"
// 	"log"
// 	_ "github.com/jackc/pgx/v5/stdlib"

// )

// Database connection
// var db *sql.DB

// // Connect to PostgresSQL database
// func connectDB(){

// 	// PostgresSQL connection string
// 	connStr := "postgres://er.yashpokhriyal@localhost:5432/user_management?sslmode=disable"

// 	var err error 

// 	// Open database connection
// 	db,err = sql.Open("pgx",connStr)

// 	// Verify connection
// 	err = db.Ping()
// 	if err != nil {
// 		log.Fatal(err)
// 	}

// 	log.Println("Connected to PostgreSQL successfully!")
// }


// For docker 

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	_ "github.com/jackc/pgx/v5/stdlib"
)

var db *sql.DB

func connectDB() {

	host := os.Getenv("DB_HOST")
	port := os.Getenv("DB_PORT")
	user := os.Getenv("DB_USER")
	password := os.Getenv("DB_PASSWORD")
	dbName := os.Getenv("DB_NAME")
	sslMode := os.Getenv("DB_SSLMODE")

	connStr := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		host,
		port,
		user,
		password,
		dbName,
		sslMode,
	)

	var err error

	db, err = sql.Open("pgx", connStr)
	if err != nil {
		log.Fatal(err)
	}

	err = db.Ping()
	if err != nil {
		log.Fatal(err)
	}

	log.Println("Connected to PostgreSQL successfully!")
}