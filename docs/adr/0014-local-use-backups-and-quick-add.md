# ADR-0014: Local use, backups and keyboard-first add

Status: accepted (2026-12-16)

## Context

Phase 12 makes the owner's local instance the only home of their real data until deployment (Phase 13). The data is entered by hand, so losing it is costly. The same phase polishes the web app from daily use, with adding an expense as the most frequent action.

## Decisions

- **Backups with `pg_dump` in the compose container.** `make backup` streams a custom-format dump (`pg_dump -Fc`) of `kakeibo` to `backups/kakeibo-<time>.dump`. `backups/` is git-ignored. No client tools are needed on the host.
- **A backup before every migration.** `make migrate` (and so `make dev`) first writes `backups/pre-migrate-<time>.dump` when it targets the real database, and keeps the last 20. Manual backups are never pruned.
- **Restore into a scratch database by default.** `make restore FILE=...` drops and recreates `kakeibo_restore` (or `DB=<name>`, checked against `^[a-z_][a-z0-9_]*$`) and runs `pg_restore`. Restoring into `kakeibo` needs `FORCE=1` and takes a `pre-restore-` backup first. `make migrate-down` refuses `kakeibo` unless `CONFIRM=kakeibo`.
- **The real database is recognised by its name.** The guards and the automatic backup apply when the `DATABASE_URL` path is `/kakeibo`, with or without a query string. Demo (`kakeibo_demo`), E2E (`kakeibo_e2e`) and restore databases are never treated as real.
- **`make` loads `.env`.** The API reads only the environment, so the Makefile includes `.env` and exports the known keys. A value set in the shell wins over `.env`, so `DEMO_MODE=true make dev` still works when `.env` says `DEMO_MODE=false`.
- **Quick add lives in the shell.** `QuickAddProvider` wraps the pages. It owns one new-transaction drawer, opens it on `N` (not while typing in a field, with a modifier, or with a dialog open) and exposes `useQuickAdd()` for buttons. A new entry starts on the amount. The source and category last saved for each type (`expense`, `income`) are kept in `localStorage` and prefilled only while they are still active.
- **Focus return is handled once, in the dialog primitive.** The app opens dialogs from state rather than a Radix `Trigger`, so `DialogContent` and `SheetContent` record the focused element when they open and focus it again on close. A dialog opened from a menu item returns to the menu's button, found through the menu's `aria-labelledby`.

## Consequences

- Backups are only as safe as the machine. The README asks the owner to copy them elsewhere from time to time.
- Restoring into `kakeibo` drops it first, so the API must be stopped. The command says so.
- The last-used defaults are per browser, not per account. On a shared browser, a second user would see the first one's last source until they save their own.
- The Makefile targets were verified by hand. They have no automated tests.
