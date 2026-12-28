ENV_KEYS := PORT APP_TIMEZONE DATABASE_URL JWT_SECRET JOB_SECRET OWNER_EMAIL OWNER_PASSWORD COOKIE_SECURE DEMO_MODE

# Load .env, but let variables set in the shell (e.g. DEMO_MODE=true make dev) win over it.
$(foreach k,$(ENV_KEYS),$(if $(filter environment,$(origin $(k))),$(eval SHELL_$(k) := $($(k)))))
-include .env
$(foreach k,$(ENV_KEYS),$(if $(SHELL_$(k)),$(eval $(k) := $(SHELL_$(k)))))
DATABASE_URL ?= postgres://kakeibo:kakeibo@localhost:5432/kakeibo?sslmode=disable

ifeq ($(DEMO_MODE),true)
DATABASE_URL := postgres://kakeibo:kakeibo@localhost:5432/kakeibo_demo?sslmode=disable
endif

export $(ENV_KEYS)

.PHONY: demo-db dev test test-install e2e tour lint lint-api gen db-up db-down migrate migrate-down check-fast backup pre-migrate-backup restore

BACKUP_DIR := backups
PRE_MIGRATE_KEEP := 20
PSQL := docker compose exec -T postgres psql -U kakeibo -v ON_ERROR_STOP=1

# The local kakeibo database holds the owner's only copy of their real data.
REAL_DB := $(filter %/kakeibo,$(firstword $(subst ?, ,$(DATABASE_URL))))

dev: db-up demo-db migrate
	@if [ "$(DEMO_MODE)" = "true" ]; then cd server && DATABASE_URL="$(DATABASE_URL)" go run ./cmd/seed; fi
	cd server && DATABASE_URL="$(DATABASE_URL)" go run ./cmd/api

# DEMO_MODE=true uses its own database so demo data never shares one with real data.
demo-db:
	@if [ "$(DEMO_MODE)" = "true" ]; then 		docker compose exec -T postgres psql -U kakeibo -d kakeibo -tc "SELECT 1 FROM pg_database WHERE datname = 'kakeibo_demo'" | grep -q 1 		|| docker compose exec -T postgres psql -U kakeibo -d kakeibo -c "CREATE DATABASE kakeibo_demo"; 	fi

test:
	cd server && go test ./...
	@if [ -f pnpm-lock.yaml ]; then pnpm turbo test; fi

test-install:
	node --test --test-reporter=spec install/smoke.test.mjs

e2e:
	pnpm --filter @kakeibo/web e2e

tour:
	pnpm --filter @kakeibo/web tour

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

migrate: pre-migrate-backup
	cd server && DATABASE_URL="$(DATABASE_URL)" go run ./cmd/migrate up

migrate-down:
	@if [ -n "$(REAL_DB)" ] && [ "$(CONFIRM)" != "kakeibo" ]; then echo "migrate-down: this wipes the real kakeibo database; run 'make backup' and pass CONFIRM=kakeibo"; exit 1; fi
	cd server && DATABASE_URL="$(DATABASE_URL)" go run ./cmd/migrate reset

backup:
	@mkdir -p $(BACKUP_DIR)
	@f="$(BACKUP_DIR)/$(or $(BACKUP_PREFIX),kakeibo)-$$(date +%Y%m%d-%H%M%S).dump"; 	docker compose exec -T postgres pg_dump -U kakeibo -d kakeibo -Fc > "$$f" && test -s "$$f" && echo "backup: $$f" 	|| { rm -f "$$f"; echo "backup failed"; exit 1; }

pre-migrate-backup: db-up
	@if [ -n "$(REAL_DB)" ]; then 	"$(MAKE)" --no-print-directory backup BACKUP_PREFIX=pre-migrate && 	ls -1t $(BACKUP_DIR)/pre-migrate-*.dump | tail -n +$$(($(PRE_MIGRATE_KEEP) + 1)) | xargs -r rm -f; 	fi

# make restore FILE=backups/x.dump [DB=kakeibo_restore]; DB=kakeibo also needs FORCE=1 and backs up first.
restore: db-up
	@test -f "$(FILE)" || { echo "usage: make restore FILE=backups/<file>.dump [DB=kakeibo_restore] [FORCE=1]"; exit 1; }
	@db="$(or $(DB),kakeibo_restore)"; 	echo "$$db" | grep -Eq '^[a-z_][a-z0-9_]*$$' || { echo "restore: invalid database name $$db"; exit 1; }; 	if [ "$$db" = "kakeibo" ]; then 	  [ "$(FORCE)" = "1" ] || { echo "restore: overwriting kakeibo needs FORCE=1 (stop the API first)"; exit 1; }; 	  "$(MAKE)" --no-print-directory backup BACKUP_PREFIX=pre-restore || exit 1; 	fi; 	$(PSQL) -d postgres -c "DROP DATABASE IF EXISTS $$db WITH (FORCE)" -c "CREATE DATABASE $$db" && 	docker compose exec -T postgres pg_restore -U kakeibo -d "$$db" --no-owner --exit-on-error < "$(FILE)" && 	echo "restored $(FILE) into $$db"

check-fast:
	cd server && go build ./... && go vet ./...
