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

// _ Blank import (_) package ke exported functions ko directly use karne ke liye nahi, balki us package ka init() function chalane ke liye hota hai. Yahan pgx driver database/sql ke saath register ho jata hai. Iske baad hi hum sql.Open("pgx", ...) use kar sakte hain.



// Ab:

// func connectDB() {

// }

// Kaam?

// Server start hote hi PostgreSQL se connection banana.

// Flow:

// go run .
//       │
//       ▼
// main()
//       │
//       ▼
// connectDB()
//       │
//       ▼
// PostgreSQL

// Port
// 5432

// Ye PostgreSQL ka default port hai.


// sslmode
// sslmode=disable

// Abhi local machine par hain.

// SSL ki zarurat nahi.

// Production me enable hota hai.



// postgres://
//       │
//       ▼
// username
//       │
//       ▼
// localhost
//       │
//       ▼
// 5432
//       │
//       ▼
// user_management
//       │
//       ▼
// sslmode=disable


// 5432 PostgreSQL ka default port number hai. ✅

// Jaise:

// HTTP server → :8000
// PostgreSQL server → :5432


// "pgx"

// Ye driver ka naam hai.

// Yaad hai humne blank import kiya tha?

// import _ "github.com/jackc/pgx/v5/stdlib"

// Usi ne "pgx" driver ko register kiya tha.

// Isliye hum likh pa rahe hain:

// sql.Open("pgx", connStr)


// Waise hi yahan bhi do cheezein milti hain:

// db → database connection object
// err → agar kuch galat hua


// sql.Open() sirf connection object banata hai.

// Actual connection baad me verify hota hai:

// err = db.Ping()

// Isi liye Ping() zaroori hai.


// Socho tum kisi dost ka phone number save karte ho.

// sql.Open()

// Matlab number save kar liya.

// Ab call karke check karna ki woh reachable hai:

// db.Ping()

// Yahi actual verification hai.


// db.Ping() actual me database se baat karta hai aur verify karta hai ki connection sach me kaam kar raha hai.

// sql.Open()  → Connection object banata hai.

// db.Ping()   → Actual connection verify karta hai.

// log.Fatal() ka main kaam hai:

// Error ko print (log) karta hai.
// Program ko immediately exit kara deta hai (os.Exit(1) internally).
// 2026/07/14 15:30:20 dial tcp 127.0.0.1:5432: connection refused
// exit status 1




// panic(err)

// Panic message print karta hai.
// Stack trace bhi dikhata hai.
// Agar recover() nahi hai to program crash ho jata hai.

// Output kuch aisa hota hai:
// panic: connection refused

// goroutine 1 [running]:
// main.connectDB(...)
// ...



// Is project me log.Fatal() kyu?

// Socho server start ho raha hai.

// go run .
//       │
//       ▼
// connectDB()
//       │
//       ▼
// Database ❌ Down

// Agar database hi connect nahi hua, to:

// GET /users kaam nahi karega.
// POST /users kaam nahi karega.
// UPDATE nahi chalega.
// DELETE nahi chalega.

// Isliye server ko chalane ka koi fayda nahi.

// Hum seedha bolte hain:

// log.Fatal(err)

// Aur application band ho jaati hai.

// Ye production me bhi common practice hai.




// Abhi project ki situation
// Browser
//     │
//     ▼
// Go Server
//     │
//     ▼
// connectDB() ✅
//     │
//     ▼
// PostgreSQL ✅

// Lekin CRUD abhi bhi:

// Handlers
//     │
//     ▼
// users slice
//     │
//     ▼
// users.json

// par chal raha hai.


