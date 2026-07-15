# User Management API

A RESTful User Management API built with **Go**, **PostgreSQL**, and **Docker**. This project demonstrates backend development fundamentals including CRUD operations, input validation, middleware, database integration, testing, and containerization.

---

## 🚀 Features

* ✅ Create User
* ✅ Get All Users
* ✅ Get User by ID
* ✅ Update User
* ✅ Delete User
* ✅ Input Validation
* ✅ JSON Request & Response Handling
* ✅ Custom Error Handling
* ✅ Logging Middleware
* ✅ PostgreSQL Integration
* ✅ Docker & Docker Compose Support
* ✅ Unit Testing
* ✅ Clean Project Structure

---

## 🛠 Tech Stack

| Technology     | Purpose               |
| -------------- | --------------------- |
| Go             | Backend Language      |
| PostgreSQL     | Database              |
| Docker         | Containerization      |
| Docker Compose | Multi-container Setup |
| pgx            | PostgreSQL Driver     |
| net/http       | HTTP Server           |

---

# 📂 Project Structure

```text
user-management-api/
│
├── main.go                  # Application entry point
├── routes.go                # Route registration
├── handlers.go              # API handlers
├── database.go              # PostgreSQL connection
├── models.go                # User model
├── validation.go            # Input validation
├── helpers.go               # JSON response helpers
├── middleware.go            # Logging middleware
│
├── validation_test.go       # Validation tests
├── middleware_test.go       # Middleware tests
│
├── Dockerfile
├── docker-compose.yml
├── .dockerignore
├── .env
│
├── go.mod
├── go.sum
└── README.md
```

---

# ⚙️ API Endpoints

| Method | Endpoint      | Description     |
| ------ | ------------- | --------------- |
| GET    | `/users`      | Get all users   |
| GET    | `/users/{id}` | Get user by ID  |
| POST   | `/users`      | Create new user |
| PUT    | `/users/{id}` | Update user     |
| DELETE | `/users/{id}` | Delete user     |

---

# 📦 User Object

```json
{
  "name": "Yash",
  "age": 22
}
```

---

# 🚀 Getting Started

## Clone Repository

```bash
git clone https://github.com/yash-pokhriyal/user-management-api.git

cd user-management-api
```

---

# 📥 Install Dependencies

```bash
go mod tidy
```

---

# 🗄 PostgreSQL Setup

Create Database

```sql
CREATE DATABASE user_management;
```

Connect to the database.

```bash
psql user_management
```

Create the users table.

```sql
CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    name TEXT NOT NULL,
    age INTEGER NOT NULL
);
```

---

# ⚙️ Environment Variables

Create a `.env` file by copying the example:

```bash
cp .env.example .env
```

Update the values according to your local PostgreSQL configuration.

Example:

```env
DB_HOST=localhost
DB_PORT=5432
DB_USER=your_username
DB_PASSWORD=your_password
DB_NAME=user_management
DB_SSLMODE=disable

PORT=8000
```

---

# ▶️ Run Locally

```bash
go run .
```

Server runs at

```
http://localhost:8000
```

---

# 🐳 Run with Docker

Build and start containers

```bash
docker compose up --build
```

Run in background

```bash
docker compose up -d
```

Stop containers

```bash
docker compose down
```

---

# 📬 API Examples

## Create User

### Request

```http
POST /users
Content-Type: application/json
```

Body

```json
{
    "name":"Yash",
    "age":22
}
```

---

## Get All Users

```http
GET /users
```

---

## Get User by ID

```http
GET /users/1
```

---

## Update User

```http
PUT /users/1
Content-Type: application/json
```

Body

```json
{
    "name":"Yash Pokhriyal",
    "age":23
}
```

---

## Delete User

```http
DELETE /users/1
```

---

# 📤 Success Response

```json
{
    "id":1,
    "name":"Yash",
    "age":22
}
```

---

# ❌ Error Response

```json
{
    "error":"User not found"
}
```

---

# 🧪 Testing

Run all tests

```bash
go test ./...
```

Run with coverage

```bash
go test -cover
```

Generate coverage report

```bash
go test -coverprofile=coverage.out
```

View coverage

```bash
go tool cover -func=coverage.out
```

---

# 🏗 Architecture

```
                HTTP Request
                      │
                      ▼
              Logging Middleware
                      │
                      ▼
                 HTTP Handler
                      │
                      ▼
                 Validation
                      │
                      ▼
              PostgreSQL Database
                      │
                      ▼
                JSON Response
```

---

# 🚀 Future Improvements

* JWT Authentication
* Password Hashing (bcrypt)
* User Login & Registration
* Refresh Tokens
* Role-Based Authorization
* Environment Configuration Package
* Database Migrations
* Integration Tests
* Swagger Documentation
* CI/CD Pipeline
* Redis Caching
* Graceful Shutdown
* Structured Logging

---

# 📚 What I Learned

This project helped me understand:

* REST API development in Go
* HTTP routing and handlers
* CRUD operations
* PostgreSQL integration
* SQL queries using `database/sql`
* Request validation
* Middleware implementation
* JSON encoding & decoding
* Error handling
* Unit testing
* Docker & Docker Compose
* Clean backend project structure

---

# 👨‍💻 Author

**Yash Pokhriyal**

GitHub: **https://github.com/yash-pokhriyal**
