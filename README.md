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

| Command                       | What it does               |
| ----------------------------- | -------------------------- |
| `make dev`                    | Start Postgres and the API |
| `make test`                   | Run all tests              |
| `make lint`                   | Run linters                |
| `make gen`                    | Run code generators        |
| `make db-up` / `make db-down` | Start / stop Postgres      |
| `make migrate`                | Apply DB migrations        |

The mobile app is in `apps/mobile`; see its [README](apps/mobile/README.md).

## License

MIT
