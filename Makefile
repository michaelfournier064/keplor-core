.PHONY: unit integration docker-build docker-up docker-down docker prod-server coverage docker-prune

## Run pure unit tests (fast, skips integration)
unit:
	go test ./...

## Run integration tests using Testcontainers
integration:
	@echo "Running integration tests in the following files:"
	go test -tags=integration ./...


## Build all Docker images
docker-build:
	docker compose -f docker/docker-compose.yml build

## Spin up all services (db, migrate, app, mailpit, etc.)
docker-up:
	docker compose -f docker/docker-compose.yml up --build

## Bring down all services and remove volumes/networks
docker-down:
	docker compose -f docker/docker-compose.yml down -v

## Restart all services
docker: docker-down docker-up

# Runs production server
prod-server:
	go run ./cmd/server

## Generate and view coverage report
coverage:
	go test -coverprofile=coverage.out -tags=integration ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Open coverage.html in your browser to view the report."

## Clean up unused Docker resources
docker-prune:
	docker system prune -af
	docker image prune -af
	docker volume prune -f
	docker network prune -f