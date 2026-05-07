include .env
export

# ── Development ────────────────────────────────────────────────
.PHONY: dev run build

dev:
	go run cmd/api/main.go

run: dev

build:
	go build -o bin/api cmd/api/main.go

# ── Database Migrations ───────────────────────────────────────
.PHONY: migrate-up migrate-down migrate-create

migrate-up:
	migrate -path internal/database/migrations -database "$(DATABASE_URL)" up

migrate-down:
	migrate -path internal/database/migrations -database "$(DATABASE_URL)" down

migrate-force:
	migrate -path internal/database/migrations -database "$(DATABASE_URL)" force 1

migrate-create:
	@read -p "Migration name: " name; \
	migrate create -ext sql -dir internal/database/migrations -seq $$name

# ── Seeders ────────────────────────────────────────────────────
.PHONY: seed

seed:
	go run cmd/seed/main.go

# ── SQLC ───────────────────────────────────────────────────────
.PHONY: sqlc

sqlc:
	sqlc generate

# ── Helpers ────────────────────────────────────────────────────
.PHONY: tidy test

tidy:
	go mod tidy

test:
	go test ./... -v

# ── Swagger ────────────────────────────────────────────────
.PHONY: swag init

swaggo:
	swag init -g cmd/server/main.go 