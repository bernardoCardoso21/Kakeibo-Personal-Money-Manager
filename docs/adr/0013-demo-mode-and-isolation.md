# ADR-0013: Demo mode and data isolation

Status: accepted (2026-12-16)

## Context

Phase 11 adds a public demo that runs the same code as the private instance (FR-10). The demo must be safe to expose: visitors can write, and nothing in demo mode may ever touch real data.

## Decisions

- **Marker row.** Migration `00005` adds `demo_marker`. A row marks the connected database as the demo's. At startup, before migrations run, `CheckDemoIsolation` (it tolerates a missing table) requires the row when `DEMO_MODE=true` and refuses it when `DEMO_MODE` is off, so a swapped `DATABASE_URL` fails in both directions. The check runs on the database actually reached, not on a URL string.
- **Only `cmd/seed` writes the marker.** The server never creates it. `Demo.Reset` writes it only when the database holds no user other than the demo user, so seeding a database with real users returns `ErrNotDemoDatabase` and changes nothing.
- **Scoped writes.** Reset clears and refills only the demo user's rows, under a transaction-level advisory lock. Other users' rows survive a reset. `POST /auth/demo` also requires the marker.
- **Deterministic data.** `domain/demo.Generate(seed, today)` is pure and seeded (PCG). History is built backwards from `today`, so it always ends on the current day in `APP_TIMEZONE`. Today's discretionary spending is capped so safe-to-spend stays positive on any date (tested over 14 months).
- **Reset schedule.** The demo reset runs in the existing 00:05 Lisbon job, before the recurring poster, and on every start. This replaces the spec's 03:00 UTC; the banner says "00:05 Lisbon time". Reset also revokes the demo user's refresh tokens.
- **Passwordless login.** The demo user's password hash is random and never disclosed. `POST /auth/demo` issues a session, and returns 404 outside demo mode. `GET /config` (public) reports `demoMode` to both apps.
- **Rate limits.** In demo mode, writes (POST, PUT, PATCH, DELETE outside `/auth` and the job endpoint) are limited to 60 per minute per client IP and `POST /auth/demo` to 10 per minute, with the same client-IP rule as the login limiter.
- **Owner bootstrap.** `DEMO_MODE=true` drops `OWNER_EMAIL` and `OWNER_PASSWORD` at config load.
- **Local dev.** `DEMO_MODE=true make dev` switches to a separate `kakeibo_demo` database, seeds it and starts the API.

## Consequences

- The limiter is in memory, so limits are per instance and reset on restart.
- A visitor's session ends at the nightly reset (the demo user's tokens are revoked).
- `/config` is a new API path that shares no prefix with a SPA route, but production routing still needs the Phase 12 decision (§9).
