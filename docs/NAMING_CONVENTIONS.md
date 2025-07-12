# Keplor Core Naming Convention Guide

This guide describes the naming conventions for all code in the Keplor Core repository. Consistent naming makes the codebase easier to read, maintain, and extend.

---

## 1. Packages

- Use **lowercase**, short, descriptive names.
- No underscores or hyphens.
- Use singular nouns unless the package is a collection.

**Examples:**

- `auth`, `user`, `token`, `utils`, `service`, `logger`

---

## 2. Files

- Use **lowercase**.
- Use underscores to separate words if needed.
- Name after the main type or purpose.

**Examples:**

- `handler.go`, `service.go`, `dto.go`, `repository.go`, `logger.go`, `middleware.go`

---

## 3. Types, Structs, and Interfaces

- Use **PascalCase** (UpperCamelCase).
- Suffix interfaces with `er` (e.g., `Repository`, `Service`, `Handler`).
- Use descriptive names for structs and DTOs.

**Examples:**

- `User`, `RegisterRequest`, `TokenService`, `UserRepository`, `EmailHandler`

---

## 4. Functions and Methods

- Use **PascalCase** for exported, **camelCase** for unexported.
- HTTP handler methods: `RegisterHandler`, `LoginHandler`, `UpdateUserHandler`.
- Service methods: `Register`, `Login`, `UpdateUser`.

**Examples:**

- `func RegisterHandler(w http.ResponseWriter, r *http.Request)`
- `func (s *Service) Register(ctx context.Context, req *RegisterRequest) (*RegisterResponse, error)`
- `func validateEmail(email string) error`

---

## 5. Variables and Fields

- Use **camelCase**.
- Be descriptive but concise.

**Examples:**

- `userID`, `accessToken`, `dbConn`, `email`, `password`

---

## 6. Constants

- Use **PascalCase** for exported, **ALL_CAPS** for unexported or grouped.
- Prefix with type or context if needed.

**Examples:**

- `DefaultTimeout`, `ErrUserNotFound`, `MaxUsernameLength`
- `const MAX_RETRIES = 3`

---

## 7. DTOs (Data Transfer Objects)

- Suffix with `Request` or `Response`.
- Fields should use camelCase and include JSON tags matching the API contract.
- Example:

  ```go
  type RegisterRequest struct {
      Email    string `json:"email"`    // User's email address
      Username string `json:"username"` // Chosen username
      Password string `json:"password"` // User's password
  }
  ```

---

## 8. Error Variables

- Prefix with `Err`.
- Use descriptive names.

**Examples:**

- `ErrInvalidToken`, `ErrUserExists`, `ErrUnauthorized`, `ErrDatabaseUnavailable`

---

## 9. Test Files and Mocks

- Suffix test files with `_test.go`.
- Use `mock` or `fake` as a prefix for mock types.

**Examples:**

- `user_service_test.go`, `mock_user_repository.go`, `fake_email_service.go`

---

## 10. Example: Good Naming in a Handler

```go
// RegisterHandler handles user registration requests.
func (h *HTTPHandler) RegisterHandler(w http.ResponseWriter, r *http.Request) {
    // ...
}

// RegisterRequest represents the payload for user registration.
type RegisterRequest struct {
    Email    string `json:"email"`
    Username string `json:"username"`
    Password string `json:"password"`
}

// ErrUserExists is returned when a user already exists with the given email.
var ErrUserExists = errors.New("user already exists")
```

---

## 11. Example: Good Naming in a Service

```go
// UserService provides user-related business logic.
type UserService struct {
    repo UserRepository
}

// Register creates a new user account.
func (s *UserService) Register(ctx context.Context, req *RegisterRequest) (*RegisterResponse, error) {
    // ...
}
```

---

## 12. Summary Checklist

- [ ] Packages are lowercase, short, and descriptive
- [ ] Files are lowercase, use underscores if needed
- [ ] Types, structs, and interfaces use PascalCase
- [ ] Functions and methods use PascalCase (exported) or camelCase (unexported)
- [ ] Variables and fields use camelCase
- [ ] Constants use PascalCase (exported) or ALL_CAPS (unexported)
- [ ] DTOs are suffixed with Request/Response
- [ ] Error variables are prefixed with Err
- [ ] Test files are suffixed with _test.go

---

## 13. Document Generation Checklist

- [ ] DTOs use `Request`/`Response` suffixes
- [ ] Handler functions follow naming conventions
- [ ] Error variables are prefixed and documented
- [ ] Fields have clear JSON tags
