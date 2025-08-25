 .PHONY: help dev build test clean docker-build docker-run migrate-up migrate-down seed

# Default target
help:
	@echo "Available commands:"
	@echo "  dev          - Run the application in development mode"
	@echo "  build        - Build the application"
	@echo "  test         - Run tests"
	@echo "  clean        - Clean build artifacts"
	@echo "  docker-build - Build Docker image"
	@echo "  docker-run   - Run with Docker Compose"
	@echo "  migrate-up   - Run database migrations"
	@echo "  migrate-down - Rollback database migrations"
	@echo "  seed         - Seed database with sample data"

# Development
dev:
	go run cmd/server/main.go

# Build
build:
	go build -o bin/server cmd/server/main.go

# Test
test:
	go test -v ./...

# Clean
clean:
	rm -rf bin/

# Docker
docker-build:
	docker build -t byfood-api .

docker-run:
	docker-compose up --build -d

# Database
migrate-up:
	docker-compose exec byfood-postgres psql -U byfood_user -d byfood_db -f /docker-entrypoint-initdb.d/001_create_books_table.sql
	docker-compose exec byfood-postgres psql -U byfood_user -d byfood_db -f /docker-entrypoint-initdb.d/002_seed_books.sql

migrate-down:
	docker-compose exec byfood-postgres psql -U byfood_user -d byfood_db -c "DROP TABLE IF EXISTS books CASCADE;"

seed:
	docker-compose exec byfood-postgres psql -U byfood_user -d byfood_db -f /docker-entrypoint-initdb.d/002_seed_books.sql