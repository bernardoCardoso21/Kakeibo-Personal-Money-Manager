# Kakeibo — rules for Claude Code

Source of truth: `docs/KakeiboSPEC.md`. Read it at the start of every session.

## Session workflow

1. Find the first phase in the Progress Tracker (§1) that is not Done. Work on that phase only.
2. Set it to In progress and commit (`chore(spec): start phase N`).
3. Plan mode first; wait for approval.
4. Tests first, two commits per unit: failing tests (`test: ...`), then implementation (`feat: ...` / `fix: ...`).
5. Tick checkboxes in the spec as you go.
6. At the end: full test suite, lint and build green; fill the Session log; write ADRs in `docs/adr/` for significant decisions; set status to Done; commit (`chore(spec): complete phase N`).
7. Never start the next phase in the same session. Print a short handover summary.
8. If the spec is wrong or ambiguous, stop and ask, then record the answer in the Decisions log (§8).

## Architecture rules

- `server/internal/domain/` imports nothing from http, store or any framework. Pure functions and types, most heavily tested.
- Handlers are thin: decode (generated) -> call service -> map to response.
- Every query is scoped by `user_id` from the auth context.
- Errors use RFC 9457 Problem Details (`application/problem+json`).
- Dates on the wire: `YYYY-MM-DD` local dates, RFC 3339 timestamps. Money: `{ "amountCents": 1234, "currency": "EUR" }`.
- Money is int64 cents, never floats.
- Time logic uses `APP_TIMEZONE` (Europe/Lisbon); weeks are ISO weeks (Monday start). Inject a clock for testability.

## Generated code

Never edit generated code (`server/internal/gen/`, sqlc output in `server/internal/store/db/`, `packages/api-client/src/generated/`). Change `api/openapi.yaml` or the SQL, then run `make gen`.

## Commits

Conventional Commits (`feat:`, `fix:`, `chore:`, `refactor:`, `test:`, `docs:`). Never auto-commit unless asked. No force-push, no `--no-verify`.

## Corrections

Every mistake the user corrects becomes a new rule here.
