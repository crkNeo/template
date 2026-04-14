.PHONY: help dev build test migrate-up migrate-down clean

help:
	@echo "Available commands:"
	@echo "  make dev          - Run development server"
	@echo "  make build        - Build the application"
	@echo "  make test         - Run tests"
	@echo "  make migrate-up   - Run database migrations"
	@echo "  make migrate-down - Rollback last migration"
	@echo "  make clean        - Clean build files"

dev:
	go run cmd/api/main.go

build:
	go build -o bin/api cmd/api/main.go

test:
	go test -v ./...

migrate-up:
	@echo "Running migrations..."
	@migrate -path database/migrations -database "${DATABASE_URL}" up

migrate-down:
	@echo "Rolling back last migration..."
	@migrate -path database/migrations -database "${DATABASE_URL}" down 1

clean:
	rm -rf bin/
	go clean
