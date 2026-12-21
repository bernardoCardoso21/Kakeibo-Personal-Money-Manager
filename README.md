# Kakeibo — Personal Money Manager

[![CI](https://github.com/BernardoCardoso/kakeibo/actions/workflows/ci.yml/badge.svg)](https://github.com/BernardoCardoso/kakeibo/actions/workflows/ci.yml)

A personal money manager (家計簿): money sources, expenses, incomes, budgets, recurring payments and savings goals, with a web app and a native mobile app on one Go API.

> Status: under construction. See `docs/KakeiboSPEC.md` for the roadmap.

## Getting started

Requirements: Go, Docker, Make, Node 22 + pnpm.

```sh
make dev
curl localhost:8080/healthz   # {"status":"ok"}
```

| Command                       | What it does                 |
| ----------------------------- | ---------------------------- |
| `make dev`                    | Start Postgres and the API   |
| `make test`                   | Run all tests                |
| `make lint`                   | Run linters                  |
| `make gen`                    | Run code generators          |
| `make db-up` / `make db-down` | Start / stop Postgres        |
| `make migrate`                | Apply DB migrations          |
| `make backup`                 | Dump `kakeibo` to `backups/` |
| `make restore FILE=...`       | Restore a dump               |

## Daily local use

Step-by-step guide: [docs/running.md](docs/running.md).

The local `kakeibo` database holds your real data, in the Docker volume `pgdata`.

1. `cp .env.example .env` and fill in `OWNER_EMAIL`, `OWNER_PASSWORD`, `JWT_SECRET` and `JOB_SECRET` (`openssl rand -hex 32`). `make` loads `.env`; variables set in the shell win over it. Never put real values in `.env.example`, which is committed.
2. Start the API: `make dev`. Start the web app in a second terminal: `pnpm --filter @kakeibo/web dev`, then open the URL Vite prints.
3. Stop with `Ctrl+C` in both terminals. `make db-down` stops Postgres and keeps the data. **Never run `docker compose down -v`**: it deletes the volume.

Backups:

- `make migrate` (and so `make dev`) writes `backups/pre-migrate-<time>.dump` first; the last 20 are kept.
- `make backup` writes `backups/kakeibo-<time>.dump`; these are never pruned. Copy them somewhere off this machine now and then.
- `make restore FILE=backups/<file>.dump` restores into a scratch database `kakeibo_restore` (or `DB=<name>`) to check a backup.
- `make restore FILE=backups/<file>.dump DB=kakeibo FORCE=1` replaces the real data. Stop the API first; a `pre-restore-<time>.dump` is taken before.
- `make migrate-down` refuses to run on `kakeibo` unless you pass `CONFIRM=kakeibo`.

`DEMO_MODE=true make dev` uses its own `kakeibo_demo` database with fake data, and E2E tests use `kakeibo_e2e`; neither touches `kakeibo`.

The mobile app is in `apps/mobile`; see its [README](apps/mobile/README.md).

## License

MIT
