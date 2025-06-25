# Keplor Core

Keplor Core provides reusable authentication and token services used by other Keplor projects. The repository contains only the core library packages and accompanying tests.

## Features

- User registration and authentication logic
- Password reset and email verification helpers
- Structured logging and configuration utilities
- Token generation and validation services

## Repository Layout

- `internal/` – domain logic organized by package (`auth`, `token`, `common`)
- `pkg/` – public facades wrapping the internal packages

## Getting Started

Fetch dependencies and run the tests:

```sh
go mod download
go test ./...
```

A small Makefile is provided for convenience:

```sh
make unit
```

## Environment Variables & Configuration

The configuration helpers expect certain environment variables when used in an application. See `internal/common/config.go` for detailed validation. Common variables include `PORT`, `DATABASE_URL`, SMTP settings and `ENV`.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) for guidelines.
