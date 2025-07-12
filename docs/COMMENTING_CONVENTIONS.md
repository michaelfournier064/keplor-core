# Keplor Core Commenting Guide

This guide describes the best practices for writing comments and documentation in the Keplor Core codebase. Following these standards ensures your code is clear, maintainable, and that our API documentation is always high quality.

---

## 1. Package Comments

Every package should start with a block comment describing its purpose and main responsibilities.

```go
// Package auth provides authentication and authorization functionality for the Keplor Core API.
// It includes user registration, login, email verification, password management, and account management.
package auth
```

---

## 2. File Comments (Optional)

Use a file-level comment if the file has a unique or complex purpose not obvious from the package comment.

```go
// handler.go contains HTTP handlers for user authentication endpoints.
```

---

## 3. Type and Struct Comments

Every exported type, struct, or interface should have a comment starting with its name.

```go
// RegisterRequest represents the payload for user registration.
type RegisterRequest struct {
    // ...
}
```

---

## 4. Function and Method Comments

Every exported function or method should have a comment starting with its name, describing what it does, its parameters, and return values.

For HTTP handlers, include endpoint path, method, request/response types, authentication requirements, and tags for grouping. This improves documentation extraction.

```go
// LoginHandler authenticates a user and returns a JWT token.
//
// Endpoint: POST /api/v1/auth/login
// Request: LoginRequest
// Response: LoginResponse
// Auth: Not required
// @tag Auth
func (h *HTTPHandler) LoginHandler(w http.ResponseWriter, r *http.Request) {
    // ...
}
```

---

## 5. Field Comments

For struct fields, use inline comments if the field's purpose isn't obvious.

```go
type User struct {
    ID       uuid.UUID `json:"id"`    // Unique user identifier
    Email    string    `json:"email"` // User's email address
}
```

---

## 6. Inline Comments

Use sparingly, only for non-obvious logic or important caveats.

```go
// This is a workaround for a known bug in the library
if err := doSomething(); err != nil {
    // ...
}
```

---

## 7. DTOs (Data Transfer Objects)

Comment all exported DTOs, describing the purpose of each field and any validation constraints.

```go
// RegisterRequest represents the payload for user registration.
type RegisterRequest struct {
    Email    string `json:"email" validate:"required,email"`   // User's email address
    Username string `json:"username" validate:"required,min=3"` // Chosen username
    Password string `json:"password" validate:"required,min=8"` // User's password
}
```

---

## 8. Error Variables

Comment all exported error variables, describing when they are returned.

```go
// ErrUserNotFound is returned when a user cannot be found in the database.
var ErrUserNotFound = errors.New("user not found")
```

---

## 9. General Tips

- Comments should be clear, concise, and use proper English.
- Avoid stating the obvious; focus on why, not just what.
- Update comments when code changes.
- Use doc comments for all exported symbols.

---

## 10. Example: Good Handler Comment

```go
// LoginHandler authenticates a user and returns a JWT token.
//
// Accepts a JSON body with identifier (email or username) and password.
// Returns a JWT token and user info on success, or an error on failure.
func (h *HTTPHandler) LoginHandler(w http.ResponseWriter, r *http.Request) {
    // ...
}
```

---

## 11. Example: Good DTO Comment

```go
// LoginRequest represents the payload for user authentication.
type LoginRequest struct {
    Identifier string `json:"identifier" validate:"required"` // Email or username
    Password   string `json:"password" validate:"required"`  // User's password
}
```

---

## 12. Example: Good Error Variable Comment

```go
// ErrInvalidToken is returned when a JWT token is invalid or expired.
var ErrInvalidToken = errors.New("invalid token")
```

---

## 13. Documentation Extraction Checklist

- [ ] Handler comments include endpoint path and method
- [ ] DTO fields have inline comments
- [ ] Error variables are documented
- [ ] Use `@tag` for endpoint grouping
- [ ] Use `@endpoint` for custom paths
- [ ] Comments are clear, concise, and up-to-date
