.PHONY: help run build test clean generate migrate

# Default target
help:
	@echo "Available targets:"
	@echo "  run       - Run the server"
	@echo "  build     - Build the server binary"
	@echo "  test      - Run unit tests"
	@echo "  clean     - Clean build artifacts"
	@echo "  generate  - Generate Ent code"
	@echo "  migrate   - Run database migrations"
	@echo "  dev       - Run server in development mode"

# Run the server
run:
	go run cmd/server/main.go

# Build the server binary
build:
	go build -o bin/server cmd/server/main.go

# Run unit tests
test:
	go test -v ./...

# Clean build artifacts
clean:
	rm -rf bin/

# Generate Ent code
generate:
	go generate ./ent

# Run in development mode with auto-reload
dev:
	go run cmd/server/main.go

# Run database migrations
migrate:
	@echo "Migrations are handled automatically by Ent on startup"