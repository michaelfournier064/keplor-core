# keplor-core Project

## Overview

Keplor Core is a modern Go application for authentication, password reset, and user management, featuring production-ready logging and email integration.

## Features

- User registration and login with JWT authentication
- Password reset via email (SMTP)
- Graceful server shutdown
- Structured logging
- Environment-based configuration
- Health check endpoint (`/health`)
- Docker and Docker Compose support for local development
- Unit and integration tests (with Testcontainers-based integration)
- All database migrations are handled automatically by GORM's AutoMigrate.**

## Repository Layout

- `.github/`   - GitHub Actions, issue templates, and CI/CD configuration
- `cmd/`       - entry points for binaries (server)
- `common/`    - shared utilities and helpers
- `config/`    - configuration files and helpers
- `docker/`    - Docker and Docker Compose files
- `docs/`      - documentation, OpenAPI specs, and conventions
- `internal/`  - application code grouped by bounded context

## Getting Started

### Prerequisites

- Go (version 1.20 or higher recommended)
- PostgreSQL database
- SMTP credentials for email sending
- Docker (for Testcontainers and local development)

### Installation

1. Clone the repository:

   ```sh
   git clone https://github.com/KeplorStudios/keplor-core.git
   ```

2. Navigate to the project directory:

   ```sh
   cd keplor-core
   ```

3. Download Go dependencies:

   ```sh
   go mod download
   ```

4. Create a `.env` file and set the required variables:

   ```sh
   touch .env
   # Edit .env with your configuration
   ```

### Running the Application

To start the server locally (ensure your `.env` is configured and Postgres is running):

```sh
go run ./cmd/server
```

Or build and run with Docker Compose:

```sh
docker compose -f docker/docker-compose.yml up --build
```

**Note:** The Docker setup automatically handles database migrations through the server's built-in automigration feature. No separate migration container is needed.

### Database Migrations

Database migrations are fully automated using GORM's AutoMigrate feature. When the server starts, it automatically creates or updates tables for all registered models.

**How migrations work:**

- Models are registered in the code (see `registerModelsForMigration()` in `cmd/server/migration.go`).
- The server calls `database.RunMigrations(db)`, which uses GORM's AutoMigrate to sync the schema.
- If migration fails, the server logs the error and exits.

**What you need to do:**

1. Register any new or changed models using `database.RegisterModels()` before starting the server.
2. Set the `DATABASE_URL` environment variable in your `.env` file for PostgreSQL connection.
3. Start the server (`go run ./cmd/server` or use Docker Compose). Migrations will run automatically.

**No manual migration scripts or separate migration containers are needed.**

If you add new models or change existing ones, simply update the registration and restart the server. The schema will be updated automatically.

### Server Health Check

To check if the server is running, visit:

```Text
http://localhost:2413/api/health
```

### Running Tests

- **Unit tests:**

  ```sh
  make unit
  ```

- **Integration tests (uses Testcontainers):**

  ```sh
  make integration
  ```

### Test Coverage

- To generate and view a coverage report locally:

  ```sh
  make coverage
  # Then open coverage.html in your browser
  ```

- CI enforces 100% coverage on all pushes and pull requests.

### Linting and Formatting

- Format code:

  ```sh
  go fmt ./...
  ```

- Lint code (requires golangci-lint):

  ```sh
  golangci-lint run ./...
  ```

- (Recommended) Add a linter such as `golangci-lint` for static analysis. See `.golangci.yml` for configuration.

### Security

- **Never commit real secrets or production credentials to `.env` files. Use placeholders for examples.**
- Static security analysis is run in CI using `gosec`.
- Secret scanning is performed in CI using TruffleHog.

### CI/CD

- All pushes and pull requests are checked by GitHub Actions for:
  - Unit and integration tests
  - Code coverage (must be 100%)
  - Linting and static analysis
  - Security scanning
  - Docker build
- Dependency updates are managed by Dependabot (enable in repo settings).

### Documentation

- All exported functions and types are documented with GoDoc comments.
- To generate GoDoc locally:

  ```sh
  godoc -http=:6060
  # Then visit http://localhost:6060/pkg/github.com/KeplorStudios/keplor-core
  ```

## API Documentation

### Authentication Endpoints

- **POST /api/auth/register**
  - Registers a new user.
  - Request body: `{ "email": "user@example.com", "username": "user", "password": "pass" }`
  - Response: `{ "success": true, "data": { "email": "user@example.com", "username": "user" } }`

- **POST /api/auth/login**
  - Authenticates a user and returns a JWT.
  - Request body: `{ "email": "user@example.com", "password": "pass" }`
  - Response: `{ "success": true, "data": { "token": "<jwt>" } }`
  - The returned token is valid for **6 hours** and should be sent in the
    `Authorization: Bearer <jwt>` header when calling protected endpoints such as
    `PUT /api/auth/update-user` and `DELETE /api/auth/delete-account`.

