# Showcase and easy install: design

Status: draft, awaiting approval (2026-12-28)

## Why

The owner wants to show Kakeibo to friends, have a README that shows the app, and let someone who isn't a developer fork the repository and run it on their own PC.

## Goals

1. A recorded tour (GIF and screenshots) that can be shared and that the README uses.
2. A README that shows what the app does before it explains how to develop it.
3. An install that needs only Docker Desktop and one start script, with a guide for non-developers.

## Non-goals

- Hosting anything online. The rest of Phase 13 stays deferred: Terraform, Fly.io, Neon, deploy workflows, APK builds.
- Publishing prebuilt images.
- Changing app features, the API or the UI.
- Replacing `make dev`, which stays the developer workflow.

## Anti-goals

- Anything that can read, change or show the owner's real `kakeibo` data.
- A guide that assumes the reader knows Git, a terminal or environment variables.
- A README that promises what doesn't exist, such as a live demo or an APK.

## Decided by the owner

- The demo is a recorded tour only, with no hosted demo.
- The install is Docker plus a start script.

## Approaches

**Demo**

| Option                      | Trade-off                                                           |
| --------------------------- | ------------------------------------------------------------------- |
| Public link                 | Friends can try it, but it needs hosting and upkeep                 |
| Temporary link from the PC  | Free, but works only while the PC is on                             |
| Shown on the owner's screen | Least work, but only in person                                      |
| **Recorded tour (chosen)**  | Nothing to host and shareable anywhere, but nobody can click around |

**Install**

| Option                                 | Trade-off                                                                                   |
| -------------------------------------- | ------------------------------------------------------------------------------------------- |
| **Docker and a start script (chosen)** | One tool to install and runs the fork's own code; the first start is slow because it builds |
| Prebuilt images                        | Faster first start, but needs publishing, and forks would run the owner's build             |
| Guide only                             | No new code, but five tools to install and a file to edit by hand                           |

Everything below is the builder's proposal.

## 1. Recorded tour

A Playwright script in `apps/web/tour/`, run with `make tour`, with its own config so `make e2e` never runs it.

- **Data:** it recreates a `kakeibo_tour` database, migrates it, seeds it with `DEMO_MODE=true`, and runs the API and Vite on their own ports. It never opens `kakeibo` or `kakeibo_demo`.
- **Tour, about 30 seconds:**
  1. Login page, "Try the demo"
  2. Dashboard: income bar and safe-to-spend
  3. Press `N`, add an expense
  4. Dashboard again: safe-to-spend has gone down
  5. Transactions, filtered
  6. Reports: week, then month
  7. Goals
- **Output in `docs/screenshots/`:** `tour.gif` (960 px wide, 10 MB at most), and PNGs of the dashboard, transactions, reports, budgets, recurring and goals pages at 1280 px in the default dark theme, plus the dashboard in light theme and at 390 px.
- **GIF conversion:** Playwright records WebM, and `ffmpeg` runs in a container to convert it, because it isn't installed on the host.
- The demo banner stays visible, so it is clear that the data is fake.

## 2. Install package

**Containers** (`docker-compose.install.yml`, project name `kakeibo-home`):

| Service    | Role                                                                                                           |
| ---------- | -------------------------------------------------------------------------------------------------------------- |
| `postgres` | Postgres 16 with its own volume and no published port                                                          |
| `api`      | Go binary from a multi-stage `server/Dockerfile`; it already migrates and creates the owner account at startup |
| `web`      | Built web app served by Caddy, which also proxies the API paths                                                |

- Only `web` publishes a port, on `127.0.0.1:8088`, so the app isn't reachable from the network and doesn't clash with `make dev`.
- Some paths, such as `/transactions`, are both pages and API routes. Caddy follows the rule in `apps/web/vite.config.ts`: a request that accepts `text/html` gets the app, and anything else goes to the API.
- The separate project name gives it separate volumes from the development `docker-compose.yml`, so the owner can test it without touching real data.
- `COOKIE_SECURE=false`, because it is served over plain HTTP on localhost.
- A `.dockerignore` keeps `.env*`, `backups/` and `node_modules/` out of the images.

**Scripts at the repository root:** `start.cmd` and `stop.cmd` (Windows, double-click), `start.sh` and `stop.sh` (Mac and Linux). `start`:

1. Checks that Docker is installed and running. If not, it says in plain words what to do.
2. On the first run, asks for an email and a password (typed twice), generates `JWT_SECRET` and `JOB_SECRET`, and writes `.env.install`.
3. If a database already exists, writes a dump to `backups/` and keeps the last 20, following ADR-0014, because starting a new version can migrate the data.
4. Builds and starts the containers, waits until the app answers, and opens the browser.

`stop` stops the containers and keeps the data. No script deletes a volume.

`.env.install` is already ignored by Git through `.env.*`. It stores the password in plain text on the user's own PC, as `.env` does today. Passwords with quotes, `$` or spaces must work or be refused with a clear message.

## 3. Install guide: `docs/install.md`

Written for someone who has never used a terminal. Each step says what to click and what they should see.

1. What you need: a PC with Windows, macOS or Linux, and Docker Desktop
2. Install Docker Desktop, including the WSL prompt on Windows
3. Fork on GitHub, then **Code → Download ZIP**, and extract it. Git isn't needed
4. Start the app, including the Windows SmartScreen warning and the Terminal command on a Mac
5. First sign-in and first steps: add a source, a budget and an expense
6. Everyday use: start and stop
7. Updating: sync the fork, download the ZIP and extract it over the same folder, which keeps `.env.install`
8. Backups and restoring one
9. Troubleshooting: Docker not running, port in use, slow first start, forgotten password
10. Uninstalling, with a clear warning about the step that deletes the data

It also states two limits: dates follow Lisbon time, and changing the password in `.env.install` after the first start has no effect.

## 4. README

In this order:

1. One-line pitch and the tour GIF
2. What it does, with screenshots
3. **Install it on your PC**: three lines and a link to `docs/install.md`
4. How it's built: stack, a Mermaid architecture diagram, API-first, tests-first, ADRs
5. For developers: the current commands, with daily use and backups moved to `docs/running.md`, which already covers most of them
6. License

It also fixes the CI badge, which points to `BernardoCardoso/kakeibo` instead of this repository, and removes "under construction". The mobile app is described as source code that hasn't been checked on a device yet, which matches spec §9.

## Testing

- **Routing:** an automated check against the running containers that a browser request for `/transactions` gets the app and an API request gets JSON.
- **Install:** a CI job on Linux runs `start.sh` without prompts, signs in, restarts, and checks that the data is still there and that a backup was written.
- **Windows:** `start.cmd` is run by hand on the owner's PC from a downloaded ZIP in a path with spaces.
- **Mac:** nobody has tested it. The guide says so until someone does.
- **Real data:** the development volume and `kakeibo` row counts are the same before and after a test install.
- **Docs:** every link, path and command in the README and the guide is checked, and the guide is followed from a fresh copy.

## Fit with the project spec

This takes the Dockerfile from Phase 13 and the README from Phase 14. After approval, `docs/KakeiboSPEC.md` gets a new Phase 15, "Showcase and easy install", an entry in the Decisions log, and notes in Phases 13 and 14 on what moved. An ADR records the Caddy routing and the install package.

## Order of work

1. Install package
2. Install guide
3. Recorded tour
4. README, which needs the screenshots and the guide

## Left to the builder

Exact copy, base image versions, script internals, GIF frame rate, and the pacing of the tour.
