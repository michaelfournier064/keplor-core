# Contributing to Keplor Core

Thank you for contributing to Keplor Core, an internal Keplor Studios project. Please follow these guidelines to ensure code quality and maintainability.

## Project Structure

- **cmd/**: Application entry points (e.g., server startup).
- **internal/common/**: Shared utilities, configuration, and helpers.
- **internal/features/**: Feature-specific logic, organized by domain (e.g., auth).
- **migrations/**: Database migration scripts.
- **docker/**: Docker and containerization files.
- **scripts/**: Helper scripts for development.

## Getting Started

1. **Clone the repository**
2. **Install Go (1.20+)**
3. **Install dependencies:**

   ```sh
   go mod download
   ```

4. **Run the server:**

   ```sh
   go run ./cmd/server
   ```

5. **Run tests:**

   ```sh
   go test ./...
   ```

## Coding Standards

- Use idiomatic Go and follow [Effective Go](https://golang.org/doc/effective_go.html).
- Write clear, concise comments and documentation.
- Place tests in the same package as the code they test.
- Use meaningful commit messages.
- Follow internal code review and security policies.

## Commit Message Practices

Use the following format for commit messages:

```text
{type}: {item} - {description}
```

- **type**: The kind of change (e.g., feat, fix, docs, refactor, test, chore)
- **item**: The main area or file affected (e.g., auth, email, README)
- **description**: A short summary of the change

**Examples:**

- `feat: auth - add JWT token refresh endpoint`
- `fix: email - correct SMTP port parsing`
- `docs: README - clarify environment variable usage`
- `refactor: token - simplify token validation logic`
- `test: auth - add integration tests for login`
- `chore: Makefile - update test coverage target`

Keep commit messages concise and descriptive. Use the imperative mood (e.g., "add", not "added").

## Pull Requests

- Create feature branches from `main`.
- Ensure all tests pass before submitting.
- Add or update tests for new features or bug fixes.
- Reference internal tickets or tasks in your PR description.
- Use clear, descriptive PR titles and summaries.
- Assign at least one reviewer from your team.

## Security & Confidentiality

- Do not share code or documentation outside Keplor Studios.
- Report any security concerns to the security team immediately.

## Questions?

Contact your team lead or open an internal issue for assistance.
