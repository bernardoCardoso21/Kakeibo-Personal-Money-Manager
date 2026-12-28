# Running Kakeibo locally

How to start the app from source for day-to-day use with your real data. To only use the app, follow the [install guide](install.md) instead: it needs nothing but Docker.

The two ways keep separate data. This one uses the `kakeibo` database in the Docker volume `kakeibo-personal-money-manager_pgdata`, and the install guide's uses `kakeibo-home_pgdata`.

## Prerequisites

- Docker Desktop running
- Go, Make, Node 22 and pnpm on the `PATH`
- `pnpm install` run once at the repo root
- A `.env` at the repo root (copy `.env.example` and fill in `OWNER_EMAIL`, `OWNER_PASSWORD`, `JWT_SECRET`, `JOB_SECRET`; generate secrets with `openssl rand -hex 32`). `make` loads `.env`; variables set in the shell win over it. Never put real values in `.env.example`, which is committed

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

- Every `make dev` writes `backups/pre-migrate-<time>.dump` first (last 20 kept), and so does `make migrate`.
- `make backup` writes `backups/kakeibo-<time>.dump` (never pruned). Copy these off the machine now and then.
- Check a backup: `make restore FILE=backups/<file>.dump` (restores into `kakeibo_restore`, or `DB=<name>`).
- Replace real data from a backup: stop the API, then `make restore FILE=backups/<file>.dump DB=kakeibo FORCE=1`. It saves a `pre-restore-<time>.dump` first.
- `make migrate-down` refuses to run on `kakeibo` unless you pass `CONFIRM=kakeibo`.

## Demo mode

`DEMO_MODE=true make dev` uses a separate `kakeibo_demo` database seeded with fake data. E2E tests use `kakeibo_e2e` and the recorded tour uses `kakeibo_tour`. None of them touches your real `kakeibo` database.

## Troubleshooting

| Symptom                                | Fix                                                                                                                                                                          |
| -------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `make dev` fails connecting to Docker  | Start Docker Desktop and retry                                                                                                                                               |
| Port 5432 already in use               | Stop the other Postgres (or local service) using it                                                                                                                          |
| Port 8080 / 5173 already in use        | Close the previous `make dev` / Vite terminal                                                                                                                                |
| Vite: "Found another Vite dev process" | One is already running; just open <http://localhost:5173>                                                                                                                    |
| Web app loads but API calls fail       | The API is not running; check the `make dev` terminal                                                                                                                        |
| Login rejected                         | The account is created only on the first start, with the `OWNER_EMAIL` and `OWNER_PASSWORD` in `.env` at that time. Changing them later has no effect: use the original ones |
