# ADR-0015: Home install package

Status: accepted (2026-12-28)

## Context

Phase 15 lets someone who isn't a developer run a fork of Kakeibo on their own PC. The development setup needs Go, Make, Node, pnpm, Docker, a hand-edited `.env` and two terminals. Nothing is hosted (Phase 13 is deferred).

## Decisions

- **Docker and a start script.** The only thing to install is Docker Desktop. `start.cmd` / `start.sh` ask for an email and a password on the first run, start everything and open the browser. The Windows and Unix versions follow the same steps, and one test suite runs against both.
- **Built locally, not published.** The images are built from the folder the user downloaded, so a fork runs its own code and there is no release to maintain. The first start is slow, and `start` needs an internet connection.
- **Caddy in its own container** serves the web build and proxies the API, so the API is unchanged. Some paths are both a page and an API route (`/transactions`). As in the Vite proxy (ADR-0009), a request that accepts `text/html` gets the app. API responses are marked `no-store`, so the browser's Back button can't show JSON in place of a page. Pages are marked `no-cache`, so the browser can't answer an API call with the page it cached for the same path. A test keeps the Caddyfile and `apps/web/api-paths.ts` in step.
- **Separate from development.** Compose project `kakeibo-home` has its own volume. Only Caddy is published, on `127.0.0.1:8088`, so other devices can't reach it. `COOKIE_SECURE` is off because it is plain HTTP on localhost.
- **Settings in `.env.install`.** It holds the email, password and generated secrets in plain text on the user's own PC, as `.env` does in development, and Git ignores it. Values are single-quoted, which Compose reads literally, so `'` and `\` are refused in passwords. An email the API would reject at sign-in is refused too.
- **A backup before every start**, because a new version may migrate the data. The last 20 are kept. A failed backup stops the start. The file is dumped inside the container and copied out, because PowerShell redirection corrupts binary output.
- **Updates go in a new folder**, and the user copies `.env.install` and `backups`. Extracting over the old folder would leave deleted source files behind, and those can break the build. If data exists but the settings are missing, `start` stops and explains, because a new account would never be created.

## Consequences

- Phase 13 can start from these images, but needs its own answer for HTTPS, cookies and the client IP behind a proxy.
- The restore steps are commands to paste. A test runs them exactly as the guide shows them.
- The Mac steps are untested on a real Mac.
- Dates follow Europe/Lisbon for every user.
