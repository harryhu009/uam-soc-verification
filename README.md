# UAM JWT Authentication Service (Go)

A lightweight User Access Management (UAM) service implemented in Go, providing
JWT-based authentication, authorization middleware, and protected APIs.

This project demonstrates how to design a production-style authentication
service with clean architecture, modular routing, and security best practices.

---

## ✨ Features

- JWT-based login authentication
- Middleware-based authorization (Bearer Token)
- Protected API endpoints (`/me`)
- Clean project structure using `internal/`
- Ready for extension with RBAC and database integration

---

## 🏗 Project Structure

uam-jwt-auth-service/
├── cmd/
│ └── server/
│ └── main.go # Application entry point
├── internal/
│ └── http/
│ ├── router.go # Route registration
│ ├── auth.go # Authentication logic
│ └── middleware.go # JWT authorization middleware
├── go.mod
├── go.sum
└── README.md

---

## 🚀 Getting Started

### 1. Run the server

```bash
go run ./cmd/server
Server will start on:
http://localhost:8080

Health Check:
curl http://localhost:8080/healthz

Response:
{"ok": true}

Login (Get JWT Token)

curl -X POST http://localhost:8080/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"test@example.com","password":"password"}'

Response:
{
  "access_token": "<JWT_TOKEN>"
}

Access Protected API:
curl http://localhost:8080/me \
  -H "Authorization: Bearer <JWT_TOKEN>"

Response:
{
  "user": {
    "sub": "test@example.com",
    "role": "verifier",
    "exp": 1768590742
  }
}

Security Notes

	- JWT tokens are signed using HS256

	- Authorization is enforced via middleware

	- Token expiration is validated on each request

Future Improvements

	- Persistent user storage (PostgreSQL)

	- Password hashing with bcrypt

	- Role-Based Access Control (RBAC)

	- Refresh token support

	- Audit logging

Author

Built by Harry Hu
GitHub: https://github.com/harryhu009
