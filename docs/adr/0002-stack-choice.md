# ADR-0002: Stack choice

- Status: Accepted
- Date: 2026-12-13

## Context

Kakeibo is a personal money manager with a web app, a native mobile app and a public demo, built as a portfolio project.

## Decision

- **API:** Go with chi, OpenAPI 3.1 as the contract, oapi-codegen, sqlc + pgx, goose.
- **Database:** PostgreSQL 16 (Docker locally, Neon in the cloud).
- **Web:** Vite + React + TypeScript with TanStack Router/Query and Tailwind/shadcn.
- **Mobile:** Expo + React Native, sharing the generated API client and hooks with the web app.
- **Monorepo:** pnpm workspaces + Turborepo.

## Reasons

- Go keeps the backend small, fast and type-safe, and adds more Go to the portfolio.
- An OpenAPI-first contract generates both the Go server interface and the TypeScript client, so they cannot drift.
- sqlc gives type-safe SQL without an ORM; Postgres computes balances and summaries reliably.
- Expo gives a real native app while sharing TypeScript code with the web app.
- Fly.io + Neon keeps hosting at roughly 0-5 EUR/month.

## Consequences

Two language ecosystems (Go and TypeScript) must be kept green in CI. Generated code is never edited by hand.
