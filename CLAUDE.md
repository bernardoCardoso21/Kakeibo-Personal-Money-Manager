# Kakeibo — rules for Claude Code

Source of truth: `docs/KakeiboSPEC.md`. Read it at the start of every session.

## Session workflow

1. Find the first phase in the Progress Tracker (§1) that is neither Done nor Deferred. Work on that phase only.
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

## graphify

This project has a knowledge graph at graphify-out/ with god nodes, community structure, and cross-file relationships.

Rules:

- When graphify-out/graph.json exists, use the graph before your first grep, search or source-file read for a codebase question, and put this rule in every subagent prompt that explores code. For a precise structural lookup, run a terse `file:line` command — `graphify def NAME`, `graphify callers NAME` / `graphify callees NAME` (add `--depth 3` for callers of callers), `graphify chain FROM TO`, `graphify importers FILE`, `graphify tests NAME`, or `graphify outline FILE`; `callers` already cross-checks with rg, so do not grep again to confirm. Use `graphify query "<question>"` for a broad question about how a feature spans files. Read raw files only for the lines these commands point to. Use `graphify path "<A>" "<B>"` for relationships and `graphify explain "<concept>"` for focused concepts. When the answer is under a Markdown heading, `graphify section "<heading>"` prints that section's text, so the .md need not be opened. These return a scoped subgraph, usually much smaller than GRAPH_REPORT.md or raw grep output.
- If graphify-out/wiki/index.md exists, use it for broad navigation instead of raw source browsing.
- Read graphify-out/GRAPH_REPORT.md only for broad architecture review or when query/path/explain do not surface enough context.
- After modifying code, run `graphify update .` to keep the graph current (AST-only, no API cost).
- A committed graphify-out/graph.json is rewritten whole on every build, so a large diff to it in a pull request is expected. Do not flag it as churn or suggest skipping the graph rebuild or its hooks.
