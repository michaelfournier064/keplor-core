# Contributing to Keplor Core

Thank you for contributing to Keplor Core. This repository contains the shared authentication and token packages used by Keplor projects.

## Project Structure

- **internal/** – implementation packages (auth, token, common)
- **pkg/** – public facades wrapping the internal code

## Getting Started

1. **Clone the repository**
2. **Install Go (1.20+)**
3. **Install dependencies:**

   ```sh
   go mod download
   ```

4. **Run the tests:**

   ```sh
   go test ./...
   ```

## Coding Standards

- Use idiomatic Go and follow [Effective Go](https://golang.org/doc/effective_go.html).
- Write clear, concise comments and documentation.
- Place tests in the same package as the code they test.
- Use meaningful commit messages.

## Pull Requests

- Create feature branches from `main`.
- Ensure all tests pass before submitting.
- Add or update tests for new features or bug fixes.
- Use clear, descriptive PR titles and summaries.

## Security & Confidentiality

- Do not share code or documentation outside Keplor Studios.
- Report any security concerns to the security team immediately.

## Questions?

Contact your team lead or open an internal issue for assistance.
