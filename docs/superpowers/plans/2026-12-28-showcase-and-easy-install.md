# Showcase and Easy Install Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Let a non-developer run Kakeibo from a fork with Docker and one start script, and show the app through a recorded tour and a new README.

**Architecture:** Three containers (Postgres, the Go API, Caddy serving the built web app and proxying the API) run from their own Compose file and project. Thin start and stop scripts for Windows and Mac/Linux handle setup, backups and opening the browser. A Playwright script records the tour against a throwaway demo database.

**Tech Stack:** Docker Compose, Caddy 2, Go 1.26, Node 22 with pnpm 10, PowerShell 5.1, POSIX shell, `node:test`, Playwright, ffmpeg in a container.

**Spec:** `docs/superpowers/specs/2026-12-28-showcase-and-easy-install-design.md`

## Global Constraints

- Never read, change or show the owner's `kakeibo` database or the development `pgdata` volume. No script or test runs `down -v` on any project except its own test project.
- Never read `.env*` files with Claude's tools; they are blocked. Scripts and tests may write and use `.env.install`.
- Install project `kakeibo-home`; the only published port is `127.0.0.1:8088`; `COOKIE_SECURE=false`; `APP_TIMEZONE=Europe/Lisbon`.
- Backups go to `backups/`, keeping the last 20 the script made. A failed backup stops the start.
- The user needs only Docker Desktop. Scripts can't depend on Git, Node, Make or OpenSSL.
- PowerShell must run on Windows PowerShell 5.1, and `.ps1` files are ASCII only.
- No changes to app features, the API or the UI. No edits to generated code.
- No promise of a live demo or an APK in any document.
- Tests first, in separate `test:` and `feat:` commits. Conventional Commits with the attribution trailer. No push.
- Comments only where the reason isn't obvious.

## Review Focus

