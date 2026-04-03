.PHONY: build run-api run-worker up down migrate-up migrate-down sqlc tidy test lint

# Build both binaries locally
build:
	go build -o bin/api ./cmd/api
	go build -o bin/worker ./cmd/worker

# Run API server locally (requires DB and Redis running)
run-api:
	go run ./cmd/api

# Run worker locally (requires DB, Redis, and ffmpeg)
run-worker:
	go run ./cmd/worker

# Docker compose
up:
	docker compose up --build -d

down:
	docker compose down

logs:
	docker compose logs -f

logs-api:
	docker compose logs -f api

logs-worker:
	docker compose logs -f worker

# Database migrations (requires migrate CLI or use docker)
migrate-up:
	docker compose run --rm migrate

migrate-down:
	docker run --rm -v $(PWD)/db/migrations:/migrations --network host \
		migrate/migrate:v4.17.0 \
		-path /migrations \
		-database "postgres://clipper:clipper_secret@localhost:5432/clipper?sslmode=disable" \
		down 1

# Generate SQLC code
sqlc:
	sqlc generate

# Go module management
tidy:
	go mod tidy

# Run tests
test:
	go test ./... -v

# Vet
vet:
	go vet ./...

# Quick health check
health:
	curl -s http://localhost:8080/health | jq .

# Upload a test video
upload-test:
	@echo "Usage: make upload-test FILE=path/to/video.mp4"
	@test -n "$(FILE)" || (echo "FILE is required" && exit 1)
	curl -X POST http://localhost:8080/videos \
		-F "video=@$(FILE)" | jq .
