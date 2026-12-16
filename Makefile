DATABASE_URL ?= postgres://kakeibo:kakeibo@localhost:5432/kakeibo?sslmode=disable

ifeq ($(DEMO_MODE),true)
DATABASE_URL := postgres://kakeibo:kakeibo@localhost:5432/kakeibo_demo?sslmode=disable
endif

.PHONY: demo-db dev test e2e lint lint-api gen db-up db-down migrate migrate-down check-fast

dev: db-up demo-db migrate
	@if [ "$(DEMO_MODE)" = "true" ]; then cd server && DATABASE_URL="$(DATABASE_URL)" go run ./cmd/seed; fi
	cd server && DATABASE_URL="$(DATABASE_URL)" go run ./cmd/api

# DEMO_MODE=true uses its own database so demo data never shares one with real data.
demo-db:
	@if [ "$(DEMO_MODE)" = "true" ]; then 		docker compose exec -T postgres psql -U kakeibo -d kakeibo -tc "SELECT 1 FROM pg_database WHERE datname = 'kakeibo_demo'" | grep -q 1 		|| docker compose exec -T postgres psql -U kakeibo -d kakeibo -c "CREATE DATABASE kakeibo_demo"; 	fi

test:
	cd server && go test ./...
	@if [ -f pnpm-lock.yaml ]; then pnpm turbo test; fi

e2e:
	pnpm --filter @kakeibo/web e2e

lint: lint-api
	cd server && test -z "$$(gofumpt -l .)" && golangci-lint run ./...
	@if [ -f pnpm-lock.yaml ]; then pnpm turbo lint; fi

SQLC_IMAGE := sqlc/sqlc:1.31.1

gen:
	cd server && go tool oapi-codegen -config oapi-codegen.yaml ../api/openapi.yaml
	cp api/openapi.yaml server/internal/http/apispec/openapi.yaml
	docker run --rm -v "$(CURDIR)/server:/src" -w /src $(SQLC_IMAGE) generate
	pnpm --filter @kakeibo/api-client gen

lint-api:
	pnpm exec redocly lint api/openapi.yaml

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