- **POST /api/auth/email-verification**
  - Verifies a user's email address using a token sent via email.
  - Request body: `{ "token": "<verification-token>" }`
  - Response: `{ "success": true, "data": { "email": "user@example.com", "email_verified": true } }`

- **POST /api/auth/forgot-password**
  - Requests a password reset email.
  - Request body: `{ "email": "user@example.com" }`
  - Response: `{ "message": "If the email exists, a reset link will be sent." }`

- **POST /api/auth/password-reset**
  - Resets the password using a token.
  - Request body: `{ "token": "<reset-token>", "new_password": "newpass" }`
  - Response: `{ "message": "If the token is valid, your password has been reset." }`

- **PUT /api/auth/update-user**
  - Updates the authenticated user's email, username, or password.
  - Requires an `Authorization: Bearer <jwt>` header from the login response.
  - Request body: `{ "email": "new@example.com", "username": "newuser", "password": "newpass" }`
  - Response: `{ "success": true, "data": { "success": true, "message": "User updated successfully" } }`

- **DELETE /api/auth/delete-account**
  - Deletes a user account (requires confirmation string and JWT).
  - Requires an `Authorization: Bearer <jwt>` header from the login response.
  - Request body: `{ "email": "user@example.com", "password": "pass", "confirmation": "DELETE <username>" }`
  - Response: `{ "success": true, "message": "Account deleted" }`

### Health Check

- **GET /api/health**
  - Returns 200 OK if the service is healthy.

### OpenAPI/Swagger

- The OpenAPI specification for the Keplor Core API is located at `docs/openapi.yaml`.
- To view interactive API docs locally:
  1. Open [https://editor.swagger.io/](https://editor.swagger.io/)
  2. Click "File" > "Import File" and select `docs/openapi.yaml` from this repository.
  3. You can now explore and test the API interactively.
- You can also use tools like [Redocly CLI](https://github.com/Redocly/redoc) or [Swagger UI Docker](https://hub.docker.com/r/swaggerapi/swagger-ui) to serve the docs locally.

## Usage Examples

**Register a user:**

```sh
curl -X POST http://localhost:2413/api/auth/register \
  -H "Content-Type: application/json" \
  -d '{"email":"user@example.com","username":"user","password":"pass"}'
```

**Login:**

```sh
curl -X POST http://localhost:2413/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"user@example.com","password":"pass"}'
```

**Request password reset:**

```sh
curl -X POST http://localhost:2413/api/auth/forgot-password \
  -H "Content-Type: application/json" \
  -d '{"email":"user@example.com"}'
```

**Reset password:**

```sh
curl -X POST http://localhost:2413/api/auth/password-reset \
  -H "Content-Type: application/json" \
  -d '{"token":"<reset-token>","new_password":"newpass"}'
```

**Verify email:**

```sh
curl -X POST http://localhost:2413/api/auth/email-verification \
  -H "Content-Type: application/json" \
  -d '{"token":"<verification-token>"}'
```

**Update user (requires JWT):**

```sh
curl -X PUT http://localhost:2413/api/auth/update-user \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <jwt>" \
  -d '{"email":"new@example.com","username":"newuser","password":"newpass"}'
```

**Delete account:**

```sh
curl -X DELETE http://localhost:2413/api/auth/delete-account \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <jwt>" \
  -d '{"email":"user@example.com","password":"pass","confirmation":"DELETE user"}'
```

## Environment Variables & Configuration

| Variable          | Description                        | Required                           | Example                  |
|-------------------|------------------------------------|------------------------------------|--------------------------|
| PORT              | HTTP server port                   | Yes                                | 2413                     |
| DATABASE_URL      | Database connection string         | Yes                                | postgres://...           |
| SMTP_HOST         | SMTP server host                   | Yes                                | mailpit                  |
| SMTP_PORT         | SMTP server port                   | Yes                                | 1025                     |
| SMTP_USERNAME     | SMTP username                      | Dev/Test: No, Prod: Yes            | testuser                 |
| SMTP_PASSWORD     | SMTP password                      | Dev/Test: No, Prod: Yes            | testpass                 |
| SMTP_FROM         | Sender email address               | Yes                                | <noreply@example.com>    |
| SHUTDOWN_TIMEOUT  | Graceful shutdown timeout (seconds)| No                                 | 10                       |
| JWT_SECRET        | JWT signing secret                 | Yes                                | supersecret              |
| ENV               | Environment (dev, test, prod)      | No                                 | development              |

- In development/test, SMTP_USERNAME and SMTP_PASSWORD are optional.
- Never commit real secrets to version control.

## Dependency Management

- This project uses Go modules for dependency management. The `vendor/` directory is ignored via `.gitignore` and is not required for builds or CI. If present, it can be safely removed.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) for guidelines.