1. The user updates into a new folder, so data exists but `.env.install` doesn't: `start` stops and says to copy the file from the old folder. It must not ask for a new account that would never be created. (Task 3)
2. The password contains `$`, `#` or spaces: sign-in works. With `'` or `\` it is refused with a clear message before anything is written. (Task 3)
3. Port 8088 is taken: `start` fails with a message naming the port. (Task 3)
4. Docker is installed but not running: `start` says to open Docker Desktop and writes nothing. (Task 3)
5. The folder path contains spaces, such as `C:\Users\Ana Silva\Downloads`: everything works. (Task 3)

## File Structure

| Path                                                   | Responsibility                                                       |
| ------------------------------------------------------ | -------------------------------------------------------------------- |
| `server/Dockerfile`                                    | Builds the API image                                                 |
| `apps/web/Dockerfile`                                  | Builds the web app into a Caddy image                                |
| `install/Caddyfile`                                    | Serves pages and proxies the API                                     |
| `docker-compose.install.yml`                           | The three services                                                   |
| `.dockerignore`                                        | Keeps secrets, backups and dependencies out of the images            |
| `apps/web/api-paths.ts`                                | The one list of API prefixes, used by Vite and checked against Caddy |
| `start.cmd`, `stop.cmd`                                | Double-click entry points that call the PowerShell scripts           |
| `install/start.ps1`, `install/stop.ps1`                | Windows logic                                                        |
| `start.sh`, `stop.sh`                                  | Mac and Linux logic                                                  |
| `install/smoke.test.mjs`                               | Tests the scripts on the current OS                                  |
| `apps/web/playwright.tour.config.ts`, `apps/web/tour/` | Tour recording                                                       |
| `docs/install.md`                                      | Guide for non-developers                                             |

---

### Task 1: Open Phase 15 in the project spec

**Files:**

- Modify: `docs/KakeiboSPEC.md` (§0.1 phase overview, §1 tracker, §6 after Phase 14, §8)

- [ ] **Step 1:** Create the branch `phase-15-showcase` from `main`.
- [ ] **Step 2:** Add Phase 15, "Showcase & easy install", as `🟡 In progress`. Its tasks are Tasks 2 to 7 of this plan. Its acceptance criteria are:
  - From a downloaded ZIP, with only Docker Desktop, `start` leads to a signed-in app.
  - Stopping and starting keeps the data and writes a backup.
  - `make tour` regenerates every file in `docs/screenshots/`.
  - The README and guide have no broken links, paths or commands.
- [ ] **Step 3:** In Phase 13, note that the Dockerfile moved to Phase 15. In Phase 14, note that the README moved. Add a Decisions log row dated 2026-12-28: recorded tour only, Docker and a start script, taken ahead of Phases 13 and 14 by the owner's choice.
- [ ] **Step 4:** Commit the spec, the design doc and this plan: `chore(spec): start phase 15`.

---

### Task 2: Containers

**Files:**

- Create: `apps/web/api-paths.ts`, `apps/web/src/apiPaths.test.ts`, `server/Dockerfile`, `apps/web/Dockerfile`, `install/Caddyfile`, `docker-compose.install.yml`, `.dockerignore`, `install/smoke.test.mjs`
- Modify: `apps/web/vite.config.ts` (import `apiPaths`), `Makefile` (`test-install`)

**Interfaces:**

- Produces: `export const apiPaths: string[]`; services `postgres`, `api` and `web`; volume `pgdata`; Compose variables `KAKEIBO_PORT` (default `8088`) and `KAKEIBO_ENV_FILE` (default `.env.install`); `make test-install`, which runs `node --test install/smoke.test.mjs`.
- `.env.install` keys: `OWNER_EMAIL`, `OWNER_PASSWORD`, `JWT_SECRET`, `JOB_SECRET`.

- [ ] **Step 1: Write the failing path test.** `apiPaths.test.ts` reads `install/Caddyfile` and checks that Caddy proxies each prefix both alone and with sub-paths:

```ts
it.each(apiPaths)('Caddy proxies %s', (p) => {
  expect(proxiedPaths).toContain(p);
  expect(proxiedPaths).toContain(`${p}/*`);
});
```

`proxiedPaths` is the list of tokens on the `path` lines of the Caddyfile's `@api` matcher.

- [ ] **Step 2: Write the failing container test** in `install/smoke.test.mjs`. It uses project `kakeibo-smoke`, port `18088` and an env file in a temp folder, and always ends with `down -v` on `kakeibo-smoke` only.

| Test                        | Assertion                                                                                                                                                          |
| --------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `pages and API share paths` | `GET /transactions` with `Accept: text/html` returns 200 and contains `<div id="root">`; with `Accept: application/json` it returns 401 `application/problem+json` |
| `deep links load the app`   | `GET /reports?period=month` with `Accept: text/html` returns 200 HTML                                                                                              |
| `API is healthy`            | `GET /healthz` returns `{"status":"ok"}`                                                                                                                           |
| `only web is published`     | `docker compose ps` shows a published port for `web` only, bound to `127.0.0.1`                                                                                    |

- [ ] **Step 3:** Run `pnpm --filter @kakeibo/web test apiPaths` and `make test-install`. Expected: both FAIL because the files don't exist. Commit: `test: install containers serve the app and proxy the API`.

- [ ] **Step 4: Write the images.**
  - `server/Dockerfile`: build `./cmd/api` with `CGO_ENABLED=0` on `golang:1.26-alpine`; run on `alpine` as a non-root user. Time zone data is already embedded in the binary.
  - `apps/web/Dockerfile`: context is the repository root; `node:22-alpine` with corepack, `pnpm install --frozen-lockfile --filter "@kakeibo/web..."`, then the web build; final stage `caddy:2-alpine` with `dist` in `/srv` and the Caddyfile.
  - `.dockerignore`: `.git`, `.env*`, `backups`, `**/node_modules`, `**/dist`, `graphify-out`, `server/bin`, `apps/mobile/.expo`.

- [ ] **Step 5: Write `install/Caddyfile`.** The routing rule has to match `vite.config.ts`:

```caddy
:80 {
	encode
	@api {
		path /auth /auth/* /config /config/* # ...one pair per entry in apiPaths
		not header Accept *text/html*
	}
	handle @api {
		reverse_proxy api:8080
	}
	handle /healthz {
		reverse_proxy api:8080
	}
	handle {
		root /srv
		try_files {path} /index.html
		file_server
	}
}
```

List every pair and remove the comment.

- [ ] **Step 6: Write `docker-compose.install.yml`** with `name: kakeibo-home`.
  - `postgres`: `postgres:16-alpine`, same credentials and health check as `docker-compose.yml`, no `ports`.
  - `api`: `env_file` for the secrets, fixed values for `DATABASE_URL`, `PORT`, `COOKIE_SECURE`, `APP_TIMEZONE` and `DEMO_MODE=false`; starts after Postgres is healthy; health check on `/readyz`.
  - `web`: starts after `api` is healthy; `127.0.0.1:${KAKEIBO_PORT:-8088}:80`.
  - All three use `restart: unless-stopped`.

- [ ] **Step 7:** Run both test commands again, then `make e2e` to check the Vite proxy still works. Expected: PASS. Commit: `feat: run the whole app in containers`.

---

### Task 3: Start and stop scripts

**Files:**

- Create: `start.cmd`, `stop.cmd`, `install/start.ps1`, `install/stop.ps1`, `start.sh`, `stop.sh`
- Modify: `install/smoke.test.mjs`, `.gitattributes` (`*.cmd text eol=crlf`), `.github/workflows/ci.yml` (job `install`)

**Interfaces:**

- Consumes: the Compose file, services and variables from Task 2.
- Produces: settings for tests and automation: `KAKEIBO_EMAIL` and `KAKEIBO_PASSWORD` (skip the questions), `KAKEIBO_NO_BROWSER=1` (no browser, no pause on error), `KAKEIBO_PROJECT` (default `kakeibo-home`), plus `KAKEIBO_PORT` and `KAKEIBO_ENV_FILE`. Backups are named `backups/<project>-<yyyyMMdd-HHmmss>.dump`. Exit code 0 on success and 1 on any failure.

- [ ] **Step 1: Write the failing tests.** They run `start.cmd` on Windows and `bash start.sh` elsewhere, from a copy of the tracked files in a temp folder named `kakeibo smoke test`, which covers paths with spaces.

| Test                                  | Assertion                                                                                                                                               |
| ------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `first start creates the account`     | Exit 0; `POST /auth/login` with the chosen email and the password `pa$$ word#1` succeeds                                                                |
| `data survives stop and start`        | A source created before `stop` is listed after `start`; one new non-empty `.dump` exists                                                                |
| `keeps 20 backups`                    | With 20 older fake dumps for this project and one named `kakeibo-20260101-000000.dump`, a start leaves 20 for this project and the other file untouched |
| `refuses quotes and backslashes`      | For `it's` and `a\b`: exit 1, a message about the password, no env file                                                                                 |
| `missing settings with existing data` | Env file removed, volume kept: exit 1, output contains `.env.install`, no new env file                                                                  |
| `Docker not running`                  | `DOCKER_HOST=tcp://127.0.0.1:1`: exit 1, output contains `Docker Desktop`, no env file                                                                  |
| `port in use`                         | A listener holds the port: exit 1, output contains the port number                                                                                      |
| `stop before any start`               | Exit 0 and a message that there is nothing to stop                                                                                                      |

- [ ] **Step 2:** Run `make test-install`. Expected: the new tests FAIL because the scripts don't exist. Commit: `test: start and stop scripts for the home install`.

- [ ] **Step 3: Write `start.sh` and `install/start.ps1`** with the same steps in the same order:
  1. Move to the repository root, based on the script's own location.
  2. `docker` missing: say to install Docker Desktop, with its URL. `docker info` fails: say to open Docker Desktop and wait until it is running.
  3. No env file but the volume `<project>_pgdata` exists: stop, and say to copy `.env.install` from the previous folder.
  4. No env file: ask for the email, then the password twice without showing it. Refuse an empty value, a mismatch, `'`, `\` or a line break; ask again when interactive, exit 1 otherwise. Generate two secrets of 32 random bytes in hex. Write each value in single quotes, which Compose reads literally, as UTF-8 without a BOM.
  5. Volume exists: start `postgres`, run `pg_dump -Fc` to a file inside the container, copy it out with `docker compose cp`, check it isn't empty, and prune to 20. This avoids PowerShell redirection, which corrupts binary output.
  6. Say that the first start can take several minutes, then run `up -d --build --wait`. On failure, name the port as a likely cause and give the `logs` command.
  7. Print the address and email, and open the browser.

  Random bytes come from `/dev/urandom` through `od` in the shell script and from `RandomNumberGenerator` in PowerShell.

- [ ] **Step 4: Write the rest.** `stop` runs `docker compose stop` and says the data is kept. The `.cmd` files call PowerShell with `-NoProfile -ExecutionPolicy Bypass`, pass on the exit code, and pause on an error unless `KAKEIBO_NO_BROWSER=1`. Mark the `.sh` files executable with `git update-index --chmod=+x`.

- [ ] **Step 5:** Run `make test-install` on Windows. Expected: PASS, including every Task 2 test.

- [ ] **Step 6:** Add the CI job `install` on `ubuntu-latest`: checkout, Node 22, `node --test install/smoke.test.mjs`. Run the same tests locally in WSL if it is available; otherwise report that `start.sh` hasn't run until CI does. Commit: `feat: start and stop Kakeibo with one script`.

---

### Task 4: Install guide

**Files:**

- Create: `docs/install.md`

**Interfaces:**

- Consumes: the script names, messages, port and backup names from Task 3.

- [ ] **Step 1: Write the ten sections from §3 of the design**, in that order. Each step has one action and what the reader should see. Explain any technical word the first time it appears. Fixed content:
  - Windows: double-click `start.cmd`; for SmartScreen, **More info → Run anyway**.
  - Mac and Linux: open Terminal, type `bash `, drag `start.sh` into the window, press Enter. Say that nobody has tested the Mac steps yet.
  - Update: run `stop`, sync the fork, download the ZIP, and extract it over the same folder, replacing files.
  - Forgotten password: open `.env.install` in a text editor. Editing it doesn't change the password.
  - Limits: dates follow Lisbon time; the app opens only on that computer; `.env.install` holds the password and should never be shared.
  - Uninstall: `docker compose -f docker-compose.install.yml down` keeps the data. The version with `-v` goes under its own warning that it permanently deletes everything.

- [ ] **Step 2: Write the restore steps** using commands that work in both PowerShell and a Unix shell, with no `<` or `>`: stop `web` and `api`, copy the dump in with `docker compose cp`, drop and create the `kakeibo` database, `pg_restore --no-owner --exit-on-error`, then run `start`. Tell the reader to make a fresh backup first by running `start`.

- [ ] **Step 3: Test the restore steps** on project `kakeibo-smoke`: create a source, back up, delete the source, restore, and check that it is back. Fix the guide if any command fails as written.

- [ ] **Step 4:** Commit: `docs: add an install guide for non-developers`.

---

### Task 5: Recorded tour

**Files:**

- Create: `apps/web/playwright.tour.config.ts`, `apps/web/tour/tour.spec.ts`, `apps/web/tour/make-gif.mjs`
- Modify: `apps/web/e2e/start-api.mjs`, `apps/web/package.json` (script `tour`), `Makefile` (`tour`)
- Output: `docs/screenshots/`

**Interfaces:**

- `start-api.mjs` gains the environment variable `KAKEIBO_DB`, default `kakeibo_e2e`. It drops and recreates that database, so it accepts only `kakeibo_e2e` and `kakeibo_tour` and exits 1 for any other name. It builds `DATABASE_URL` from that name and ignores an inherited one, because `make` exports the owner's real URL. With `DEMO_MODE=true` it runs `cmd/migrate up` and `cmd/seed` before the API.
- Output files: `tour.gif`, `dashboard.png`, `dashboard-light.png`, `dashboard-mobile.png`, `transactions.png`, `reports.png`, `budgets.png`, `recurring.png`, `goals.png`.

- [ ] **Step 1: Check the database guard first.** Run `KAKEIBO_DB=kakeibo node e2e/start-api.mjs` **only after** adding the guard as the script's first statement, before any Docker call. Expected: exit 1, and no database is touched. Then run `make e2e`. Expected: PASS.

- [ ] **Step 2: Write the config.** API on 8082, Vite on 5175, `testDir: './tour'`, viewport and video 1280×720, time zone `Europe/Lisbon`, one worker, `JWT_SECRET` set to a test value.

- [ ] **Step 3: Write the tour** as one recorded test, following §1 of the design, with pauses of 1 to 2 seconds so a viewer can read each screen. It also proves that the story is true:

```ts
expect(after.safeToSpendToday.amountCents).toBeLessThan(
  before.safeToSpendToday.amountCents,
);
```

`before` and `after` are the `/dashboard` responses around adding a €4.50 "Coffee" expense in Food from Main Bank with `N`. Use the role and label selectors from `e2e/money-flow.spec.ts`. The report periods are radio buttons in the `Period` group.

- [ ] **Step 4: Write the screenshot tests.** They wait for each page's data and use 1280×800. The light version sets `localStorage['kakeibo-theme'] = 'light'` before loading, and the mobile version uses 390×844.

- [ ] **Step 5: Write `make-gif.mjs`.** It runs ffmpeg in a container through `execFileSync`, with a palette pass, 960 px wide at 10 frames per second. It fails if the GIF is over 10 MB. Pin the image tag after checking that it exists.

- [ ] **Step 6:** Run `make tour`, then look at every PNG and at several GIF frames. Expected: readable text, the demo banner visible, no loading states, no personal data. If the GIF text isn't readable, stop and report it.

- [ ] **Step 7:** Commit: `feat: record a tour of the app with demo data`.

---

### Task 6: README

**Files:**

- Modify: `README.md`, `docs/running.md`

**Interfaces:**

- Consumes: the images from Task 5 and `docs/install.md` from Task 4.

- [ ] **Step 1:** Move the README's daily use and backup details to `docs/running.md` without losing any: shell variables win over `.env`, `migrate-down` needs `CONFIRM=kakeibo`, and which databases the demo and E2E use. In its troubleshooting table, correct "Login rejected": the owner account is created only on the first start, so editing `.env` later doesn't change it.

- [ ] **Step 2:** Rewrite the README in the order in §4 of the design.
  - Every image has alt text.
  - The badge points to `bernardoCardoso21/Kakeibo-Personal-Money-Manager`.
  - The Mermaid diagram shows the browser, Caddy, the Go API, Postgres, and the mobile app calling the API.
  - The mobile app is described as source code not yet checked on a device.
  - Every listed feature is visible in the web app.

- [ ] **Step 3:** Check that every relative link and image in `README.md`, `docs/install.md` and `docs/running.md` exists, and that every `make` target mentioned is in the Makefile. Expected: nothing missing.

- [ ] **Step 4:** Commit: `docs: show the app in the README`.

---

### Task 7: Final check and closing the phase

**Files:**

- Create: `docs/adr/0015-home-install-package.md`
- Modify: `docs/KakeiboSPEC.md`

- [ ] **Step 1: Record the state of the real data.** With the development Postgres running, note the row counts of `users`, `sources` and `transactions` in `kakeibo`. Print only counts.
- [ ] **Step 2: Follow the guide as a new user.** Export the branch with `git archive` as a ZIP, extract it in a folder with a space in its name, and follow `docs/install.md` on Windows with the default port and project, including a stop, a start and an update over the same folder. If a `kakeibo-home` install already exists, ask the owner first. Fix whatever doesn't match the guide.
- [ ] **Step 3:** Repeat the counts. Expected: the same as in Step 1. Then remove the trial install's containers and volume, but only if Step 2 created them.
- [ ] **Step 4:** Run `make test`, `make lint`, `make e2e`, `make test-install` and `pnpm --filter @kakeibo/web build`. Expected: all pass.
- [ ] **Step 5:** Write ADR-0015: Caddy as a separate container and its shared-path rule, the separate project and port, secrets in `.env.install`, a backup before every start, and building locally instead of publishing images.
- [ ] **Step 6:** Run `graphify update .`. In the spec, tick the tasks, fill in the Session log, add follow-ups (Mac check, Lisbon-only dates, no password change in the app), and set Phase 15 to `✅ Done`. Commit: `chore(spec): complete phase 15`.
