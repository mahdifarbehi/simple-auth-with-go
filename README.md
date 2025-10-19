# Simple Go Cookie-Based Auth Example

This repository is a minimal example of a cookie-based authentication server in Go. It demonstrates user registration, login (with session and CSRF tokens), protected endpoints, and logout.

Files
- [main.go](main.go) — main server, `http` handlers and the in-memory `users` store. See symbols: [`main.Login`](main.go), [`main.users`](main.go), [`main.register`](main.go), [`main.login`](main.go), [`main.protected`](main.go), [`main.logout`](main.go).
- [session.go](session.go) — request authorization helper. See symbols: [`main.Authorize`](session.go), [`main.ErrAuth`](session.go).
- [utils.go](utils.go) — helpers for password hashing and token generation. See symbols: [`main.hashPassword`](utils.go), [`main.checkPasswordHash`](utils.go), [`main.generateToken`](utils.go), [`main.getUsernameByToken`](utils.go).
- [go.mod](go.mod) — module and dependency definition.

Requirements
- Go 1.25.1 (as declared in [go.mod](go.mod))
- Dependency: `golang.org/x/crypto` (bcrypt)

Run
1. From the project root:
```sh
go run .
```
2. Server listens on port 8080.

API Endpoints
- POST /register
  - Form fields: `username`, `password`
  - Handler: [`main.register`](main.go)
- POST /login
  - Form fields: `username`, `password`
  - On success sets `session_token` (HttpOnly) and `csrf_token` cookies.
  - Handler: [`main.login`](main.go)
- GET /protected
  - Requires valid `session_token` cookie; uses [`main.Authorize`](session.go)
  - Handler: [`main.protected`](main.go)
- GET /logout
  - Clears cookies and server-side session token.
  - Handler: [`main.logout`](main.go)

Notes
- Passwords are hashed with bcrypt via [`main.hashPassword`](utils.go) and verified with [`main.checkPasswordHash`](utils.go).
- Session tokens and CSRF tokens are generated with [`main.generateToken`](utils.go).
- Token -> username lookup uses [`main.getUsernameByToken`](utils.go).
- Authorization errors return [`main.ErrAuth`](session.go).

Example (curl)
Register:
```sh
curl -X POST -d "username=alice&password=secret" http://localhost:8080/register
```
Login (save cookies):
```sh
curl -c cookies.txt -X POST -d "username=alice&password=secret" http://localhost:8080/login
```
Access protected endpoint using saved cookies:
```sh
curl -b cookies.txt http://localhost:8080/protected
```

Contributing
- This is a tiny demo; for production, use persistent storage, secure cookie attributes, CSRF validation on state-changing requests, and proper error handling.

License
- Unspecified — adapt for experimentation and learning.