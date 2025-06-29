.PHONY: test test-unit test-integration test-coverage test-benchmark test-race clean help

## Run all tests
test:
	@echo "🧪 Running all tests..."
	go test -v ./...

## Run unit tests only
test-unit:
	@echo "🧪 Running unit tests..."
	go test -v ./tests/unit/...

## Run integration tests only
test-integration:
	@echo "🔗 Running integration tests..."
	go test -v ./tests/integration/...

## Run tests with coverage
test-coverage:
	@echo "📊 Running tests with coverage..."
	@mkdir -p coverage
	go test -v -coverprofile=coverage/coverage.out -covermode=atomic ./...
	go tool cover -html=coverage/coverage.out -o coverage/coverage.html
	@echo "📈 Coverage report: coverage/coverage.html"

## Run benchmarks
test-benchmark:
	@echo "⚡ Running benchmarks..."
	go test -bench=. -benchmem ./tests/...

## Run race detection
test-race:
	@echo "🏁 Running race detection..."
	go test -race ./...

## Clean test artifacts
clean:
	@echo "🧹 Cleaning test artifacts..."
	@rm -rf coverage/
	@rm -f test.log
	@echo "✅ Cleanup completed"

## Docker commands (existing)
docker-build:
	docker compose -f docker/docker-compose.yml build

docker-up:
	docker compose -f docker/docker-compose.yml up --build

docker-down:
	docker compose -f docker/docker-compose.yml down -v

docker: docker-down docker-up

prod-server:
	go run ./cmd/server

coverage:
	go test -coverprofile=coverage.out -tags=integration ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Open coverage.html in your browser to view the report."

docker-prune:
	docker system prune -af
	docker image prune -af
	docker volume prune -f
	docker network prune -f

## Help
help:
	@echo "Available test commands:"
	@echo "  test          - Run all tests"
	@echo "  test-unit     - Run unit tests only"
	@echo "  test-integration - Run integration tests only"
	@echo "  test-coverage - Run tests with coverage report"
	@echo "  test-benchmark - Run benchmarks"
	@echo "  test-race     - Run race detection"
	@echo "  clean         - Clean test artifacts"
	@echo ""
	@echo "Or use go commands directly:"
	@echo "  go test -v ./...                    # All tests"
	@echo "  go test -v ./tests/unit/...         # Unit tests"
	@echo "  go test -v ./tests/integration/...  # Integration tests"
	@echo "  go test -coverprofile=coverage.out ./...  # With coverage"