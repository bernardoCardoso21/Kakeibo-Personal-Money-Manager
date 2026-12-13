DATABASE_URL ?= postgres://kakeibo:kakeibo@localhost:5432/kakeibo?sslmode=disable

.PHONY: dev test lint gen db-up db-down migrate migrate-down check-fast

dev: db-up migrate
	cd server && DATABASE_URL="$(DATABASE_URL)" go run ./cmd/api

test:
	cd server && go test ./...
	@if [ -f pnpm-lock.yaml ]; then pnpm turbo test; fi

lint:
	cd server && test -z "$$(gofumpt -l .)" && golangci-lint run ./...
	@if [ -f pnpm-lock.yaml ]; then pnpm turbo lint; fi

gen:
	@echo "no generators yet (added in Phase 1)"

db-up:
	docker compose up -d --wait postgres

db-down:
	docker compose down

migrate:
	cd server && DATABASE_URL="$(DATABASE_URL)" go run ./cmd/migrate up

migrate-down:
	cd server && DATABASE_URL="$(DATABASE_URL)" go run ./cmd/migrate reset

check-fast:
	cd server && go build ./... && go vet ./...
