# Running Kakeibo locally

How to start the app for day-to-day use with your real data.

## Prerequisites

- Docker Desktop running
- Go, Make, Node 22 and pnpm on the `PATH`
- `pnpm install` run once at the repo root
- A `.env` at the repo root (copy `.env.example` and fill in `OWNER_EMAIL`, `OWNER_PASSWORD`, `JWT_SECRET`, `JOB_SECRET`; generate secrets with `openssl rand -hex 32`)

## Start

Open two terminals at the repo root.

1. API (starts Postgres, backs up, migrates, then runs the API on `:8080`):

   ```sh
   make dev
   ```

   Check: `curl localhost:8080/healthz` returns `{"status":"ok"}`.

2. Web app (Vite on `:5173`, proxies API calls to `:8080`):

   ```sh
   pnpm --filter @kakeibo/web dev
   ```

3. Open <http://localhost:5173> and sign in with `OWNER_EMAIL` / `OWNER_PASSWORD` from `.env`.

## Stop

- `Ctrl+C` in both terminals.
- `make db-down` to stop Postgres. Data stays in the Docker volume `pgdata`.
- **Never** run `docker compose down -v`: it deletes the volume and all your data.

## Backups

- Every `make dev` writes `backups/pre-migrate-<time>.dump` first (last 20 kept).
- `make backup` writes `backups/kakeibo-<time>.dump` (never pruned). Copy these off the machine now and then.
- Check a backup: `make restore FILE=backups/<file>.dump` (restores into `kakeibo_restore`).
- Replace real data from a backup: stop the API, then `make restore FILE=backups/<file>.dump DB=kakeibo FORCE=1`.

## Demo mode

`DEMO_MODE=true make dev` uses a separate `kakeibo_demo` database seeded with fake data. It never touches your real `kakeibo` database.

## Troubleshooting

| Symptom                                | Fix                                                                  |
| -------------------------------------- | -------------------------------------------------------------------- |
| `make dev` fails connecting to Docker  | Start Docker Desktop and retry                                       |
| Port 5432 already in use               | Stop the other Postgres (or local service) using it                  |
| Port 8080 / 5173 already in use        | Close the previous `make dev` / Vite terminal                        |
| Vite: "Found another Vite dev process" | One is already running; just open <http://localhost:5173>            |
| Web app loads but API calls fail       | The API is not running; check the `make dev` terminal                |
| Login rejected                         | Check `OWNER_EMAIL` / `OWNER_PASSWORD` in `.env`, restart `make dev` |
