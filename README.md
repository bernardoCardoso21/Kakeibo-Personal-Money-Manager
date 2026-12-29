# Kakeibo — Personal Money Manager

[![CI](https://github.com/bernardoCardoso21/Kakeibo-Personal-Money-Manager/actions/workflows/ci.yml/badge.svg)](https://github.com/bernardoCardoso21/Kakeibo-Personal-Money-Manager/actions/workflows/ci.yml)

**Know how much you can spend today.** Kakeibo (家計簿, the Japanese household budgeting method) keeps your accounts, spending, budget, bills and savings goals in one place, on your own computer.

![A tour of Kakeibo: opening the dashboard, adding a coffee, seeing the safe-to-spend amount go down, then transactions, reports and goals](docs/screenshots/tour.gif)

_All the data in these images is fake._

## What it does

- **Safe to spend today.** Set one budget a month. Kakeibo works out what is left for each day and updates it as you spend.
- **Named budgets.** Keep several budgets, each with its own categories and a period of weeks, a month or a year.
- **All your money together.** Bank accounts, savings, cash and online platforms, with transfers between them and your net worth.
- **Quick to use.** Press `N` on any page to add an expense.
- **Import and export.** Read your bank's CSV file, check the rows before saving, and undo an import. Export any list of transactions for Excel.
- **Bills and salary post themselves.** Set up a recurring payment once and see what is coming next.
- **Reports by day, week and month.** Where your money went, by category and against your budget.
- **Income by stream.** See each source of income month by month, and whether it is growing.
- **Forecast.** See where your balance is heading in the coming months, with what is already committed kept apart from estimates.
- **Tax set-aside.** Give an income category a tax rate, and the money you owe stops counting as free.
- **Savings goals.** Set money aside and see how much you need each month to get there in time.

| Reports                                                                                                | Transactions                                                                            |
| ------------------------------------------------------------------------------------------------------ | --------------------------------------------------------------------------------------- |
| ![Monthly report with income, expenses, budget and spending by category](docs/screenshots/reports.png) | ![List of transactions grouped by day, with filters](docs/screenshots/transactions.png) |
| **Recurring payments**                                                                                 | **Savings goals**                                                                       |
| ![Recurring bills and salary, with the next 30 days](docs/screenshots/recurring.png)                   | ![Two savings goals with their progress](docs/screenshots/goals.png)                    |
| **Budgets**                                                                                            | **Light theme**                                                                         |
| ![Monthly budget with the daily and weekly amounts, and named budgets](docs/screenshots/budgets.png)   | ![Dashboard in the light theme](docs/screenshots/dashboard-light.png)                   |

It also fits a phone-sized screen:

<img src="docs/screenshots/dashboard-mobile.png" alt="Dashboard on a phone-sized screen" width="260">

## Install it on your computer

You don't need to know how to program.

1. Install [Docker Desktop](https://www.docker.com/products/docker-desktop/) and open it.
2. On this page, click **Code**, then **Download ZIP**, and extract it. Fork the project first if you want your own copy.
3. On Windows, double-click **start.cmd**. On Mac or Linux, run `bash start.sh`.

Choose an email and a password, and the app opens at <http://localhost:8088>.

**[Full install guide](docs/install.md)**: every step in detail, plus updates, backups and what to do if something goes wrong.

## How it's built

```mermaid
flowchart LR
  browser["Browser"] --> caddy["Caddy<br/>web app (React) and proxy"]
  caddy --> api["Go API"]
  mobile["Mobile app<br/>(Expo, in development)"] -.-> api
  api --> db[("PostgreSQL")]
```

| Part   | Technology                                                                                           |
| ------ | ---------------------------------------------------------------------------------------------------- |
| API    | Go, chi, sqlc, PostgreSQL                                                                            |
| Web    | React, TypeScript, Vite, TanStack Router and Query, Tailwind CSS                                     |
| Mobile | Expo and React Native. The code is in `apps/mobile`, but it hasn't been checked on a real device yet |

- **API first.** [`api/openapi.yaml`](api/openapi.yaml) is the contract. The Go server interface and the TypeScript client are generated from it.
- **Tests first.** Failing tests are committed before the code that makes them pass. The money and date rules live in pure Go code with no framework.
- **Exact money.** Amounts are whole cents, never floating-point numbers.
- **Decisions on record.** The reasons behind the main choices are in [`docs/adr`](docs/adr), and the plan is in [the spec](docs/KakeiboSPEC.md).
- **Built with Claude Code**, one planned phase at a time.

## For developers

You need Go, Docker, Make, Node 22 and pnpm. [Running Kakeibo locally](docs/running.md) covers setup, daily use, backups and demo mode.

| Command                          | What it does                              |
| -------------------------------- | ----------------------------------------- |
| `make dev`                       | Start Postgres and the API                |
| `pnpm --filter @kakeibo/web dev` | Start the web app                         |
| `make test`                      | Run all unit and integration tests        |
| `make e2e`                       | Run the browser tests                     |
| `make test-install`              | Test the home install and its scripts     |
| `make lint`                      | Run linters                               |
| `make gen`                       | Run code generators                       |
| `make tour`                      | Record the tour and screenshots again     |
| `make db-up` / `make db-down`    | Start / stop Postgres                     |
| `make migrate`                   | Apply database migrations                 |
| `make backup`                    | Save the `kakeibo` database to `backups/` |
| `make restore FILE=...`          | Restore a backup                          |

```text
api/        OpenAPI contract
server/     Go API
apps/web    Web app
apps/mobile Mobile app
packages/   API client and code shared by web and mobile
install/    Home install: scripts, proxy settings and tests
docs/       Guides, spec and decisions
```

## License

[MIT](LICENSE)
