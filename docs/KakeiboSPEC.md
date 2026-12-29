# Kakeibo — Personal Money Manager · SPEC

> **Working name:** `kakeibo` (家計簿, the Japanese household-budgeting method). Rename freely.
> **Owner:** Bernardo Cardoso · **Spec version:** 1.0 · **Created:** 2026-12-11

---

## 0. How to use this file (instructions for Claude Code)

This file is the single source of truth for the project. It is designed so that **each phase is done in its own fresh Claude Code session (one context window per phase).**

At the start of every session:

1. Read `SPEC.md` (this file) and `CLAUDE.md`.
2. Open the **Progress Tracker** (§1) and pick the **first phase that is neither `✅ Done` nor `⏸ Deferred`**. Work on **that phase only**.
3. Set its status to `🟡 In progress` and commit the change (`chore(spec): start phase N`).
4. Enter plan mode. Propose the plan for the phase based on its *Tasks* and *Acceptance criteria*, then wait for approval.
5. Work **tests-first** with two commits per unit of work:
   - commit A: failing tests (`test: ...`)
   - commit B: implementation that makes them pass (`feat: ...` / `fix: ...`)
6. Tick task checkboxes (`- [x]`) in this file as you go.
7. At the end of the phase:
   - make sure every acceptance criterion holds (run the full test suite, lint and build)
   - fill in the phase's **Session log** (what was done, decisions, deviations, follow-ups)
   - write an ADR in `docs/adr/` for any decision that is significant
   - set the status to `✅ Done` (or `⛔ Blocked` with a reason) and update the tracker's *Last updated* column
   - commit (`chore(spec): complete phase N`)
8. **Do not start the next phase in the same session.** Stop and print a short handover summary.

Rules:
- Never change the scope of a finished phase. If something is missing, add a task to the **Follow-ups** list (§9) or to the current phase.
- If the spec is wrong or ambiguous, stop and ask. Don't guess. Record the answer in the *Decisions* list (§8).
- Every mistake the user corrects becomes a new rule in `CLAUDE.md`.

---

## 0.1 Claude Code toolkit (built in Phase 0, used by every phase)

Every phase below has a **🤖 Claude Code** block naming the model, effort, mode, skills, subagents and MCP servers to use, plus the exact kickoff prompt. This section defines the shared pieces those blocks refer to.

### Session hygiene (every phase)
| When | Do |
|------|----|
| Start | Open a **fresh session** (`claude`, or `/clear` if one is already open), then `/rename phase-N` so you can `claude --resume phase-N` later |
| Set up | `/model <model>` and `/effort <level>` as listed in the phase block |
| Plan | Switch to **plan mode** (`Shift+Tab` until it shows plan mode) and paste the kickoff prompt. Approve the plan before any edits |
| During | `/btw <question>` for side questions that shouldn't pollute the history · `Esc` the moment it drifts · after two failed corrections, `/rewind` (or `Esc Esc`) or `/clear` with a better prompt · put `ultrathink` in a single prompt for one hard question instead of raising effort |
| If long | `/compact keep the phase N tasks, decisions and test commands` |
| End | `/finish-phase` → `/code-review` (fresh reviewer that hasn't seen the conversation) → `/usage` to see what the phase cost |

> Default model in Claude Code is **Opus 5.5 at medium effort**. Phases marked **Sonnet 5.5** use it to save usage on routine work (`/model sonnet`). Effort levels: `low · medium · high · xhigh`.

### Project skills (`.claude/skills/<name>/SKILL.md`, invoked with `/<name>`)
| Skill | What it does |
|-------|--------------|
| `/start-phase` | Reads SPEC.md + CLAUDE.md, finds the first phase not ✅, sets it to 🟡, commits, prints the phase's tasks and acceptance criteria, then proposes a plan. Never starts editing code itself |
| `/finish-phase` | Runs `make test lint` + `make gen` drift check, launches the `spec-reviewer` subagent, ticks the checkboxes, fills the Session log, writes ADRs if needed, sets the tracker to ✅ and commits. Prints a handover summary |
| `/tests-first <unit>` | Launches the `test-writer` subagent for one unit, runs the tests to prove they fail, commits them (`test: ...`). Then you implement |
| `/gen` | Runs `make gen` and reports which generated files changed |

### Subagents (`.claude/agents/*.md`)
| Agent | Tools | Model | Purpose |
|-------|-------|-------|---------|
| `spec-reviewer` | Read, Grep, Glob | sonnet | Compares the phase diff with this SPEC (tasks, acceptance criteria, business rules in §4). Reports gaps and missing tests only, not style |
| `test-writer` | Read, Grep, Glob, Write, Bash | sonnet | Writes **failing** tests from SPEC rules only, without reading the implementation. Keeps tests honest for the tests-first workflow |
| `ui-reviewer` | Read, Grep, Glob + Playwright MCP | sonnet | Opens the web app, screenshots key pages at desktop/mobile widths, checks accessibility, layout and that numbers match the API |
| `docs-checker` | Read, Grep, Glob | haiku | Checks that README/ADR links, commands and file paths actually exist |

### Hooks (`.claude/settings.json`, committed)
| Hook | Trigger | Action |
|------|---------|--------|
| Format | `PostToolUse` on `Edit\|Write` | `gofumpt -w` for `.go`, `prettier --write` for TS/TSX/JSON/MD |
| Protect generated code | `PreToolUse` on `Edit\|Write` | Exit 2 for paths under `server/internal/gen/`, `server/internal/store/db/` (sqlc output) and `packages/api-client/src/generated/`, with the message "edit openapi.yaml or the SQL, then run /gen" |
| Fast check before stopping | `Stop` | `make check-fast` (go build + vet, `tsc --noEmit` on touched packages). Exit 2 with the errors on stderr so Claude keeps fixing |

Permission deny rules: `Read(./.env*)`, `Read(**/secrets/**)`. Permission **ask** rules: `Bash(fly deploy*)`, `Bash(terraform apply*)`, `Bash(git push*)`.

### MCP servers
| Server | Add with | Used in |
|--------|----------|---------|
| **Context7** (current library docs) | `claude mcp add context7 -- npx -y @upstash/context7-mcp` | every phase that uses a library you or Claude may not know well (oapi-codegen, sqlc, TanStack, Expo, NativeWind) |
| **Playwright** (drive a browser) | `claude mcp add playwright -- npx @playwright/mcp@latest` | Phases 7, 8, 11, 13 |
| **GitHub** (optional) | see GitHub's MCP server docs | Phases 13–14 (releases, Actions logs) |
| **Neon** (optional) | see Neon's MCP server docs | Phase 13 (branches, connection strings) |

### Phase overview
| # | Model | Effort | Key Claude Code tools |
|---|-------|--------|-----------------------|
| 0 | Sonnet 5.5 | medium | builds the toolkit, Context7 |
| 1 | Opus 5.5 | high | plan mode, `ultrathink` on schema, Context7, spec-reviewer |
| 2 | Opus 5.5 | high | `/tests-first`, `/code-review` (security focus) |
| 3 | Opus 5.5 | medium | `/tests-first`, spec-reviewer |
| 4 | Opus 5.5 | xhigh | test-writer first, `ultrathink` on date edge cases |
| 5 | Opus 5.5 | high | `/tests-first`, `/code-review` (idempotency focus) |
| 6 | Sonnet 5.5 | medium | `/tests-first` |
| 7 | Sonnet 5.5 | medium | Context7, Playwright MCP, frontend-design skill (if installed) |
| 8 | Opus 5.5 | medium | ui-reviewer, Playwright MCP, dataviz guidance |
| 9 | Opus 5.5 | medium | Context7 (Expo), plan mode |
| 10 | Sonnet 5.5 | medium | Context7, optional parallel worktrees |
| 11 | Sonnet 5.5 | medium | spec-reviewer (isolation focus) |
| 12 | Opus 5.5 | medium | ui-reviewer, Playwright MCP / Claude in Chrome, ui-ux-pro-max skill, dataviz guidance |
| 13 | Opus 5.5 | high | ask-permission rules, GitHub/Neon MCP |
| 14 | Sonnet 5.5 | low | Playwright MCP (screenshots), docs-checker |
| 15 | Opus 5.6 | medium | `executing-plans`, one final reviewer |
| 16 | Opus 5.6 | medium | `subagent-driven-development`, one final reviewer |
| 17 | Opus 5.6 | medium | `subagent-driven-development`, one final reviewer |
| 18 | Opus 5.6 | medium | dataviz guidance, one final reviewer |
| 19 | Opus 5.6 | medium | dataviz guidance, one final reviewer |
| 20 | Opus 5.6 | medium | one final reviewer |

---

## 1. Progress Tracker

Status legend: `⬜ Not started` · `🟡 In progress` · `✅ Done` · `⛔ Blocked` · `⏸ Deferred`

| # | Phase | Status | Last updated | Notes |
|---|-------|--------|--------------|-------|
| 0 | Repo bootstrap & conventions | ✅ Done | 2026-12-13 | |
| 1 | API contract, DB schema & codegen | ✅ Done | 2026-12-13 | ADR-0003 |
| 2 | Auth + Money Sources | ✅ Done | 2026-12-14 | ADR-0004 |
| 3 | Categories + Transactions (expenses, incomes, transfers) | ✅ Done | 2026-12-14 | ADR-0005 |
| 4 | Budgets, period summaries & income bar | ✅ Done | 2026-12-14 | ADR-0006 |
| 5 | Recurring transactions + scheduler | ✅ Done | 2026-12-14 | ADR-0007 |
| 6 | Savings goals | ✅ Done | 2026-12-14 | ADR-0008 |
| 7 | Web app — foundation & CRUD screens | ✅ Done | 2026-12-14 | ADR-0009; browser review done in Phase 8 |
| 8 | Web app — dashboard, reports & charts | ✅ Done | 2026-12-15 | ADR-0010 |
| 9 | Mobile app — foundation & quick-add | ✅ Done | 2026-12-16 | ADR-0011; device check pending (§9) |
| 10 | Mobile app — feature parity | ✅ Done | 2026-12-16 | ADR-0012; EAS APK build pending (§9) |
| 11 | Demo mode & seed data | ✅ Done | 2026-12-16 | ADR-0013 |
| 12 | Local use & web UI/UX polish | ✅ Done | 2026-12-16 | ADR-0014; real-data entry and Lighthouse with it moved to §9 |
| 13 | Deployment, IaC & CI/CD | ⏸ Deferred | 2026-12-16 | Deferred by the owner: local use first (§8) |
| 14 | Portfolio polish | ⏸ Deferred | 2026-12-16 | Needs the live demo and APK links from Phase 13 |
| 15 | Showcase & easy install | ✅ Done | 2026-12-28 | ADR-0015; taken ahead of 13 and 14 (§8) |
| 16 | Named budgets | ✅ Done | 2026-12-28 | ADR-0016 |
| 17 | CSV import & export | ✅ Done | 2026-12-29 | ADR-0017 |
| 18 | Income stream trends | ✅ Done | 2026-12-29 | ADR-0018 |
| 19 | Forecast | ✅ Done | 2026-12-29 | ADR-0019 |
| 20 | Tax set-aside | ✅ Done | 2026-12-29 | ADR-0020 |
| B1+ | Backlog phases (optional, §7) | ⏸ Deferred | — | |

---

## 2. Product overview

A personal money manager for one person (the owner). It tracks balances across several money sources, daily expenses and incomes, budgets, recurring payments and savings goals. It ships as a **web app** and a **native mobile app** on one Go API.

There are two deployments of the same code:
- **Private instance:** the owner's real data, behind auth.
- **Public demo instance:** seeded with fake data, reset every night, linked from the GitHub README and the CV.

> **Current focus (2026-12-16):** both cloud deployments and the mobile app are deferred. The owner runs the app locally (`make dev` + the web app), enters real data by hand and works on the web UI/UX (Phase 12). Deployment (Phase 13), portfolio polish (Phase 14), and mobile device checks and APK builds resume later.

### 2.1 Goals
- Fast daily logging (adding an expense on mobile takes 5 seconds or less).
- A clear month view: how much came in, how much went out, and how much is left.
- Production-grade engineering suitable for a portfolio: API-first, tested, documented, CI/CD, IaC.

### 2.2 Non-goals (v1)
- Connecting directly to banks (Open Banking / PSD2).
- Multiple users or shared households in the private instance (the schema stays multi-user-ready).
- Multiple currencies (v1 is **EUR only**, but the money type carries a currency code so it can be extended later).
- Investment portfolio tracking (ETFs and brokers are out of scope).

---

## 3. Requirements

### 3.1 Functional requirements (from the owner)

| ID | Requirement |
|----|-------------|
| FR-01 | Create, read, update and delete **money sources** (e.g. Bank 1, Bank 2, Cardmarket account, Metafy). Each source has a balance. |
| FR-02 | Create, read, update and delete **daily expenses**. |
| FR-03 | View expenses grouped **by month, week and day**. |
| FR-04 | Set and update a **monthly budget**. **Week and day budgets are derived** from the monthly one (see §4.3). **Named budgets** with their own categories and period sit next to it (see §4.7). |
| FR-05 | **Savings goals**: create, update and delete goals, and track progress towards each. |
| FR-06 | Create, read, update and delete **recurring expenses**, posted automatically on schedule. |
| FR-07 | Add **extra incomes**. By default, an extra income increases the current month's budget. |
| FR-08 | **Income bar:** shows the month's total income and fills with that month's expenses. It resets on day 1 of each month (Europe/Lisbon time). |
| FR-09 | Expense **categories**: Food, TCGs, Trips, Subscriptions, Health, Utilities. |
| FR-10 | A **public demo version** for the portfolio, deployed separately with fake data. |
| FR-11 | A **native mobile app** (Expo / React Native). |

### 3.2 Suggested additions (included in core phases)

| ID | Requirement | Why |
|----|-------------|-----|
| FR-12 | Every transaction is **linked to a source**, and balances update automatically. | Keeps the balances accurate. |
| FR-13 | **Transfers** between sources (e.g. Cardmarket → Bank 1). Transfers are not counted as income or expense. | Withdrawing Cardmarket/Metafy money is a transfer, not income. |
| FR-14 | Each source has an **opening balance**, plus a **balance adjustment** action that reconciles it with the real bank value. | Corrects drift without fake expenses. |
| FR-15 | **Income categories**: Salary, Cardmarket sales, Metafy, Other. **Recurring income** (salary). | The income bar needs regular income, not only extra income. |
| FR-16 | **Expected income** on the income bar: recurring income scheduled later this month is shown as a "projected" segment. | Salary often arrives late in the month, and the bar shouldn't look empty until then. |
| FR-17 | **Safe-to-spend today** = (effective month budget − spent this month) ÷ days remaining, including today. | The number that is most useful to see every day. |
| FR-18 | **Category breakdown** of a month (donut/bar chart + table). | Shows where the money goes. |
| FR-19 | **Search and filter** transactions by date range, category, source, text and amount. | Basic usability. |
| FR-20 | **Archive** sources instead of deleting them when they have history. | Keeps the history intact (e.g. when the Millennium account is closed). |
| FR-21 | Free-text **note** on each transaction. | Context such as "Pro Tour booster box". |
| FR-22 | Custom **categories** (add, rename, change colour/icon, archive). The six required ones are seeded. | You'll want "Gym" or "Volleyball" eventually. |
| FR-23 | **Budget warning thresholds**: the bar and the budget turn amber at 80% and red at 100%. | Visual feedback. |
| FR-24 | **Goals are virtual envelopes**: contributions earmark money without moving it, and the UI shows *allocated* vs *free* money. | Saving without needing a separate bank account. |

### 3.3 Non-functional requirements

| ID | Requirement |
|----|-------------|
| NFR-01 | Money is stored as **integer cents (`int64`)**, never as floats. |
| NFR-02 | All "today", "this week" and "this month" calculations use **Europe/Lisbon** time (configurable `APP_TIMEZONE`). Weeks are **ISO weeks (Monday start)**. |
| NFR-03 | API-first: **OpenAPI 3.1 spec** is the contract. The Go server interfaces and the TS client are both **generated** from it, and CI fails if they drift. |
| NFR-04 | Test coverage: Go domain/service ≥ 85%, overall Go ≥ 75%. Web/mobile: all hooks and utility functions are tested, and the key flows are covered by E2E tests. |
| NFR-05 | p95 API latency under 150 ms for list and summary endpoints with 10k transactions. |
| NFR-06 | Security: argon2id password hashing, short-lived JWT access tokens, rotating refresh tokens, rate-limited login, CORS allow-list, no secrets in the repo. |
| NFR-07 | Accessibility: the web app meets WCAG AA for contrast and keyboard navigation. Mobile uses accessible labels. |
| NFR-08 | Documentation: README, architecture diagram (Mermaid), ADRs, API docs (Scalar/Redoc served from the OpenAPI file). |

---

## 4. Domain model & business rules

### 4.1 Entities

```
User            id, email, password_hash, created_at
Source          id, user_id, name, kind[bank|marketplace|platform|cash|savings],
                opening_balance_cents, currency('EUR'), color, icon,
                archived_at?, created_at, updated_at
Category        id, user_id, name, kind[expense|income], color, icon,
                is_system(bool), archived_at?, sort_order,
                tax_rate_bps? (income only), tax_payments (bool, expense only),
                tax_from? (set exactly when either is)
Transaction     id, user_id, type[expense|income|transfer|adjustment],
                amount_cents (>0 always; sign comes from type),
                date (DATE, local), source_id,
                to_source_id? (transfer only), category_id? (expense/income),
                income_kind?[regular|extra] (income only),
                adds_to_budget (bool, default true for extra income),
                note?, recurring_rule_id?, occurrence_date?,
                import_id?, import_key?,
                created_at, updated_at
MonthlyBudget   id, user_id, month (DATE = first day of month), amount_cents
NamedBudget     id, user_id, name, amount_cents, period[weeks|month|year],
                interval_weeks? (1–52, weeks only), start_week? (a Monday, weeks only),
                archived_at?, created_at, updated_at
NamedBudgetCategory  user_id, budget_id, category_id
Import          id, user_id, source_id, file_name, created_at
ImportMapping   user_id, source_id, mapping (columns and formats of the source's CSV), updated_at
RecurringRule   id, user_id, type[expense|income], amount_cents, source_id,
                category_id, income_kind?, note?,
                frequency[daily|weekly|monthly|yearly], interval (int ≥1),
                day_of_month? (1–31, clamped to month end), weekday? (1–7),
                start_date, end_date?, next_run_date, paused(bool),
                created_at, updated_at
SavingsGoal     id, user_id, name, target_cents, deadline?, color, icon,
                archived_at?, created_at, updated_at
GoalContribution id, goal_id, amount_cents (can be negative = withdrawal),
                date, note?
RefreshToken    id, user_id, token_hash, expires_at, revoked_at?
```

Constraints:
- `UNIQUE (recurring_rule_id, occurrence_date)` makes the scheduler idempotent.
- `UNIQUE (user_id, month)` on `MonthlyBudget`.
- A `NamedBudget` name is unique among the user's active budgets, ignoring case.
- A transfer needs `to_source_id ≠ source_id` and has no category.
- A source with transactions can only be **archived**, not deleted. A source with none can be hard-deleted.
- A category with transactions can only be archived.
- `import_key` is unique per user, so a CSV line is imported once (§4.8).

### 4.2 Balances
```
balance(source) = opening_balance
                + Σ income  + Σ transfers in  + Σ adjustments(signed)
                − Σ expense − Σ transfers out
```
- An adjustment carries a signed delta, stored as `amount_cents` plus a direction field or a signed column. Phase 1 decides which and records it in an ADR.
- Balances are **computed in SQL** (a view or an aggregate query) and not stored. If a cached balance is ever needed, it comes with an ADR.
- **Net worth** = Σ balance(all non-archived sources).
- **Allocated to goals** = Σ contributions(all goals). **Free money** = net worth − allocated − tax reserve (§4.11).

### 4.3 Monthly budget (week and day are derived)
Named budgets with their own period and categories are in §4.7. They don't change anything in this section.

- `base_budget(M)` = `MonthlyBudget.amount_cents` for month M. If none is set, it inherits the most recent earlier month's budget. If there is none, it is 0 (meaning "not set").
- `extra_budget(M)` = Σ income transactions in M where `income_kind = extra AND adds_to_budget = true`.
- `effective_budget(M)` = base_budget(M) + extra_budget(M).
- `daily_budget(d)` = effective_budget(month(d)) ÷ days_in_month(month(d)). Use integer division and give the remainder cents to the last day so the days sum exactly to the month.
- `weekly_budget(W)` = Σ daily_budget(d) for each d in ISO week W. This handles weeks that cross a month boundary.
- `spent(period)` = Σ expense amounts in the period. Transfers and adjustments are excluded.
- `safe_to_spend_today` = max(0, max(0, effective_budget(M) − spent(M on days other than today)) ÷ days_remaining_including_today − spent(today)). Expenses already entered for later in M count (ADR-0006).
- Status thresholds: `ok` under 80%, `warning` from 80% to under 100%, `over` at 100% or more.

### 4.4 Income bar (per calendar month)
- `income_received(M)` = Σ income transactions in M (regular + extra).
- `income_expected(M)` = Σ amounts of active recurring **income** rules with an occurrence later in M that hasn't been posted yet.
- `bar_capacity` = income_received + income_expected.
- `bar_fill` = spent(M).
- The response includes `received`, `expected`, `spent`, `remaining = capacity − spent`, `percent` and `status`.
- It "resets" on day 1 because it is always computed for the current calendar month in `APP_TIMEZONE`. No reset job is needed.

### 4.5 Recurring rules
- The scheduler runs **daily at 00:05 Europe/Lisbon**, plus **catch-up on startup**: for every rule where `next_run_date ≤ today` and it isn't paused, it posts every missed occurrence up to today and advances `next_run_date`.
- Posting is **idempotent** (it relies on the unique constraint).
- A monthly rule on day 29, 30 or 31 is clamped to the last day of shorter months.
- Editing a rule only affects **future** occurrences. Occurrences already posted are normal transactions and can be edited or deleted. Deleting a posted occurrence does **not** re-post it.
- Because hosts like Fly.io may sleep, a protected endpoint `POST /internal/jobs/recurring:run` can also be called by a GitHub Actions cron. This is a fallback.

### 4.6 Seeded categories
- Expense (system): **Food, TCGs, Trips, Subscriptions, Health, Utilities**, plus *Other*.
- Income (system): **Salary, Cardmarket sales, Metafy, Other income**.

### 4.7 Named budgets
- **Name:** trimmed, 1 to 100 characters. Unique among the user's active budgets, ignoring case.
- **Amount:** int64 cents, greater than 0. One amount per budget; changing it applies to past periods too.
- **Categories:** at least one, all of kind `expense`. A category can be in several budgets, and its expenses then count in each. An archived category can't be newly added, but one already in the budget stays and still counts.
- **Period:**
  - `weeks`: every N weeks (1 to 52) counted from `start_week`, a Monday. Periods also extend before it, so past expenses can be paged through.
  - `month`: the calendar month. `year`: 1 January to 31 December.
- `spent` = Σ expenses in the budget's categories dated within the period, including ones dated later in it. Transfers, adjustments and income never count.
- `remaining` = amount − spent, which can be negative. Percent and status use the §4.3 thresholds.
- No rollover, and extra income doesn't raise a named budget.
- Archived budgets are hidden by default and can be restored unless their name is taken. Deleting a budget never touches transactions.
- The current period is the one containing today in `APP_TIMEZONE`.

### 4.8 CSV import and export
- **File:** decoded in the browser, at most 2 MiB and 5,000 rows. The column mapping is detected the first time and remembered per source.
- **Mapping reuse:** only for a file with exactly the same header cells, on whatever line, or without a header when its first line reads as a transaction. Otherwise the columns are detected again. Transactions on or above the header line are shown as errors.
- **Quotes:** a file with malformed quotes, or with a quoted field that holds what looks like another row after a line break, is read line by line. Kakeibo's own export is exempt.
- **Amounts** are parsed to cents by string arithmetic. A row with a bad date or a bad or zero amount is shown as an error and never imported. So is a row whose `Moeda`, `Currency` or `Divisa` column holds anything but EUR.
- **Type:** negative is an expense, positive an income. The user can turn a row into a transfer with another source.
- **Already imported:** each imported row stores a key, a hash of source, date, signed amount, description and its position among identical rows in the file. The same line is never imported twice.
- **Possible duplicate:** an existing transaction on the source with the same signed amount within 3 days whose own line isn't in the file. Those imported into this source count only between the file's first and last date. Unticked by default; the user decides.
- **Category and income kind** are copied from the latest transaction of the same type with the same description, otherwise *Other* / *Other income* and `regular`. An import doesn't raise the budget unless asked.
- **Commit** is all or nothing. **Undo** deletes everything an import created, including rows edited since; 409 if an involved source is archived.
- **Export:** the transactions matching the list's filters, UTF-8 with BOM, `;` and decimal commas. Text that could run as a formula is escaped with `'`. Transfers are negative, except the ones into the source the list is filtered by.
- **Importing an export:** if the file names the chosen source, signs are taken from its side and rows of other sources are errors. Otherwise the source common to every row is used; between two, the one the signs already fit, else the first row's `source`. Without one, every row is an error.

### 4.9 Income trends
- **Window:** 3 to 24 months, 12 by default, ending at a chosen month or the current one.
- **Streams:** one per income category with income in the window, archived ones included. Months without income are 0.
- **Complete months** are those before the current month in `APP_TIMEZONE`.
- **Monthly average** = income in the window's complete months ÷ their number, rounded half up to the cent. Absent with no complete month.
- **Change** = the last 3 complete months of the window against the 3 before them, in percent. Absent with fewer than 6 complete months or when the earlier 3 have no income.

### 4.10 Forecast
- **Window:** the rest of the current month, then 1 to 12 full months (6 by default).
- **Committed:** occurrences of active rules that aren't posted yet, plus income and expenses dated after today. An overdue occurrence counts in the current month. Paused rules, rules held by an archived source or category, and entries on an archived source don't count.
- **Projected:** the average monthly income and expense over the last 3 complete months, rounded half up, without transactions posted by a rule (those with an `occurrence_date`).
  - With less history, it uses the complete months since the first income or expense entered outside a rule. That entry's month counts only if it is dated the 1st. With none, there is no projection.
  - In each month, amounts already entered outside a rule are subtracted, to a minimum of 0.
- **Balance:** opens with net worth without entries dated after today, then adds committed and projected income and subtracts committed and projected expenses. A second balance uses committed amounts only.
- Transfers and adjustments never count as income or expense.

### 4.11 Tax set-aside
- An income category can have a **tax rate**, 0.01% to 100% with two decimals, and a **counts from** date. An expense category can be marked as **tax payments**, also with a date.
- `set_aside(category)` = Σ income in the category since its date × rate, rounded up to the cent.
- `tax_reserve` = max(0, Σ set_aside − Σ tax payments since their date).
- Entries dated in the future, archived categories and entries on archived sources count.
- A new rate applies to all income since the date.
- Safe-to-spend, budgets, named budgets and the forecast ignore the reserve.
- It is an estimate, not a tax calculation.

---

## 5. Architecture & technology

### 5.1 Stack (decided)

| Layer | Choice | Notes |
|-------|--------|-------|
| API | **Go (latest stable)** | `net/http` + **chi** router |
| API contract | **OpenAPI 3.1** (`api/openapi.yaml`) | Go server stubs via **oapi-codegen** (strict server); TS client via **openapi-typescript** + **openapi-fetch** |
| DB | **PostgreSQL 16+** | Local: Docker. Cloud: **Neon** |
| DB access | **sqlc** + **pgx/v5** | Type-safe SQL, no ORM |
| Migrations | **goose** | SQL migrations embedded in the binary |
| Config | env vars (`caarlos0/env` or similar) | `.env.example` committed |
| Logging | `log/slog` (JSON in prod) | request-id middleware |
| Validation | OpenAPI request validation middleware + domain validation | |
| Auth | argon2id, JWT access token (15 min) + rotating refresh token (30 d) | Web: httpOnly cookie. Mobile: Expo SecureStore |
| Monorepo (JS) | **pnpm workspaces + Turborepo** | |
| Web | **Vite + React + TypeScript**, **TanStack Router**, **TanStack Query**, **Tailwind CSS + shadcn/ui**, **Recharts**, **react-hook-form + zod** | |
| Mobile | **Expo (latest SDK) + Expo Router**, TanStack Query, **NativeWind**, **react-native-reanimated** (bar animation), **victory-native** or similar for charts, Expo SecureStore | EAS Build for APK/AAB |
| Shared TS | `packages/api-client` (generated), `packages/shared` (zod schemas, money formatting, date helpers, query hooks) | |
| Testing (Go) | `testing` + table tests, **testcontainers-go** (real Postgres), `httptest` | |
| Testing (web) | **Vitest + React Testing Library**, **Playwright** E2E, **MSW** for API mocks | |
| Testing (mobile) | **Jest + React Native Testing Library**; **Maestro** E2E flows (optional) | |
| Lint/format | golangci-lint, gofumpt; ESLint + Prettier; `tsc --noEmit` | |
| CI/CD | **GitHub Actions** | lint, test, codegen drift check, build, deploy |
| Hosting | **Fly.io** (API + web static) ×2 apps (private, demo); **Neon** Postgres ×2 databases | ~€0–5/month |
| IaC | **Terraform** (Neon provider; Fly via `fly.toml` + flyctl in CI, or the Fly Terraform provider if it is stable — decide in Phase 13) | |
| API docs | **Scalar** (or Redoc) served at `/docs` from the OpenAPI file | |

### 5.2 Repository layout
```
kakeibo/
├── SPEC.md                  # this file
├── CLAUDE.md                # rules for Claude Code (grows over time)
├── README.md
├── Makefile                 # make dev, make test, make gen, make lint
├── docker-compose.yml       # postgres (+ api for full-stack local run)
├── api/
│   └── openapi.yaml         # THE contract
├── server/                  # Go module
│   ├── cmd/api/main.go
│   ├── internal/
│   │   ├── config/
│   │   ├── http/            # router, middleware, handlers (implements generated strict server)
│   │   ├── gen/             # oapi-codegen output (do not edit)
│   │   ├── domain/          # pure business logic: money, budget math, recurrence, balances
│   │   ├── service/         # use-cases; orchestrates domain + store
│   │   ├── store/           # sqlc queries + generated code
│   │   ├── auth/
│   │   └── jobs/            # recurring scheduler
│   ├── migrations/          # goose SQL
│   └── sqlc.yaml
├── apps/
│   ├── web/                 # Vite React app
│   └── mobile/              # Expo app
├── packages/
│   ├── api-client/          # generated TS types + openapi-fetch client
│   └── shared/              # zod, formatters, date utils, TanStack Query hooks
├── infra/                   # terraform + fly.toml(s)
├── docs/
│   ├── adr/                 # 0001-record-architecture-decisions.md, ...
│   ├── architecture.md      # Mermaid diagrams
│   └── screenshots/
└── .github/workflows/
```

### 5.3 Architecture rules
- `domain/` has **no imports** from http, store or any framework. It is pure functions and types, and it is the most heavily tested layer.
- Handlers are thin: decode (generated) → call service → map to response.
- Every query is scoped by `user_id`, which comes from the auth context.
- Errors use RFC 9457 **Problem Details** (`application/problem+json`).
- Dates on the wire are ISO `YYYY-MM-DD` for local dates and RFC 3339 for timestamps. Money on the wire is `{ "amountCents": 1234, "currency": "EUR" }`.
- Never edit generated code. Change `openapi.yaml` or the SQL, then run `make gen`.

### 5.4 API surface (v1, finalised in Phase 1)
```
POST   /auth/login            POST /auth/refresh       POST /auth/logout     GET /me

GET    /sources               POST /sources
GET    /sources/{id}          PATCH /sources/{id}      DELETE /sources/{id}
POST   /sources/{id}/archive  POST /sources/{id}/unarchive
POST   /sources/{id}/adjust   (reconcile to an actual balance)

GET    /categories            POST /categories         PATCH /categories/{id}
POST   /categories/{id}/archive

GET    /transactions?from&to&type&sourceId&categoryId&q&minCents&maxCents&cursor&limit
POST   /transactions          GET/PATCH/DELETE /transactions/{id}
POST   /transfers             (creates a type=transfer transaction)
GET    /transactions/export?<same filters>    (text/csv)

POST   /imports/preview       POST /imports           GET /imports
DELETE /imports/{id}          (undo)

GET    /budgets/{yyyy-mm}     PUT /budgets/{yyyy-mm}
GET    /named-budgets?date&includeArchived   POST /named-budgets
GET    /named-budgets/{id}?date              PATCH/DELETE /named-budgets/{id}

GET    /summary/day/{yyyy-mm-dd}
GET    /summary/week/{yyyy-Www}
GET    /summary/month/{yyyy-mm}     # totals, by-category, by-day series, budget status
GET    /summary/income-trend?end&months   # income per category and month, average, change
GET    /forecast?months             # committed and projected balances per month
GET    /tax-reserve                 # reserve, set-aside per category, payments
GET    /dashboard                   # income bar, safe-to-spend, net worth, allocated/reserved/free, upcoming recurring

GET    /recurring             POST /recurring
GET/PATCH/DELETE /recurring/{id}
POST   /recurring/{id}/pause  POST /recurring/{id}/resume
GET    /recurring/upcoming?days=30

GET    /goals                 POST /goals              GET/PATCH/DELETE /goals/{id}
POST   /goals/{id}/contributions  DELETE /goals/{id}/contributions/{cid}

POST   /internal/jobs/recurring:run   (shared-secret header)
GET    /healthz   GET /readyz   GET /docs   GET /openapi.yaml
```

### 5.5 Environments
| Env | API | DB | Data |
|-----|-----|----|------|
| local | `make dev` | docker Postgres `kakeibo` (volume `pgdata`) | the owner's real data, entered by hand (Phase 12) |
| local demo | `DEMO_MODE=true make dev` | docker Postgres `kakeibo_demo` | fake, `cmd/seed` |
| private | `kakeibo-api.fly.dev` (or custom domain) | Neon `kakeibo-prod` | real — deferred (Phase 13) |
| demo | `kakeibo-demo.fly.dev` | Neon `kakeibo-demo` | fake, reset nightly, `DEMO_MODE=true` — deferred (Phase 13) |

Until Phase 13 the local `kakeibo` database is the only copy of the owner's real data. Tests and E2E never touch it (Go tests use testcontainers, Playwright uses `kakeibo_e2e`).

---

## 6. Implementation phases

> Each phase = **one Claude Code session**. Each phase ends with green CI, ticked checkboxes, a filled Session log and an updated tracker.

---

### Phase 0 — Repo bootstrap & conventions
**Goal:** an empty but well-structured monorepo that builds, lints and tests in CI.

**Tasks**
- [x] Initialise git, `.gitignore`, `.editorconfig`, MIT `LICENSE`.
- [x] Create the folder layout from §5.2 with placeholder READMEs.
- [x] Set up the Go module in `server/` with a minimal `cmd/api` serving `GET /healthz`.
- [x] Set up pnpm workspace + Turborepo with empty `apps/web`, `apps/mobile` and `packages/*` (create the apps in their own phases; for now add only package.json stubs).
- [x] `docker-compose.yml` with Postgres 16 and a healthcheck.
- [x] `Makefile` targets: `dev`, `test`, `lint`, `gen`, `db-up`, `db-down`, `migrate`.
- [x] golangci-lint config, ESLint + Prettier base configs.
- [x] `CLAUDE.md` holding: the session workflow from §0, the architecture rules from §5.3, the commit convention (Conventional Commits), "never edit generated code", the two-commit tests-first rule.
- [x] **Claude Code toolkit (§0.1):** skills `start-phase`, `finish-phase`, `tests-first`, `gen` in `.claude/skills/`; subagents `spec-reviewer`, `test-writer`, `ui-reviewer`, `docs-checker` in `.claude/agents/`; hooks + permission rules in `.claude/settings.json`; `make check-fast` target for the Stop hook; Context7 MCP added. Verify with `/hooks`, `/agents` and `/context all`.
- [x] ADR-0001 (record architecture decisions) and ADR-0002 (stack choice: Go + React + Expo + Postgres, with the reasons).
- [x] GitHub Actions `ci.yml`: Go lint + test, and a JS lint/typecheck job that becomes active once the apps exist.
- [x] README skeleton: project pitch, status badge, "Getting started".

**Acceptance criteria**
- `make dev` starts Postgres and the API, and `curl localhost:8080/healthz` returns `200 {"status":"ok"}`.
- `make test` and `make lint` pass locally and in CI.

**🤖 Claude Code**
- **Model / effort:** Sonnet 5.5 (`/model sonnet`) · `/effort medium`
- **Mode:** Plan mode for the layout, then default mode
- **Skills & commands:** None yet: this phase **creates** the toolkit. Run `/init` only to compare; keep the CLAUDE.md content from this task list
- **Subagents:** None yet (created here)
- **MCP:** Context7
- **Kickoff prompt:**
  ```
  @SPEC.md We're starting Phase 0. Read §0, §0.1, §5 and Phase 0. Propose a plan for the repo bootstrap and the Claude Code toolkit (skills, subagents, hooks, settings). Don't write code until I approve the plan.
  ```
- **Before closing:** Restart Claude Code once so the new hooks, skills and agents load, then check `/hooks`, `/agents` and that `/start-phase` appears. Then run `/finish-phase` (it exists now).

**Session log**
- _Date:_ 2026-12-13
- _Done:_ Full layout, Go module with `/healthz` (test first, chi), docker-compose, Makefile, golangci/ESLint/Prettier configs, pnpm+Turbo stubs, CLAUDE.md, ADR-0001/0002, ci.yml, README, Claude Code toolkit (4 skills, 4 agents, hooks, permissions, Context7 in `.mcp.json`).
- _Decisions:_ Spec lives at `docs/KakeiboSPEC.md` (not root `SPEC.md`); skills and CLAUDE.md point there. Hooks are Node scripts in `.claude/hooks/` for Windows portability. Stop hook runs `go build`/`go vet` directly instead of `make check-fast` (make is not installed on this machine); the Makefile target still exists.
- _Deviations from spec:_ No plan-mode approval step and no separate test/impl commits; nothing committed (global rule: commit only when asked).
- _Follow-ups:_ Optional `.gitattributes` (`* text=auto eol=lf`) to silence CRLF warnings. Verified: `make test`, `make lint`, `make check-fast`, healthz, Postgres healthy, toolkit loaded, CI green.

---

### Phase 1 — API contract, DB schema & codegen
**Goal:** the full v1 contract and schema exist, and the whole codegen pipeline works end to end.

**Tasks**
- [x] Write `api/openapi.yaml` covering **all** endpoints in §5.4 with schemas, examples and Problem Details errors.
- [x] Goose migrations for every entity in §4.1, with constraints and indexes (`transactions(user_id, date)`, `(user_id, category_id, date)`, `(source_id)`).
- [x] Decide how adjustments are signed (§4.2) and record it in an ADR.
- [x] Seed migration (or a startup step) for the system categories in §4.6.
- [x] `sqlc.yaml` plus initial queries (enough to compile).
- [x] oapi-codegen config, which generates the strict server interface into `internal/gen`.
- [x] `packages/api-client`: openapi-typescript + openapi-fetch wrapper with an auth interceptor slot.
- [x] `make gen` runs all generators. A CI job runs `make gen` and fails if `git diff` is not empty.
- [x] Serve `/openapi.yaml` and `/docs` (Scalar).
- [x] Domain package: `Money` type (int64 cents + currency) with add/sub/format helpers, plus exhaustive tests.

**Acceptance criteria**
- `make migrate` applies cleanly on an empty DB. The down migrations work.
- The OpenAPI file passes lint (`redocly lint` or `spectral`).
- The generated Go and TS compile, and the CI drift check works.
- `/docs` renders the API reference.

**🤖 Claude Code**
- **Model / effort:** Opus 5.5 (`/model opus`) · `/effort high` — schema and contract are expensive to change later
- **Mode:** Plan mode
- **Skills & commands:** `/start-phase`, `/gen`, `/finish-phase`
- **Subagents:** `spec-reviewer`: check that `openapi.yaml` covers every endpoint in §5.4 and every field in §4.1
- **MCP:** Context7 (oapi-codegen strict server, sqlc + pgx, goose, openapi-typescript)
- **Kickoff prompt:**
  ```
  /start-phase. ultrathink about the schema: how adjustments are signed, the indexes needed for the summary queries, and how the recurring idempotency constraint works. Propose the ADR before writing migrations.
  ```
- **Before closing:** `/code-review` focused on the migrations and the OpenAPI file.

**Session log**
- _Date:_ 2026-12-13
- _Done:_
  - OpenAPI 3.1 contract covering all of §5.4 (passes `redocly lint`).
  - Goose migrations for every §4.1 entity, in 3 files: tables, the `source_ledger`/`source_balances` views, and the category-seeding trigger.
  - Testcontainers suite: migrations up, down, up, plus constraint, index and balance checks.
  - `cmd/migrate` with `up`, `down`, `reset` and `status`.
  - Domain `money` package at 100% coverage.
  - oapi-codegen v2.9 chi strict server in `internal/gen`, mounted with `Unimplemented` so every route returns 501 for now.
  - sqlc 1.31 (via Docker) with the first queries.
  - `@kakeibo/api-client`: openapi-typescript + openapi-fetch, auth middleware, Vitest tests.
  - `/openapi.yaml` and Scalar `/docs`.
  - Makefile targets `gen`, `lint-api`, `migrate` and `migrate-down`.
  - CI `codegen` job: OpenAPI lint and drift check.
- _Decisions:_
  - ADR-0003 records the schema decisions:
    - Adjustments store a positive `amount_cents` plus a `direction`.
    - `UNIQUE (recurring_rule_id, occurrence_date)`, and deleting a rule sets the link to NULL.
    - UUID primary keys.
    - Enums are TEXT columns with CHECK constraints.
    - A trigger seeds the system categories.
    - Composite `(user_id, id)` foreign keys stop a row from referencing another user's source, category or rule.
    - The rules left to the service layer.
  - Code generators run as a `go tool` (oapi-codegen) or in Docker (sqlc, because there is no cgo on Windows).
  - The Meta endpoints (`/healthz`, `/readyz`, `/docs`, `/openapi.yaml`) are in the contract but excluded from codegen, and served by plain chi handlers.
  - `make gen` copies the spec into `server/internal/http/apispec/` so `go:embed` can serve it.
  - `.gitattributes` forces LF line endings.
- _Deviations:_
  - `go.mod` moved to Go 1.26, which current pgx, goose and testcontainers require.
  - `refresh_tokens` has two extra columns, `family_id` and `created_at`, for Phase 2 reuse detection.
  - The contract, codegen config and generated code were committed as `feat:` without a failing test first. The hand-written units (money, migrations, docs routes, client) were tests-first.
  - `make` is not installed locally, so I ran each target's commands directly.
  - The CI `codegen` job has not run yet, because nothing is pushed.
  - `/docs` was verified over HTTP (200, Scalar page) but not in a browser.
- _Follow-ups:_ see §9 (`/readyz` handler, more contract examples, OpenAPI 3.1 request validation, `demoMode`).

---

### Phase 2 — Auth + Money Sources (FR-01, FR-12 partial, FR-14, FR-20)
**Goal:** the owner can log in and manage sources with correct computed balances.

**Tasks**
- [x] Owner bootstrap: if no user exists, create one from `OWNER_EMAIL` / `OWNER_PASSWORD` on startup.
- [x] `/auth/login`, `/auth/refresh` (rotation + reuse detection → revoke the token family), `/auth/logout`, `/me`.
- [x] Auth middleware. Rate limiting on login (e.g. 5 attempts/min/IP).
- [x] Sources CRUD, with archive/unarchive and the delete rule (hard delete only if the source has no transactions).
- [x] Balance query (view or aggregate) per §4.2. It returns `balanceCents` on every source.
- [x] `POST /sources/{id}/adjust` creates an adjustment transaction for the delta needed to reach the actual balance.
- [x] Integration tests with testcontainers (auth flows, CRUD, ownership isolation: user A cannot see user B's sources).

**Acceptance criteria**
- Every endpoint except auth, health and docs returns 401 without a token.
- Creating "Bank 1" with an opening balance of €1,000.00 and adjusting it to €950.00 gives a balance of 95000 cents and creates one adjustment transaction.
- Deleting a source that has transactions → `409` Problem Details telling the client to archive it instead.

**🤖 Claude Code**
- **Model / effort:** Opus 5.5 (`/model opus`) · `/effort high` — auth and security
- **Mode:** Plan mode → default
- **Skills & commands:** `/start-phase`, `/tests-first auth`, `/tests-first sources`, `/finish-phase`
- **Subagents:** `test-writer` for the auth flows (refresh rotation, reuse detection, rate limiting) and ownership isolation
- **MCP:** Context7 (argon2id in Go, JWT library)
- **Kickoff prompt:**
  ```
  /start-phase. Pay attention to refresh-token rotation with reuse detection and to user isolation in every query. List the security tests you'll write first.
  ```
- **Before closing:** `/code-review` asking specifically for a security review of auth, tokens and query scoping.

**Session log**
- _Date:_ 2026-12-14
- _Done:_
  - Owner bootstrap from `OWNER_EMAIL` / `OWNER_PASSWORD` (idempotent, only when there are no users). Migrations run on startup, `/readyz` pings the DB, and config is validated (`JWT_SECRET` at least 32 bytes, `APP_TIMEZONE`, `COOKIE_SECURE`).
  - Auth:
    - argon2id passwords, with a dummy verify for unknown emails.
    - HS256 access tokens lasting 15 minutes.
    - Opaque refresh tokens (only the SHA-256 is stored), rotated within a family. Reuse revokes the family.
    - The web refresh token is an httpOnly SameSite=Strict cookie on `/auth`; mobile gets it in the body.
    - Logout revokes the family and always clears the cookie.
  - Bearer middleware with a fail-closed allow-list, a login rate limit (5/min per `Fly-Client-IP` or peer), and a 64 KiB body cap. Server timeouts are set. Router errors, decode errors and panics all return Problem Details.
  - Sources: CRUD, archive and unarchive, and `balance` computed via `source_balances`. Delete returns 409 when transactions or recurring rules reference the source. Adjust creates a single locked adjustment, dated in `APP_TIMEZONE` when no date is given. Archived sources can't be edited or adjusted. Amounts are bounded at ±10^15 cents.
  - Domain `balance.AdjustmentFor`.
  - `internal/app` wiring, and a `testdb` helper that gives each test its own migrated database on one container.
  - Tests:
    - Unit tests for auth primitives, config and domain.
    - Testcontainers HTTP tests for every auth flow: rotation, reuse, concurrent refresh, expiry, logout, rate limit, IP handling.
    - An OpenAPI-driven 401 sweep, sources CRUD and balances, and ownership isolation.
    - Hardening tests from the review.
  - Coverage: domain 96.8%, services 86.8%, Go overall 91.2% (generated code excluded).
- _Decisions:_
  - ADR-0004 records the auth, token, rate-limit, request-limit and timestamp decisions.
  - The Decisions log gained four entries (2026-12-14): HS256 only, client-IP source, read-only archived sources, and the amount and body bounds.
- _Deviations:_
  - CORS allow-list deferred to Phase 7, because the web app is served from the same origin.
  - `/internal/jobs/recurring:run` needs a bearer token until Phase 5 adds `X-Job-Secret`.
  - Source `created_at`, `updated_at` and `archived_at` use DB `now()`, not the injected clock (ADR-0004).
  - Refresh-token queries are keyed by token hash or family, not `user_id`, because the hash is the bearer secret.
  - Operations from later phases are hand-written stubs in `internal/http/unimplemented.go` that return 501. Each phase removes its own stubs.
  - The sources tests advanced the clock past the 15-minute access-token lifetime, so they were fixed after their `test:` commit.
  - `make` and `golangci-lint` are not installed locally: the targets were run by hand, and lint ran in Docker.
- _Follow-ups:_ see §9 (bootstrap warning, deleted-user tokens, coverage gate, refresh serialisation on web).

---

### Phase 3 — Categories + Transactions (FR-02, FR-09, FR-12, FR-13, FR-15, FR-19, FR-21, FR-22)
**Goal:** full transaction management with correct effects on balances.

**Tasks**
- [x] Categories: list (filter by kind, include archived?), create, rename/recolour, archive. System categories can be renamed but not deleted.
- [x] Transactions CRUD (expense, income with `income_kind`, `adds_to_budget`), validated against §4.1.
- [x] `POST /transfers` (validates that the two sources differ and that neither is archived).
- [x] List endpoint with all filters from §5.4, **cursor pagination** (date desc, id desc), and text search on note and category name.
- [x] Domain tests for the validation rules. Integration tests that check balances after create, update (changing amount or source) and delete.

**Acceptance criteria**
- Expense €12.50 from Bank 1 → Bank 1 balance −1250. Edit it to €10 on Bank 2 → Bank 1 is restored, Bank 2 −1000.
- Transfer €100 from Cardmarket to Bank 1 → both balances move, and month income and expense totals are unchanged.
- Filtering by category plus date range plus text works, and pagination is stable.

**🤖 Claude Code**
- **Model / effort:** Opus 5.5 (`/model opus`) · `/effort medium`
- **Mode:** Plan mode → default
- **Skills & commands:** `/start-phase`, `/tests-first transactions`, `/tests-first transfers`, `/finish-phase`
- **Subagents:** `test-writer` for balance effects (create/edit/delete/move between sources) · `spec-reviewer` at the end
- **MCP:** Context7 if needed (cursor pagination with sqlc)
- **Kickoff prompt:**
  ```
  /start-phase. Start with the balance-effect tests from the acceptance criteria. Cursor pagination must be stable on (date desc, id desc).
  ```
- **Before closing:** `/code-review`.

**Session log**
- _Date:_ 2026-12-14
- _Done:_
  - Domain package `internal/domain/txn`:
    - validation for expenses and incomes, transfers and edits (an edit is merged onto the stored transaction and checked again)
    - the adjustment edit rules
    - the opaque `(date, id)` cursor and the list filter checks
  - Categories: list (by kind, with or without archived), create, update and archive.
    - Two active categories of the same kind can't share a name, ignoring case (migration `00004`).
    - System categories can't be archived.
    - A new category goes before "Other" unless told otherwise.
  - Transactions: create, get, edit and delete.
    - Every source involved is locked in a fixed order, and categories are locked `FOR SHARE`.
    - A missing or another user's source or category → 400. Another user's transaction → 404. An archived source or category → 409.
  - `POST /transfers`. Transfers can be edited (amount, either source, swapping) and deleted.
  - `GET /transactions`:
    - every §5.4 filter, with `sourceId` matching either side of a transfer
    - text search on the note and the category name, treated literally
    - keyset pagination on (date desc, id desc), page size 50 by default and 200 at most
  - OpenAPI: 409s for category create, update and archive and for transaction delete, plus 400s for a bad `kind` filter and malformed transaction ids. All generated code was rebuilt.
  - Tests:
    - domain table tests
    - testcontainers HTTP tests for the three acceptance criteria and the balance effects of create, edit (amount, source) and delete
    - archived sources and categories, adjustments, isolation between users
    - pagination stability while rows are being written
    - the code-review and spec-review regressions
  - Coverage (generated code excluded): domain 97.7%, service 90.7%, Go overall 91.9%.
- _Decisions:_ ADR-0005. Five entries were added to the Decisions log on 2026-12-14:
  - an archived source makes its transactions read-only
  - adjustments can only have their date and note edited
  - category names are unique per kind
  - system categories can't be archived
  - new categories go before "Other"
- _Deviations:_
  - The `test-writer` ran while the transactions implementation was already in the working tree. Its tests were re-run against the stubs (the implementation was stashed) before the `test:` commit. The required-date check and its tests were added to the domain after that run.
  - `/code-review` found a real bug: the backslash escape in text search did nothing. It was first dismissed by mistake, then confirmed by a failing test and fixed.
  - Two code-review fixes and one spec-review test passed on their first run, because they pin behaviour that already existed:
    - the `FOR SHARE` category lock (not tested: it needs a timing-dependent race)
    - the adjustment-on-archived-source test
  - "Month income and expense totals unchanged" (acceptance criterion 2) is checked through SQL sums and through `GET /transactions?type=…`. The summary endpoints arrive in Phase 4.
  - Archived categories can still be renamed and recoloured. Only sources are read-only once archived.
  - `make` is not installed locally, so the `make test`, `make lint` and `make gen` steps were run by hand. golangci-lint ran in Docker.
- _Follow-ups:_ see §9 (category unarchive endpoint, `pg_trgm` index if Phase 4 measures slow text search).

---

### Phase 4 — Budgets, period summaries & income bar (FR-03, FR-04, FR-07, FR-08, FR-16, FR-17, FR-18, FR-23)
**Goal:** all the budget maths and summary endpoints, implemented as pure, well-tested domain code.

**Tasks**
- [x] `domain/budget`: implement every formula in §4.3 as pure functions. **Table-driven tests** covering: February, leap years, a week spanning two months, months with no budget (inheritance), remainder-cent distribution, the extra-income effect, safe-to-spend on the last day of the month.
- [x] `domain/incomebar`: §4.4, including expected recurring income (uses the recurrence helper from Phase 5. For now, stub it behind an interface and complete it in Phase 5).
- [x] `PUT/GET /budgets/{yyyy-mm}`.
- [x] `GET /summary/day|week|month`: totals (income, expense, net), budget, spent, remaining, status, by-category breakdown, by-day series (for charts).
- [x] `GET /dashboard`: income bar, safe-to-spend today, net worth, allocated/free (goals = 0 until Phase 6), current-month budget status.
- [x] Timezone handling via `APP_TIMEZONE`. Inject a clock interface so tests can freeze "now".

**Acceptance criteria**
- With a €1,500 budget for Dec 2026 (31 days): `daily` sums exactly to 150000 cents across the month. The week 2026-W53 (Dec 28 – Jan 3) budget = 4 Dec days + 3 Jan days (using Jan's budget).
- An extra income of €200 with `adds_to_budget=true` → effective budget €1,700, and daily/weekly values are recomputed.
- Income bar on Dec 1 with no income yet but salary recurring on the 25th → `received=0`, `expected=salary`, `capacity=salary`.
- Domain package coverage ≥ 90%.

**🤖 Claude Code**
- **Model / effort:** Opus 5.5 (`/model opus`) · `/effort xhigh` — date and rounding edge cases are easy to miss
- **Mode:** Plan mode
- **Skills & commands:** `/start-phase`, `/tests-first budget-domain` **before any implementation**, `/finish-phase`
- **Subagents:** `test-writer` writes the table tests for §4.3 and §4.4 from the spec alone · `spec-reviewer` checks every formula
- **MCP:** None
- **Kickoff prompt:**
  ```
  /start-phase. This phase is pure domain maths. First have test-writer produce the table tests for every formula in §4.3 and §4.4 (Feb, leap year, ISO week crossing months incl. 2026-W53, remainder cents, budget inheritance, extra income, last day of month). Commit them failing, then implement.
  ```
- **Before closing:** `/code-review` asking it to look for off-by-one and timezone bugs.

**Session log**
- _Date:_ 2026-12-14
- _Done:_
  - `domain/budget`: months, ISO weeks, inheritance, daily split with the remainder on the last day, range and weekly budgets, percent, status, safe-to-spend. `domain/incomebar`: the bar. Both are at 100% coverage.
  - `GET/PUT /budgets/{month}`, `GET /summary/day|week|month` and `GET /dashboard`. Each reads one repeatable-read snapshot; "today" comes from the injected clock in `APP_TIMEZONE`.
  - Expected recurring income sits behind `service.ExpectedIncome`. The no-op stub stays until Phase 5, and tests inject a fake through `app.Options`.
  - A latency test (`KAKEIBO_PERF=1`) with 10k transactions: p95 is 6–31 ms on every list, summary and dashboard endpoint.
- _Decisions:_ see §8 and ADR-0006:
  - safe-to-spend formula, including expenses entered for later in the month
  - no budget gives percent 0, and status is over once something is spent
  - a budget of 0 is a set value that later months inherit
- _Deviations:_
  - §4.3's safe-to-spend wording ("up to yesterday") was widened after `/code-review`, with the owner's approval, so bills entered ahead count now.
  - One test-writer expectation had an arithmetic slip (100000 − 79999). It was fixed in its own `test:` commit.
  - The status check first used `spent×5 ≥ budget×4`, which can overflow on huge period sums. It now uses `spent ≥ budget − ⌊budget/5⌋`.
  - Review findings that needed no change:
    - The reviewer said `float32` percents would reach clients as long decimals. Go's encoder actually writes `79.999`, so the contract stays as it is.
    - A test for regular income with `addsToBudget=true` was suggested. Phase 3 validation already rejects that combination.
  - The spec-review gap tests (amount cap, future-dated expense, no-budget dashboard) passed on their first run, because they pin behaviour that already existed.
  - Fixes from a second `/code-review`, run by the owner after the phase closed:
    - Month totals are bounded at 10^18, so figures fail instead of wrapping.
    - The summaries use the tested `DailyBudgets`/`RangeBudget`, and `DailyBudget` was removed.
    - Periods are limited to years 0001–9999.
    - `PUT /budgets` writes and reads back in one transaction.
    - Comments that only restated the code were removed.
    - The PUT race has no test, because it depends on timing. Nor does reading expected income in the dashboard snapshot (it needs a concurrent write); Phase 5 should cover it once the real implementation exists.
  - During the phase, sqlc and golangci-lint were run by hand in Docker. `make` is in fact installed (GnuWin32), and `make test lint` plus the `make gen` drift check passed at close.
- _Follow-ups:_ see §9:
  - real expected income and `upcomingRecurring` (Phase 5)
  - `allocatedToGoals` (Phase 6)
  - demo volume cap (Phase 11)

---

### Phase 5 — Recurring transactions + scheduler (FR-06, FR-15 recurring income)
**Goal:** reliable, idempotent automatic posting of recurring expenses and incomes.

**Tasks**
- [x] `domain/recurrence`: `NextOccurrence(rule, after)` and `OccurrencesBetween(rule, from, to)`, covering daily/weekly/monthly/yearly, interval, day-of-month clamping, end date and pause. Exhaustive table tests.
- [x] Recurring CRUD + pause/resume + `GET /recurring/upcoming?days=30`.
- [x] `jobs/recurring`: daily ticker at 00:05 `APP_TIMEZONE` plus catch-up on startup. Each rule is posted in its own DB transaction, and conflicts on `(rule_id, occurrence_date)` are skipped.
- [x] `POST /internal/jobs/recurring:run`, protected by the `JOB_SECRET` header.
- [x] Connect expected recurring income into the income bar (replace the Phase 4 stub).
- [x] Integration tests: running the job twice posts once; a 3-day downtime catch-up posts 3 daily occurrences; a rule set for the 31st posts on Feb 28.

**Acceptance criteria**
- Netflix €13.99 monthly on the 15th from Bank 1 / Subscriptions posts exactly once per month and appears in `upcoming`.
- Editing the rule's amount changes future posts only.

**🤖 Claude Code**
- **Model / effort:** Opus 5.5 (`/model opus`) · `/effort high` — scheduler correctness, idempotency
- **Mode:** Plan mode
- **Skills & commands:** `/start-phase`, `/tests-first recurrence`, `/tests-first scheduler`, `/finish-phase`
- **Subagents:** `test-writer` for `NextOccurrence` / `OccurrencesBetween` and the catch-up scenarios
- **MCP:** None
- **Kickoff prompt:**
  ```
  /start-phase. ultrathink about the scheduler: idempotency, catch-up after downtime, day-31 clamping, and what happens when a rule is edited or paused between runs.
  ```
- **Before closing:** `/code-review` focused on concurrency and idempotency of the job.

**Session log**
- _Date:_ 2026-12-14
- _Done:_
  - `domain/recurrence`: `NextOccurrence` / `OccurrencesBetween` / `Validate`, with table tests that include a chained-NextOccurrence property test.
  - Recurring CRUD, pause/resume, `GET /recurring/upcoming`, and `upcomingRecurring` on `/dashboard` (next 7 days).
  - A single poster in `service/recurring.go`, used by create/edit/resume, the 00:05 ticker with startup catch-up (`jobs/recurring.go`) and `POST /internal/jobs/recurring:run`.
  - The job endpoint uses `X-Job-Secret` (`JOB_SECRET`, at least 32 bytes; unset disables it) instead of a bearer token.
  - `service.RecurringIncome` replaces the Phase 4 stub for expected income.
  - 38 integration tests (`internal/app/recurring_test.go`) cover: idempotent reruns, 5 concurrent runs, 3-day catch-up, day-31 clamping, the Netflix acceptance case, amount edits, pause/resume, holding on an archived source or category, backfill and job auth.
- _Decisions:_ owner answers at plan time: interval counts from the first occurrence; past start dates are backfilled (at most 366 days); resume skips the paused period; archived source or category holds the rule. See ADR-0007 and §8.
- _Deviations:_
  - Concurrent runs block on the rule lock (`FOR NO KEY UPDATE`) instead of `SKIP LOCKED`, so an edit in progress delays a run instead of making it miss a day.
  - `nextRunDate` is kept on the schedule without the end date; the end date only limits posting.
  - `spec-reviewer` found that a schedule edit dropped a held rule's due occurrences. Fixed: they stay due (ac073f4).
  - The test-writer got 3 expectations wrong (two daily interval-3 dates, one upcoming window that included the user's own rule); they were corrected in the feat commits.
  - `.env.example` could not get `JOB_SECRET` because the `Read(./.env*)` deny rule also blocks it.
  - Fixes from `/code-review`, run by the owner after the phase closed (d9f2614 tests, d7fcaba fix):
    - `interval` capped at 1000 in the domain and `openapi.yaml`; oversized values used to wrap in `int32` or overflow PostgreSQL dates.
    - Extending an ended rule restarts it from today instead of back-posting the missed months.
    - A schedule edit no longer skips today's occurrence when the old schedule had nothing due today.
    - Update and Resume read the clock once; the unscoped due-rule query is recorded as an exception; comments that only restated the code were removed.
    - One of the new tests was wrong at first: its rule started after the date under test. It was corrected in the fix commit.
- _Follow-ups:_ see §9: `JOB_SECRET` in `.env.example`, the dashboard snapshot race test and a RunDue error-isolation test, plus the cron workflow in Phase 13.

---

### Phase 6 — Savings goals (FR-05, FR-24)
**Goal:** goals as virtual envelopes with progress tracking.

**Tasks**
- [x] Goals CRUD + archive. Contributions add/delete (negative = withdrawal). Total allocated to a goal can never go below 0.
- [x] Goal response: `savedCents`, `targetCents`, `percent`, `remainingCents`, and if a deadline is set, `requiredPerMonthCents` to reach it on time.
- [x] Dashboard: `allocatedToGoals` and `freeMoney = netWorth − allocated` (can be negative → flagged as a warning).
- [x] Tests: progress maths, required-per-month calculation, the withdrawal guard.

**Acceptance criteria**
- Goal "Japan move", €5,000 by 2027-04-01. Contributing €1,000 → 20%, and `requiredPerMonth` is computed from the remaining months.

**🤖 Claude Code**
- **Model / effort:** Sonnet 5.5 (`/model sonnet`) · `/effort medium`
- **Mode:** Plan mode → default
- **Skills & commands:** `/start-phase`, `/tests-first goals`, `/finish-phase`
- **Subagents:** `spec-reviewer` at the end
- **MCP:** None
- **Kickoff prompt:**
  ```
  /start-phase. Small phase: goals CRUD, contributions with the withdrawal guard, required-per-month maths, and the allocated/free numbers on the dashboard.
  ```
- **Before closing:** `/code-review`.

**Session log**
- _Date:_ 2026-12-14
- _Done:_
  - `domain/goal`: `Percent`, `Remaining`, `RequiredPerMonth` and the withdrawal guard (100% coverage).
  - Goals CRUD with archive through `PATCH archived`, contributions add/delete (negative = withdrawal), and `GET /goals/{id}` with its contributions. The goal row is locked `FOR UPDATE` so concurrent withdrawals can't both pass the guard.
  - `allocatedToGoals` and `freeMoney` on `/dashboard`, read in the dashboard snapshot.
  - 26 integration tests (`internal/app/goals_test.go`): the Japan move case, the guard, archived goals, validation, isolation, 401 sweep, concurrent withdrawals and negative free money. Go overall 91.7%.
- _Decisions:_ owner answers at plan time: calendar months inclusive of the current one for `requiredPerMonth`; archived goals still count as allocated; contributions aren't limited by free money. See ADR-0008 and §8.
- _Deviations:_
  - The dashboard fields are `allocatedToGoals` and `freeMoney` (the contract's names), not `allocatedCents` / `freeCents` as the task text first said; the task text is corrected.
  - Negative free money has no separate flag: the sign of `freeMoney` is the warning.
  - The goal handlers were removed from `unimplemented.go`, which was then empty and deleted.
  - The integration tests passed on the first implementation run.
  - `spec-reviewer` found no functional gaps. These API-level cases are covered only in the domain tests: ceil rounding, funded or past-deadline `requiredPerMonth`, unarchive then contribute, and re-archive keeping `archivedAt`.
  - Fixes from `/code-review` (a `test:` commit, then a `fix:` commit): contribution dates and goal deadlines outside years 1–9999 return 400; a goal's saved total is capped at 10^15 cents (409), so per-goal sums can't overflow; `GET /goals/{id}` reads the goal and its contributions in one repeatable-read snapshot (no test: it needs a concurrent write); comments that only restated the code were removed.
- _Follow-ups:_ the API-level tests listed above, if wanted.

---

### Phase 7 — Web app: foundation & CRUD screens
**Goal:** a usable web app for sources, transactions, categories and budgets.

**Tasks**
- [x] Scaffold `apps/web` (Vite, TS strict, Tailwind, shadcn/ui, TanStack Router + Query).
- [x] `packages/shared`: money formatter (`pt-PT` locale, €), date helpers, zod form schemas, **TanStack Query hooks for every resource** (shared with mobile later).
- [x] Auth: login page, refresh-on-401 interceptor, protected routes, logout.
- [x] App shell: sidebar (Dashboard, Transactions, Sources, Budgets, Recurring, Goals, Categories), responsive layout, dark mode.
- [x] Sources page: cards with balances, create/edit dialog, archive, "reconcile balance" dialog.
- [x] Transactions page: filter bar, infinite list grouped by day, add/edit drawer (expense/income/transfer tabs), delete with undo toast.
- [x] Categories page and Budget page (set the month budget, show the derived week and day values).
- [x] Vitest tests for shared hooks and formatters. MSW-backed component tests for the forms.

**Acceptance criteria**
- Every CRUD flow works against the local API. Forms validate on the client with zod.
- `pnpm turbo lint typecheck test` passes.

**🤖 Claude Code**
- **Model / effort:** Sonnet 5.5 (`/model sonnet`) · `/effort medium`
- **Mode:** Plan mode → default
- **Skills & commands:** `/start-phase`, the **frontend-design** skill/plugin if you have it installed (for the visual direction), `/finish-phase`
- **Subagents:** `ui-reviewer` at the end (screens at 1280 px and 390 px)
- **MCP:** Context7 (TanStack Router/Query, shadcn/ui, Tailwind) · Playwright (check pages yourself while building)
- **Kickoff prompt:**
  ```
  /start-phase. Set up the web app and packages/shared first (hooks shared with mobile later). Before building screens, propose a short visual direction: palette, type, spacing, dark mode.
  ```
- **Before closing:** Ask `ui-reviewer` to screenshot every page and list issues, then fix them before `/finish-phase`.

**Session log**
- _Date:_ 2026-12-14
- _Done:_
  - `apps/web`: Vite, strict TS, Tailwind v4, shadcn-style components, TanStack Router (file routes, committed `routeTree.gen.ts`) and Query. Dev proxy to the Go API.
  - `packages/shared`: `pt-PT` money formatter and cents parser, date helpers (Lisbon today, ISO week keys, month maths), zod form schemas, and hooks for sources, categories, transactions and transfers, budgets and summaries.
  - Auth: login page, in-memory access token, single-flight refresh-on-401 with one retry, protected routes, logout, session expiry back to `/login` with the current page.
  - Shell: sidebar and mobile menu, dark mode toggle.
  - Pages: Sources (cards, create/edit, archive/restore, delete, reconcile with difference preview), Transactions (filters, debounced search, grouped by day, load more on scroll, expense/income/transfer drawer, delete with Undo), Categories, Budgets (month navigation, derived day and week budgets from the summary endpoints).
  - Tests: shared 92, web 36 (session, login, source, adjust, category, budget, transaction forms, transactions and sources pages). `pnpm turbo lint typecheck test`, `make test lint` and the `make gen` drift check pass.
- _Decisions:_ ADR-0009 and two Decisions log entries (dev proxy; cents parsing).
- _Deviations:_
  - **Only partly verified in a browser.** After the phase closed the owner confirmed the app loads and works in their browser; the screenshot review below is still pending. The Chrome extension was not connected and the `ui-reviewer` subagent had no browser tools, so the 1280 px and 390 px review, dark-mode contrast, console errors and "numbers match the API" were not checked. Against the real API only login through the proxy was exercised. All CRUD flows are covered by MSW tests only. Do this check before relying on the screens.
  - Hooks exist only for this phase's resources (and summaries for the budget page); recurring, goals and dashboard hooks come in Phase 8.
  - Dashboard, Recurring and Goals are placeholder routes.
  - Adjustments are read-only in the transaction list.
  - Transactions load more on scroll (IntersectionObserver) with a "Load more" button as the fallback.
  - The failing-test commit for the web app was made after the shared package and web scaffold; the redirect, restore and scroll fixes after `spec-reviewer` have no dedicated failing test (the scroll fetch is not testable in jsdom).
  - `make gen` needs `MSYS_NO_PATHCONV=1` under Git Bash for its Docker step.
  - `/code-review` after the phase closed found, and this fixed with tests first: an open redirect through a backslash in the post-login `redirect` (now `lib/redirect.ts`); a network error or 5xx during refresh signing the owner out (only a 401/403 from `/auth/refresh` expires the session now); editing a transaction on an archived source showing no source; amounts above 10^15 cents passing the client check (limit is now 13 integer digits); sign-out failing silently offline; a "€0,00 net worth" flash while sources load.
  - Not changed from that review: Undo still re-creates the transaction and fails if its category or source was archived since (ADR-0009); the budget form is reset by `values` only when the base amount changes.
- _Follow-ups:_ see §9 (browser review, cross-tab refresh, hooks tests for the remaining mutations, theme and shell tests).

---

### Phase 8 — Web app: dashboard, reports & charts
**Goal:** the visual core, including the income bar and the day/week/month views.

**Tasks**
- [x] Load the `dataviz` guidance and choose a palette (category colours come from the category entities).
- [x] Dashboard:
  - **Income bar**: a horizontal bar with segments received (solid) + expected (hatched); the fill shows spent; labels for spent / capacity / remaining; colour by status (FR-23).
  - Safe-to-spend today tile, net worth tile, allocated/free tile.
  - Month budget progress, upcoming recurring (next 7 days), recent transactions.
- [x] Reports page with a **Day / Week / Month** switcher and prev/next navigation:
  - totals, budget vs spent, category breakdown (bar or donut + table), daily spend series (bar chart with a budget line).
- [x] Recurring page (list, create/edit, pause/resume, upcoming).
- [x] Goals page (progress cards, contribute/withdraw dialog).
- [x] **Playwright E2E**: log in → add source → add expense → dashboard bar updates → set budget → reports show correct totals.

**Acceptance criteria**
- The dashboard matches the API numbers exactly (E2E asserts the values).
- Lighthouse: accessibility ≥ 95, performance ≥ 90 on the dashboard.

**🤖 Claude Code**
- **Model / effort:** Opus 5.5 (`/model opus`) · `/effort medium`
- **Mode:** Plan mode
- **Skills & commands:** `/start-phase`, `/finish-phase`
- **Subagents:** `ui-reviewer` (check the income bar, charts, and that the numbers match the API) · `spec-reviewer`
- **MCP:** Playwright (E2E authoring and visual checks) · Context7 (Recharts)
- **Kickoff prompt:**
  ```
  /start-phase. The income bar (received + expected segments, spent fill, status colours) is the centrepiece. Design it first, then the Day/Week/Month reports. Write the Playwright E2E from the acceptance criteria.
  ```
- **Before closing:** `/code-review` + a Lighthouse run.

**Session log**
- _Date:_ 2026-12-15
- _Done:_
  - `packages/shared`:
    - Hooks for dashboard, recurring (list, upcoming, create, update, delete, pause, resume) and goals (list, detail, create, update, delete, contribution add and delete). Recurring changes refresh the money queries; goal changes refresh the dashboard.
    - Period helpers (`weekStart`, `periodKeyOf`, `shiftPeriod`, `periodLabel`).
    - zod schemas for recurring rules, goals and contributions.
  - Palette from the `dataviz` reference, validated for light and dark, as `--chart-*` and `--status-*` tokens.
  - Income bar:
    - Received is solid and expected is hatched; spent is an inner bar in the status colour.
    - When spending passes capacity, a marker shows where the capacity ends (no marker when there is no income).
    - Text labels for spent, capacity and remaining, a status icon with a label, a legend and a full `aria-label`.
    - Geometry is a pure, tested function.
  - Dashboard: the income bar, tiles for safe-to-spend, net worth and free money (allocated beneath), month budget meter, upcoming recurring (7 days) and recent transactions.
  - Reports (new sidebar item):
    - Day/Week/Month switcher with prev/next and a "this period" button; the period is in the URL.
    - Totals, budget vs spent, a category table with bars, and a lazy-loaded Recharts daily chart with a budget line and a table view.
  - Recurring page: list with schedule text, paused and ended badges, a create/edit dialog with fields by frequency, pause/resume, delete with confirmation, and the next 30 days.
  - Goals page: progress cards with deadline and monthly amount needed, allocated/free summary, show archived, create/edit, archive/restore, delete, and an add/withdraw dialog (withdrawals capped at the saved amount; archived goals allow withdrawals only).
  - Playwright E2E (`make e2e`) against Postgres, the Go API and Vite, on a fresh `kakeibo_e2e` database. It logs in, adds a source and an expense (bar goes from 0 to the expense), sets a budget, and checks the dashboard and reports against the API response and independently computed values (§4.3 safe-to-spend).
  - Tests: shared 118, web 117 (116 at completion, plus one from the review), E2E 1. `make test lint`, `pnpm turbo typecheck`, the web build and the `make gen` drift check pass.
  - Lighthouse on the dashboard (production build, signed in, seeded data): mobile performance 94, accessibility 98; desktop 100 and 98. The heading-order finding was fixed (`CardTitle` is now `h2`).
  - Browser review: 1280 px in Chrome and 390 px in light and dark with Playwright. No horizontal overflow; the only console error is the expected 401 from the silent refresh on `/login`. This review found, and fixed tests first: the recurring edit dialog losing its category when categories loaded after the form, and goal and recurring rows wrapping badly at 390 px.
  - `/code-review` after the complete-phase commit found six issues, all fixed tests first where code changed: the received segment could vanish when spending dwarfed income (now received and expected keep 1% each); the E2E API ran under `go run`, whose child could outlive it and hold port 8081 (now a built binary); and four doc fixes (ADR-0010 marker wording and E2E path, this log's wording, the spec-reviewer record).
  - `spec-reviewer` (run after the review): every task and acceptance criterion is met. Its findings are test gaps, recorded in §9.
- _Decisions:_ ADR-0010 and three Decisions log entries (palette and category colours, reports in the URL, E2E environment).
- _Deviations:_
  - The seeded category colours fail the dataviz colour-blindness check; they are left as they are (user data, Phase 3 seed), and every category colour sits next to its name.
  - Category breakdown is bars plus a table, not a donut.
  - Reports was added to the sidebar; the Phase 7 list did not have it.
  - The `ui-reviewer` subagent was not used: it has no browser tools in this setup. The browser review was done with Claude in Chrome and a Playwright screenshot script instead. The Chrome window would not resize to 390 px, so the 390 px views come from Playwright.
  - Lighthouse was run once by hand from a scratch script; it is not in the repo or CI.
  - Docker Desktop must be running for `make e2e`.
  - The Day view of Reports has no daily series (one bar would add nothing); Week and Month have it.
  - `spec-reviewer` ran only after the complete-phase commit, together with `/code-review`.
- _Follow-ups:_ see §9 (Lighthouse in CI, broader E2E, chart render check, remaining page tests).

---

### Phase 9 — Mobile app: foundation & quick-add
**Goal:** a native app with auth and the fastest possible expense entry.

**Tasks**
- [x] Scaffold `apps/mobile` (Expo Router, TS strict, NativeWind), and reuse `packages/shared` hooks and `packages/api-client`.
- [x] Auth with tokens in Expo SecureStore, plus a refresh interceptor.
- [x] Tab layout: Home, Transactions, Add (centre button), Budgets, More.
- [x] **Quick-add expense** screen: numeric keypad first, category chips (most-used first), source defaults to the last used one, date defaults to today, optional note. The aim is ≤ 3 taps plus the amount.
- [x] Transactions list (grouped by day, pull-to-refresh, swipe to delete or edit).
- [x] Jest + RNTL tests for the quick-add form logic.

**Acceptance criteria**
- Runs in Expo Go and an Android emulator against the local API (configurable API URL).
- An expense added on mobile appears on web after refresh.

**🤖 Claude Code**
- **Model / effort:** Opus 5.5 (`/model opus`) · `/effort medium`
- **Mode:** Plan mode
- **Skills & commands:** `/start-phase`, `/tests-first quick-add`, `/finish-phase`
- **Subagents:** `spec-reviewer` at the end
- **MCP:** Context7 (Expo Router, Expo SecureStore, NativeWind: Expo changes fast, so always check current docs)
- **Kickoff prompt:**
  ```
  /start-phase. Scaffold the Expo app reusing packages/shared and packages/api-client. Optimise quick-add for speed: keypad first, most-used category chips, last-used source.
  ```
- **Before closing:** Test on a real device via Expo Go before `/finish-phase`.

**Session log**
- _Date:_ 2026-12-16
- _Done:_ Expo SDK 58 app in `apps/mobile` (Expo Router, NativeWind, TS strict, jest-expo + RNTL). `createSession` and `AuthProvider` moved to `packages/shared` with a `client` kind and a `TokenStore`; mobile keeps the refresh token in SecureStore and the access token in memory. Login, a signed-in route guard over every screen but Login, and an offline screen with Retry when a stored session can't reach the API. Tabs Home (safe-to-spend, month spent, net worth), Transactions, a centre Add button, Budgets (read-only month status) and More (account, API URL, logout). Quick-add: keypad first, category chips ranked by use in the last 90 days, last-used active source, today in Europe/Lisbon, ‹ › day stepper, optional note; a new expense is the amount plus two taps (chip, Save), and Save ignores a second tap in flight. The same form edits an expense. Transactions list grouped by day with pull-to-refresh, infinite scroll, swipe (and accessibility actions) to edit or delete, and an 8-second Undo. 71 mobile tests, 136 shared; `make test lint` green; `make gen` shows no drift; `expo export --platform android` bundles and expo-doctor passes 20/20.
- _Verification:_ against a fresh API, a curl run of the mobile flow showed the refresh token in the body, rotation, a 401 on reusing the old token, and an expense created with the mobile token listed for a web login. **Not run on a device or emulator in this session** (no Android SDK on the machine); the owner chose to close the phase with that check as a follow-up.
- _Decisions:_ see §8 rows dated 2026-12-16 and ADR-0011: shared session with a token store; ranking and default source from recent expenses on the device; React pinned to 19.3.0 workspace-wide (`pnpm.overrides`); offline start-up shows Retry instead of Login.
- _Deviations:_ Edit on mobile covers expenses only; incomes, transfers and adjustments can be deleted (editing them is Phase 10). Undo re-creates the transaction with a new id, as on web (ADR-0009); adjustments can't be restored. Jest renders the swipe wrapper inert (Reanimated 4 / Gesture Handler 3 need native runtimes), so the gesture is checked on device only. Typed routes are off. `make gen` needs `MSYS_NO_PATHCONV=1` under Git Bash on Windows (the sqlc `docker run -w /src` path gets rewritten).
- _Follow-ups:_ added to §9 (device check, review minors, missing tests).

---

### Phase 10 — Mobile app: feature parity
**Goal:** the mobile app covers every core feature.

**Tasks**
- [x] Home: animated **income bar** (reanimated), safe-to-spend, net worth.
- [x] Day/Week/Month reports with a swipeable period and a category breakdown chart.
- [x] Sources (list, balances, transfer, reconcile), Recurring (list, add/edit, pause), Goals (progress, contribute), Budget (set month budget, see derived values), Categories.
- [x] Haptics on save, and an optimistic update on quick-add.
- [x] EAS config (`eas.json`): development and preview (APK) profiles.
- [ ] Optional: Maestro flow for quick-add → home bar updates.

**Acceptance criteria**
- Every FR in §3.1 and §3.2 can be done from mobile.
- An installable preview APK is built via EAS.

**🤖 Claude Code**
- **Model / effort:** Sonnet 5.5 (`/model sonnet`) · `/effort medium`
- **Mode:** Plan mode → default
- **Skills & commands:** `/start-phase`, `/finish-phase`
- **Subagents:** `spec-reviewer` checking that every FR is reachable from mobile
- **MCP:** Context7 (reanimated, chart library, EAS)
- **Kickoff prompt:**
  ```
  /start-phase. Build screen by screen, committing after each. Start with the animated income bar on Home.
  ```
- **Before closing:** Optional speed-up: independent screens can be built in parallel worktrees (`claude -w mobile-goals`, `claude -w mobile-recurring`), then merged. Only if you're comfortable reviewing several branches.

**Session log**
- _Date:_ 2026-12-16
- _Done:_
  - Home: animated income bar (reanimated) with received, expected and spent segments, safe-to-spend, net worth with allocated and free money. The bar geometry and the recurring schedule text moved from web to `@kakeibo/shared`.
  - Reports tab replaces Budgets: Day/Week/Month, previous/next buttons plus a horizontal swipe, totals, budget status and a category breakdown.
  - More menu: Sources (list, create, edit, transfer with note, reconcile, archive, show and restore archived), Budget (base, extra, effective, per-day and per-week, set the month budget), Recurring (list, add, edit, pause and resume, delete), Goals (progress, create, edit, contribute and withdraw with note, archive, delete), Categories (list, create, rename, colour, archive).
  - Adding an income (regular or extra, add-to-budget toggle) and editing incomes and transfers. Adjustments stay read-only.
  - Transaction search and filters (text, category, source, dates, amount range).
  - Quick-add is optimistic: it leaves the form at once, updates the dashboard cache, and rolls back with an alert if the API rejects it. Haptics on every save.
  - `eas.json` with development and preview (APK) profiles, and a README section on building.
  - Mobile Jest went from 77 to 156 tests. Shared 148, web 96, all green; lint, typecheck, web build and an Android bundle export pass.
- _Decisions:_ ADR-0012 (chart, swipe, form and optimistic-update choices). The Decisions log gained three entries.
- _Deviations:_
  - Tests-first held for every screen except the haptic helper and `parseForm` unit tests, which were added after the code.
  - Worked directly on `main` (the project's phases commit there).
  - No chart library: the category chart is a stacked bar plus a table (no native Skia dependency, keeps Expo Go working).
  - The spec-reviewer found FR-19, source and goal editing, archived-source restore and missing notes after the screens were done. They were fixed in a second pass. Still partial: category unarchive and icon choice (FR-22), see §9.
  - The preview APK was not built and the optional Maestro flow was skipped (no Expo login in this session), so that acceptance criterion is open.
  - The device check on Expo Go or an emulator was not done.
- _Follow-ups:_ see §9 (APK build, device check, category unarchive, icon choice, confirmations, exact week budget).

---

### Phase 11 — Demo mode & seed data (FR-10)
**Goal:** a safe public demo with realistic fake data.

**Tasks**
- [x] `server/cmd/seed`: a deterministic fake-data generator (seeded RNG) producing about 6 months of history. Sources: "Main Bank", "Savings Bank", "Card Marketplace", "Coaching Platform". Realistic expenses per category, salary recurring on the 25th, subscriptions, a few extra incomes, 2 goals.
- [x] When `DEMO_MODE=true`:
  - the login page shows a **"Try the demo"** button (logs in a demo user with no password field)
  - a banner says "Demo — data resets daily at 00:05 Lisbon time" (00:05 per the Decisions log)
  - the reset job truncates and reseeds nightly; dates shift so the data always ends "today"
  - write operations are allowed (so visitors can play) but rate-limited
  - the owner-bootstrap env vars are ignored
- [x] The web and mobile apps read `demoMode` from `GET /me` or a `GET /config` endpoint.
- [x] Tests: the seed is deterministic, and reset is idempotent.

**Acceptance criteria**
- `DEMO_MODE=true make dev` → a visitor can explore a fully populated dashboard with one click.
- No code path in demo mode can reach the private DB (separate `DATABASE_URL`, asserted at startup).

**🤖 Claude Code**
- **Model / effort:** Sonnet 5.5 (`/model sonnet`) · `/effort medium`
- **Mode:** Plan mode
- **Skills & commands:** `/start-phase`, `/tests-first seed`, `/finish-phase`
- **Subagents:** `spec-reviewer` focused on **data isolation**: no path from demo mode to the private DB
- **MCP:** Playwright (click "Try the demo" and check the dashboard is populated)
- **Kickoff prompt:**
  ```
  /start-phase. The seed must be deterministic and the data must always end on today's date. Show me how demo mode is prevented from ever touching the private database.
  ```
- **Before closing:** `/code-review` asking for a review of the isolation guarantees.

**Session log**
- _Date:_ 2026-12-16
- _Done:_
  - `domain/demo.Generate(seed, today)`: a seeded, pure generator with about 6 months of history ending today (4 sources, six expense categories, salary on the 25th, subscriptions, extra incomes, transfers, 2 goals, budgets). Tests cover determinism, shape, history ending today, consistency, the volume cap and a positive safe-to-spend on every day of 14 months.
  - `service.Demo.Reset`: transactional, idempotent, scoped to the demo user, guarded by the marker. `CheckDemoIsolation` at startup. `Auth.DemoLogin`.
  - Migration `00005` (`demo_marker`), `cmd/seed`, `DEMO_MODE` config (drops the owner bootstrap), nightly reset in the 00:05 job, `DEMO_MODE=true make dev` on a separate `kakeibo_demo` database.
  - API: public `GET /config` and `POST /auth/demo` (404 outside demo mode), per-IP rate limits on demo writes and demo logins.
  - Web and mobile: "Try the demo" button on login, demo banner (web shell, mobile Home), `useConfig`, `demoLogin` in the shared session and auth provider.
  - Checked by hand: seed, startup isolation in both directions on real Postgres, and a browser click-through (Try the demo, populated dashboard, banner).
- _Decisions:_ ADR-0013. Three entries added to the Decisions log (reset at 00:05 Lisbon, marker-row isolation, 60 writes and 10 demo logins per minute per IP).
- _Deviations:_
  - Banner says 00:05 Lisbon time, not 03:00 UTC (owner's decision).
  - The `spec-reviewer` found that the isolation check ran after migrations; it now runs first and tolerates a missing `demo_marker` table (fixed test-first).
  - sqlc's generated `models.go` was stale after migration `00005`; the `finish-phase` drift check caught it and it was regenerated.
  - Config and HTTP tests were committed in the same commit as part of the implementation, not as a separate `test:` commit.
  - `make` is not installed locally, so Makefile targets were run by hand; the new `demo-db` target is untested.
  - `.env.example` was not updated (blocked by the `Read(./.env*)` deny rule): add `DEMO_MODE=false`.
  - The mobile banner shows on Home only, not on every screen.
- _Follow-ups:_ see §9.

---

### Phase 12 — Local use & web UI/UX polish
**Goal:** the owner runs Kakeibo locally every day with their real data, and the web app's UI/UX is improved from that use. No deployment, no mobile work.

**Tasks**
- [x] Local "daily use" setup: `make dev` + `pnpm --filter @kakeibo/web dev` start the private instance on the `kakeibo` database; the owner account comes from `OWNER_EMAIL` / `OWNER_PASSWORD` in the local `.env` (set by the owner; Claude can't read `.env*`). Document the start/stop steps in the README.
- [x] Protect the hand-entered data: a `make backup` target (`pg_dump` of `kakeibo` to a git-ignored `backups/` folder) and a `make restore` target; confirm no `make` target, test or script drops or truncates `kakeibo`.
- [ ] The owner populates the app by hand (sources, categories, budget, transactions, recurring rules, goals). Friction found while doing it is written down as a UI/UX issue list in this phase's Session log. **Moved to §9 at closing (owner's choice): not done in this session.**
- [x] UI/UX review of every web screen (login, dashboard, transactions, sources, categories, budgets, reports, recurring, goals) at 1280 px and 390 px, light and dark: layout, hierarchy, empty states, loading and error states, form ergonomics, keyboard flow, WCAG AA (NFR-07).
- [x] Agree a prioritised list of improvements with the owner, then implement them (tests first for behaviour changes; visual-only changes are checked with screenshots).
- [x] Faster logging on web: keyboard-first add-expense flow (shortcut to open, sensible defaults for source, category and date).

**Acceptance criteria**
- The owner can stop and restart the stack (including `docker compose down` without `-v`) and their data is still there; a backup can be restored into a fresh database.
- Every agreed improvement is implemented, or moved to §9 with a reason.
- `make test lint` green; Lighthouse accessibility ≥ 95 on the dashboard with the owner's local data.

**🤖 Claude Code**
- **Model / effort:** Opus 5.5 (`/model opus`) · `/effort medium`
- **Mode:** Plan mode for the improvement list; default mode while implementing
- **Skills & commands:** `/start-phase`, `/finish-phase`, `ui-ux-pro-max`, `dataviz` (for chart changes)
- **Subagents:** `ui-reviewer` (screenshots at both widths, accessibility, numbers vs API)
- **MCP:** Playwright · Claude in Chrome (review against the owner's local data) · Context7 (web stack)
- **Kickoff prompt:**
  ```
  /start-phase. Local use only: no deploy, no mobile. Set up backup/restore for the local kakeibo DB first, then review every web screen and propose a prioritised UI/UX improvement list before changing anything.
  ```
- **Before closing:** Back up the local DB before running anything that touches the database.

**Session log**
- _Date:_ 2026-12-16
- _Done:_ `make backup`, automatic `pre-migrate-` backup before `make migrate` (last 20 kept), `make restore` into a scratch DB (`kakeibo` only with `FORCE=1`), `make migrate-down` guard for `kakeibo`, `make` loads `.env` (shell variables win), README "Daily local use". Verified by hand: restore round trip matches row counts, data survives `docker compose down` without `-v`, guards refuse.
- _Deviations:_ the Makefile targets have no test harness, so they were checked by hand instead of tests first.
- _UI/UX issues found_ (review on the `kakeibo_demo` seed with Claude in Chrome, 1280 px and a 390 px frame, light and dark; dashboard and Reports numbers match the API; no contrast failures, no horizontal overflow, every control named). Agreed with the owner:
  - [x] P1-1 ~~Reports daily chart has no text alternative~~: not an issue. The chart is `aria-hidden` and the card already has a "Show as table" disclosure with the same daily amounts; the review script missed it. Nothing changed.
  - [x] P1-2 Closing a dialog with Escape leaves focus on `<body>`: return focus to the button that opened it, in every dialog.
  - [x] P2-3 Keyboard-first add: `N` opens the add dialog anywhere, focus on amount, last-used source and category prefilled, Enter saves, an Add button on the dashboard.
  - [x] P2-5 Transaction rows lead with the note (fallback: category), with category and source below, as on the dashboard.
  - [x] P3-6 Each day header in Transactions shows the day's total.
  - [x] P3-7 Source cards keep Edit and Reconcile; Archive and Delete move into a "More" menu.
  - [x] P3-8 "Skip to content" link; dashboard "View all" target at least 24 px.
  - [x] P3-9 ~~Dashboard is wider than the other pages~~: not an issue. Measured at the same scale every page uses the shell's `max-w-5xl`; the review compared screenshots taken at different scales. Nothing changed.
  - Not agreed: P2-4 (collapse the six filters on small screens, visible From/To labels), moved to §9.
- _Done (improvements):_ focus return in the dialog primitive (also from menu items); `N` quick add from any page with amount focus and the last-used source and category per type; an Add transaction button on the dashboard; note-first transaction rows; "Spent X €" per day (expenses only, hidden for a day that may continue on the next page); a More menu with Archive and Delete on source cards; a skip link; a 65×32 px "View all" target. Checked in the browser on the demo seed; `make test lint` green (121 web tests); `make gen` shows no drift.
- _Decisions:_ backups by `pg_dump` in the compose container, an automatic backup before every migration of the real DB, restore into a scratch DB by default, the real DB recognised by its URL path `/kakeibo`; `make` loads `.env` with shell variables winning; quick add owned by the shell; the source default is the last-used one only, not "the only active source" (ADR-0014).
- _Deviations:_
  - The Makefile targets were checked by hand, not tests first. The live `migrate-down` refusal after the last guard fix was not rerun (the safety check blocked a command aimed at the real DB); the guard's input was checked on sample URLs instead.
  - Two review findings were wrong (P1-1, P3-9). A duplicate chart table was committed with failing tests and then reverted (`57329d4`, reverted in `0dbdf7e`/`656ec65`).
  - `make gen` needs `MSYS_NO_PATHCONV=1` when run from Git Bash on Windows; the docker `-w /src` argument is otherwise rewritten.
  - The `ui-reviewer` subagent has no browser tools in this setup; the review was done in the main session with Claude in Chrome.
  - The owner's own data entry and the Lighthouse run with that data did not happen in this session; both are in §9.
- _Follow-ups:_ see §9: real-data entry and the friction list from it, Lighthouse on the dashboard with real data, a Lisbon-midnight test for the drawer's default date, a drawer-level test for focus return after `N` + Escape, `MSYS_NO_PATHCONV` for `make gen` on Windows, and give `ui-reviewer` a browser tool.

---

### Phase 13 — Deployment, IaC & CI/CD
**Status:** ⏸ Deferred (2026-12-16). The owner runs the app locally for now (Phase 12); mobile release builds (`mobile.yml`, EAS APK) are deferred with it.

**Goal:** both instances run in the cloud with automated deploys.

**Tasks**
- [ ] (The Dockerfiles moved to Phase 15 for the home install; here, adapt them for the cloud.) Multi-stage Dockerfile for the API (distroless or alpine), with the web build served as static files by the API or as a separate Fly app (decide via ADR).
- [ ] Terraform in `infra/`: Neon project with `prod` and `demo` databases (and branches), outputs for connection strings. Fly apps via `fly.toml` (`kakeibo-api`, `kakeibo-demo`).
- [ ] GitHub Actions:
  - `ci.yml`: on PR → lint, test (Go with testcontainers, JS), codegen drift, build
  - `deploy.yml`: on push to `main` → deploy the demo; on tag `v*` → deploy private + demo, run migrations first
  - `cron.yml`: daily call to `/internal/jobs/recurring:run` on both instances (fallback), and the demo reset
  - `mobile.yml`: on tag → EAS build preview APK, attached to the GitHub Release
- [ ] Secrets via GitHub Environments and Fly secrets. No secrets in the repo.
- [ ] Private DB backups: rely on Neon point-in-time restore, plus a weekly `pg_dump` artifact (encrypted) as a belt-and-braces backup.
- [ ] Health checks and uptime monitoring (e.g. a free tier of Better Stack or UptimeRobot).

**Acceptance criteria**
- Tagging `v0.1.0` deploys both instances, and the demo URL works publicly.
- Mobile builds point at the correct API URL per profile.

**🤖 Claude Code**
- **Model / effort:** Opus 5.5 (`/model opus`) · `/effort high` — infra and secrets; mistakes are costly
- **Mode:** Plan mode. Keep the `ask` rules for `fly deploy`, `terraform apply` and `git push`, and approve each one yourself
- **Skills & commands:** `/start-phase`, `/finish-phase`
- **Subagents:** `spec-reviewer` checking every workflow against Phase 13 tasks
- **MCP:** GitHub MCP (Actions logs, releases) · Neon MCP (optional, for branches and connection strings) · Context7 (Fly.io, Terraform Neon provider)
- **Kickoff prompt:**
  ```
  /start-phase. Never read or print secrets. Propose the Dockerfile, the Terraform, and each GitHub workflow for review before running anything that deploys or applies.
  ```
- **Before closing:** Tag `v0.1.0` yourself after reviewing the plan output. Don't let Claude tag or push without asking.

**Session log**
- _Date:_ · _Done:_ · _Decisions:_ · _Deviations:_ · _Follow-ups:_

---

### Phase 14 — Portfolio polish
**Status:** ⏸ Deferred (2026-12-16) until Phase 13 provides the live demo and APK links.

**Goal:** the repo impresses a reviewer in under 2 minutes.

**Tasks**
- [ ] (The README with a recorded tour, screenshots and architecture diagram moved to Phase 15; here, add the live demo and APK links.) README: one-line pitch, **live demo link**, APK download link, GIFs (web dashboard, mobile quick-add), feature list, tech-stack badges, **Mermaid architecture diagram**, "How it's built" (API-first, tests-first, ADRs, Claude Code workflow), getting-started, project-structure tree.
- [ ] `docs/architecture.md`: context diagram, container diagram, a sequence diagram for the recurring job, the ER diagram.
- [ ] Review all ADRs for completeness.
- [ ] Coverage reports (Codecov or similar) + badge.
- [ ] Optional: short write-up for the IllusionistArticles site / LinkedIn on "Spec-driven development with Claude Code: building Kakeibo".
- [ ] Optional: a README section in Japanese (概要) for Japanese reviewers.

**Acceptance criteria**
- A fresh clone → `make dev` → working app in under 5 minutes, following the README only.

**🤖 Claude Code**
- **Model / effort:** Sonnet 5.5 (`/model sonnet`) · `/effort low` — you steer every step
- **Mode:** Default mode
- **Skills & commands:** `/start-phase`, `/finish-phase`
- **Subagents:** `docs-checker` (links, commands, paths) · `ui-reviewer` for screenshots
- **MCP:** Playwright (capture screenshots and GIF frames of the demo)
- **Kickoff prompt:**
  ```
  /start-phase. Write the README for a recruiter who has 2 minutes: pitch, live demo link, APK link, GIFs, architecture diagram, how it's built. Then docs/architecture.md with the Mermaid diagrams.
  ```
- **Before closing:** Do a fresh-clone test in a new worktree (`claude -w readme-test`) following only the README.

**Session log**
- _Date:_ · _Done:_ · _Decisions:_ · _Deviations:_ · _Follow-ups:_

---

### Phase 15 — Showcase & easy install
**Status:** ✅ Done (2026-12-28)

**Goal:** friends can see what the app does, and someone who isn't a developer can run a fork of it on their own PC.

**Design:** `docs/superpowers/specs/2026-12-28-showcase-and-easy-install-design.md` · **Plan:** `docs/superpowers/plans/2026-12-28-showcase-and-easy-install.md`

**Tasks**
- [x] Containers: API and web images, `docker-compose.install.yml`, Caddy routing for paths shared by pages and the API.
- [x] Start and stop scripts for Windows and Mac/Linux: first-run setup, a backup before every start.
- [x] `docs/install.md`: install guide for non-developers, with tested restore steps.
- [x] `make tour`: recorded tour (GIF) and screenshots from fake demo data.
- [x] README that shows the app first.
- [x] Final check from a fresh ZIP, and an ADR.

**Acceptance criteria**
- From a downloaded ZIP, with only Docker Desktop, `start` leads to a signed-in app.
- Stopping and starting keeps the data and writes a backup.
- `make tour` regenerates every file in `docs/screenshots/`.
- The README and guide have no broken links, paths or commands.

**Session log**
- _Date:_ 2026-12-28
- _Done:_ API and web images, `docker-compose.install.yml` and Caddy; start and stop scripts for Windows and Mac/Linux with a backup before every start; `docs/install.md`; `make tour` (GIF and eight screenshots); new README; `make test-install`, also in CI. Tried from a fresh ZIP on Windows with the default settings. The script tests also passed in a Linux container.
- _Decisions:_ ADR-0015.
- _Deviations:_ updating uses a new folder instead of extracting over the old one. E2E starts Vite with `--bypass-lock` and its own cache, because Vite's project lock blocked it while `make dev`'s web server ran.
- _Follow-ups:_ §9.

---

### Phase 16 — Named budgets
**Status:** ✅ Done (2026-12-28)

**Goal:** several budgets side by side, each with a name, its own categories and a period of N weeks, a month or a year.

**Design:** `docs/superpowers/specs/2026-12-28-named-budgets-design.md` · **Plan:** `docs/superpowers/plans/2026-12-28-named-budgets.md`

**Tasks**
- [x] Period maths in `domain/budget`.
- [x] Tables, service and `/named-budgets` endpoints.
- [x] Demo data with two named budgets.
- [x] Shared hooks, form schema and period labels.
- [x] Budgets page: list, paging, create, edit, archive, restore and delete.
- [x] E2E and a browser review.
- [x] ADR-0016.

**Acceptance criteria**
- A budget over two categories shows their combined spending.
- A 2-week budget pages correctly across a year end.
- The monthly budget, safe-to-spend, dashboard and reports show the same numbers as before.

**Session log**
- _Date:_ 2026-12-28
- _Done:_ `RecurringPeriod` in `domain/budget`; migration 00006; the `/named-budgets` endpoints; two demo budgets, and a demo reset that clears them; shared hooks, form schema and labels; the Budgets page with paging, create, edit, archive, restore and delete; E2E steps; a browser review at 1280 px and 390 px, light and dark, and by keyboard.
- _Decisions:_ ADR-0016.
- _Deviations:_ `Summaries` now uses a snapshot helper shared with named budgets, with no change in behaviour. A budget is archived before it can be deleted, as in the approved layout.
- _Follow-ups:_ §9.

---

### Phase 17 — CSV import & export
**Status:** ✅ Done

**Goal:** import transactions from any bank's CSV without duplicates, undo an import, and export transactions.

**Design:** `docs/superpowers/specs/2026-12-29-import-trends-forecast-tax-design.md` · **Plan:** `docs/superpowers/plans/2026-12-29-csv-import-export.md`

**Tasks**
- [x] CSV parsing and column detection in `domain/csvimport`.
- [x] Import keys and duplicate matching.
- [x] Tables, service and `/imports` endpoints.
- [x] `GET /transactions/export`.
- [x] Shared hooks and file reading.
- [x] Import page and export button.
- [x] E2E and a browser review.
- [x] ADR-0017.

**Acceptance criteria**
- Importing the same file twice adds nothing the second time.
- Undoing an import restores the balance.
- An exported file can be imported again.
- Importing income with the default settings doesn't change the month's budget.

**Session log**
- 2026-12-29. Built CSV import (column detection, review, possible duplicates, undo) and export, on the web only.
- The whole-branch review found ordinary files that would have been stored wrongly: a changed header, reworded descriptions, re-imported exports, other currencies and stray quotes. All were fixed with regression tests; §4.8 describes the result.
- Deviations: an import never copies "adds to budget" from an earlier transaction, and the two import requests accept 4 MiB, because 5,000 rows can exceed 2 MiB.
- Also fixed: long notes and names widened Transactions, Dashboard and Sources.
- Checked with made-up data in Chromium only. No real bank file has been tried yet.
- Follow-ups are in §9.

---

### Phase 18 — Income stream trends
**Status:** ✅ Done

**Goal:** see each income category per month and whether it is growing.

**Design:** `docs/superpowers/specs/2026-12-29-import-trends-forecast-tax-design.md` (section "Phase 18") · **Plan:** `docs/superpowers/plans/2026-12-29-income-stream-trends.md`

**Tasks**
- [x] Trend maths in `domain/trend`.
- [x] `GET /summary/income-trend`.
- [x] Shared hook.
- [x] Chart and table in the Month view of Reports.
- [x] E2E and a browser review.
- [x] ADR-0018.

**Acceptance criteria**
- The Month view shows each income stream for the 12 months ending at the month shown, with total, monthly average and change.
- The unfinished month never affects the average or the change.
- Archived categories with income appear; another user's income never does.
- Every figure in the chart can also be read as text.

**Session log**
- 2026-12-29. Built `GET /summary/income-trend` and the "Income by stream" section in the Month view of Reports: a stacked chart, a table with total, monthly average and change, and every month as a table. Web only, no migration.
- Decisions (owner): averages use complete months only; the chart has its own colours (§8, ADR-0018).
- The browser review and the final review found layout faults with long names and many streams, repeated axis labels, and no monthly total as text. All were fixed; the long-name fault has a browser test.
- Deviations: an absent change reads "Nothing to compare". The daily spending chart's axis labels changed too, because both charts share the formatter.
- Checked in Chromium with demo and made-up data. `GET /summary/income-trend?months=24` has a p95 of about 16 ms with 10k transactions.
- Follow-ups are in §9.

---

### Phase 19 — Forecast
**Status:** ✅ Done

**Goal:** see committed and projected money for the coming months, always shown apart.

**Design:** `docs/superpowers/specs/2026-12-29-import-trends-forecast-tax-design.md` (section "Phase 19") · **Plan:** `docs/superpowers/plans/2026-12-29-forecast.md`

**Tasks**
- [x] Forecast maths in `domain/forecast`.
- [x] `GET /forecast`.
- [x] Shared hook.
- [x] Forecast page with chart, table and committed items.
- [x] E2E and a browser review.
- [x] ADR-0019.

**Acceptance criteria**
- The page shows the rest of this month and the next 3, 6 or 12 months, with committed and projected figures in separate, labelled columns and lines.
- No entry counts twice: future-dated, posted by a rule, or already entered this month.
- Paused and held rules, transfers, adjustments and other users' data never count.
- Without a complete month there is no projection, and the page says why.
- Every figure in the chart can also be read as text.

**Session log**
- 2026-12-29. Built `GET /forecast` and the Forecast page: end balances, a chart with a solid committed line and a dashed projected one, a table per month, and the committed items of each month on demand. Web only, no migration.
- Decision (owner): the month of the first entry counts in the average only when that entry is dated the 1st (§8, ADR-0019).
- The page offers 3, 6 or 12 months; the API takes 1 to 12.
- The browser review led to centred group headers and a month column that stays visible while the table scrolls. The final review found two missing tests, now added.
- Checked in Chromium with demo data, light and dark, at 1280 and 390 px, plus made-up negative balances and a forecast without projection. `GET /forecast?months=12` has a p95 of about 12 ms with 10k transactions.
- Follow-ups are in §9.

---

### Phase 20 — Tax set-aside
**Status:** ✅ Done

**Goal:** know how much income to keep for tax, and have free money reflect it.

**Design:** `docs/superpowers/specs/2026-12-29-import-trends-forecast-tax-design.md` (section "Phase 20") · **Plan:** `docs/superpowers/plans/2026-12-29-tax-set-aside.md`

**Tasks**
- [x] Reserve maths in `domain/tax`.
- [x] Migration 00008 and the tax fields on categories.
- [x] `GET /tax-reserve`, and the reserve in `GET /dashboard`.
- [x] Demo data.
- [x] Shared hook and form fields.
- [x] Category dialog, dashboard and Goals page.
- [x] E2E and a browser review.
- [x] ADR-0020.

**Acceptance criteria**
- Setting a rate on an income category lowers free money by the reserve, and the dashboard shows how it was worked out.
- Paying tax from a marked category doesn't change free money, up to the amount reserved.
- Safe-to-spend, budgets, named budgets and the forecast are the same with and without rates.
- Without a rate, the dashboard and its API response look as before.
- Another user's data never counts, and every rate and date rule is enforced by the API and the database.
- The page says the reserve is an estimate, not tax advice.

**Session log**
- 2026-12-29. Built tax settings on categories (migration 00008), `GET /tax-reserve`, and the reserve in free money. The dashboard shows it with a breakdown on demand, and the Goals page and category badges show it too. Demo data has two rates. Web only.
- Decisions: the API carries one `tax` object per category. Future entries, archived categories and entries on archived sources count (§8, ADR-0020).
- The browser review found a "-0,00 €" and, on a phone, broken category badges and a page widened by long category names. The final review found that the latency check ran without rates, that a category's income had no upper limit, and that "over-allocated" could blame goals for the reserve. All were fixed with tests.
- Checked in Chromium with demo data, light and dark, at 1280 and 390 px. The review used the throwaway `kakeibo_tour` database instead of `kakeibo_demo`.
- With 10k transactions the p95 is about 5 ms for `GET /tax-reserve` and 20 ms for `GET /dashboard`.
- Follow-ups are in §9.

---

## 7. Backlog phases (optional, after v1)

Each one is a single-session phase. Add it to the tracker when you pick it up.

| ID | Idea | Value |
|----|------|-------|
| B1 | **CSV import** of bank statements (ActivoBank / moey! / Millennium formats), with column mapping, duplicate detection and category rules. Covered by Phase 17, except bank presets and category rules (B4) | Saves typing; strong portfolio feature |
| B2 | **Per-category monthly budgets** (e.g. TCGs ≤ €150) with warnings. Covered by Phase 16 | Controls specific habits |
| B3 | **Push notifications** (Expo): budget at 80%/100%, recurring posted, weekly summary | Engagement |
| B4 | **Auto-categorisation rules** ("note contains 'Continente' → Food") | Faster logging |
| B5 | **Export** CSV/JSON + monthly PDF report. CSV covered by Phase 17 | Data ownership |
| B6 | **i18n**: EN / PT / JA | Japan portfolio angle |
| B7 | **Multi-currency** (JPY for the Osaka move): per-source currency, daily FX rates, base-currency totals | Future-proofing |
| B8 | **Offline queue** on mobile (record expenses with no signal, sync later) | Real-world mobile UX |
| B9 | **Biometric / PIN lock** on the mobile app | Privacy |
| B10 | **Receipt photo** attachment (object storage) | Records |
| B11 | **Home-screen widget** (quick-add / today's safe-to-spend) | Mobile polish |
| B12 | **Net-worth history** chart (daily snapshots) | Long-term view |
| B13 | **Year-in-review** page (top categories, biggest months, TCG spend vs Cardmarket income) | Fun + insight |
| B14 | **AI assistant** (MCP server over the API: "how much did I spend on TCGs this quarter?") | Ties into the agentic portfolio |

---

## 8. Decisions log

| Date | Decision | Reason | ADR |
|------|----------|--------|-----|
| 2026-12-11 | Go API + React (Vite) web + Expo mobile, Postgres | Owner choice: more Go in the portfolio; Expo gives a real native app | ADR-0002 |
| 2026-12-11 | Separate deployments for the private and demo instances | Real data never shares a DB with public users | — |
| 2026-12-11 | Transactions are linked to sources, balances computed | Balances stay accurate | — |
| 2026-12-11 | EUR only in v1 (currency field kept for later) | Simplicity; multi-currency is in backlog B7 | — |
| 2026-12-11 | Only the month budget is set; week and day are derived | One number to maintain | — |
| 2026-12-11 | Hosting: Fly.io + Neon, Terraform + GitHub Actions | ~€0–5/month, IaC for the portfolio | — |
| 2026-12-13 | Adjustments: positive amount + `direction`; UUID keys; system categories seeded by trigger | One sign rule for every sum; IDs can't be guessed; every user gets the §4.6 set | ADR-0003 |
| 2026-12-14 | Access tokens: `golang-jwt/jwt/v5`, HS256 only | De-facto standard; algorithm pinned to block `alg` confusion | ADR-0004 |
| 2026-12-14 | Login rate limit keys on `Fly-Client-IP`, else `RemoteAddr`; `X-Forwarded-For` ignored | Fly.io sets that header; XFF is client-spoofable | ADR-0004 |
| 2026-12-14 | Adjusting or editing an archived source returns 409 | Archived sources are read-only history | ADR-0004 |
| 2026-12-14 | Money amounts bounded at ±10^15 cents; request bodies capped at 64 KiB | Balance sums can't overflow; public endpoints can't be used to exhaust memory | ADR-0004 |
| 2026-12-14 | Creating, editing or deleting a transaction that involves an archived source returns 409 | An archived source's history and balance stay frozen; unarchive to fix them | ADR-0005 |
| 2026-12-14 | Adjustments can be deleted and have their date and note edited through `/transactions/{id}`; other fields are rejected | `TransactionUpdate` can't change the direction; fix an amount by deleting and adjusting again | ADR-0005 |
| 2026-12-14 | Two active categories of the same kind can't share a name (case-insensitive) → 409 | Avoids ambiguous pickers and search results | ADR-0005 |
| 2026-12-14 | System categories can be renamed and recoloured but not archived → 409 | The seeded set stays available; there is no unarchive endpoint | ADR-0005 |
| 2026-12-14 | A custom category created without `sortOrder` goes after the others of its kind but before the seeded "Other" / "Other income" (999) | "Other" stays last in pickers | ADR-0005 |
| 2026-12-14 | Safe-to-spend today = max(0, max(0, effective − spent on the month's other days) ÷ days left including today − spent today), floor division; expenses entered for later in the month count | §4.3 structure over FR-17: the day's allowance is fixed for the day and falls as you spend; bills entered ahead lower it now; never negative | ADR-0006 |
| 2026-12-14 | With no budget (or an empty income bar) `percent` is 0 and `status` is `over` once anything is spent, else `ok` | Spending against nothing shows red instead of a silent 0% | ADR-0006 |
| 2026-12-14 | Putting a budget of 0 sets the month to 0 (`baseSource=set`); later months inherit 0 | One meaning for a stored row; the schema already allows 0 | ADR-0006 |
| 2026-12-14 | A recurring rule's interval counts from its first occurrence on or after `startDate` | "Every 2 months" means from the first real post | ADR-0007 |
| 2026-12-14 | A new rule with a past `startDate` posts its past occurrences at once; `startDate` at most 366 days back | Lets a history be entered in one go; bounds the backfill | ADR-0007 |
| 2026-12-14 | Resuming a paused rule skips the occurrences that fell during the pause | Paused means "don't post", not "post later" | ADR-0007 |
| 2026-12-14 | A rule whose source or category is archived is held: nothing posts and `nextRunDate` stays until both are active; creating or editing onto archived ones → 409 | Matches ADR-0005's frozen archived sources without losing occurrences | ADR-0007 |
| 2026-12-14 | `/internal/jobs/recurring:run` uses `X-Job-Secret` (≥ 32 bytes, unset disables) instead of a bearer token | A cron has no user session; constant-time digest compare | ADR-0007 |
| 2026-12-14 | Recurring `interval` is capped at 1000; extending an ended rule restarts it from today; a schedule edit posts today's new occurrence unless the old schedule already handled today | Found by `/code-review`: int32 overflow, back-posting closed months, a month with no occurrence | ADR-0007 |
| 2026-12-14 | The recurring job's due-rule query is the one query not scoped by `user_id`; every lock and write is | The job runs for all users with no auth context | ADR-0007 |
| 2026-12-14 | Goal `requiredPerMonth` = ceil(remaining ÷ calendar months from this month through the deadline month, min 1); a past deadline gives the full remaining | A monthly saving target that includes the current month | ADR-0008 |
| 2026-12-14 | Archived goals still count as allocated and accept only withdrawals; contributions aren't limited by free money (`freeMoney` may go negative) | Archiving never changes free money; matches FR-24 | ADR-0008 |
| 2026-12-14 | In development the web app is same-origin through a Vite proxy of the API prefixes; requests accepting `text/html` get the SPA | The refresh cookie is `Path=/auth`; no CORS allow-list needed yet | ADR-0009 |
| 2026-12-14 | Amounts are typed as text and parsed to integer cents by string arithmetic; Undo on delete re-creates the transaction | No float rounding; no server-side soft delete needed | ADR-0009 |
| 2026-12-15 | Chart and status colours come from the validated dataviz reference palette; seeded category colours are left as user data and always appear next to the category name | Status and series colours pass the colour-blindness and contrast checks in both themes; category colours belong to the user | ADR-0010 |
| 2026-12-15 | Reports keep their period in the URL (`?period=week&key=2026-W51`); the category breakdown is a bar table, not a donut; Recharts loads only on Reports | Shareable views and back button; readable and screen-reader friendly; dashboard bundle stays small | ADR-0010 |
| 2026-12-15 | E2E runs the real API on port 8081 against a `kakeibo_e2e` database recreated each run, with Vite on 5174 | Deterministic numbers; runs alongside `make dev` | ADR-0010 |
| 2026-12-16 | `createSession` and `AuthProvider` live in `packages/shared`; mobile passes `client: 'mobile'` and a SecureStore token store | One tested refresh path for web and mobile | ADR-0011 |
| 2026-12-16 | Quick-add ranks categories and picks the default source from the last 90 days of expenses on the device; no API change | Uses data the API already serves and works across devices | ADR-0011 |
| 2026-12-16 | React pinned to 19.3.0 across the workspace (`pnpm.overrides`); mobile edit is expense-only in Phase 9 | One React copy for Expo and shared hooks; other types get editing in Phase 10 | ADR-0011 |
| 2026-12-16 | Mobile category chart is a stacked bar plus table, not a chart library | Avoids a native Skia dependency; keeps Expo Go working | ADR-0012 |
| 2026-12-16 | Mobile Budgets tab became Reports; the budget editor moved under More | Reports are used daily, the budget is edited rarely | ADR-0012 |
| 2026-12-16 | Mobile quick-add is optimistic (leaves the form at once, rolls back with an alert on failure); edits still wait for the server | Fast logging without silent data loss on edits | ADR-0012 |
| 2026-12-16 | Mobile start-up with a stored refresh token and an unreachable API shows an offline screen with Retry, not Login | Found by the final review: losing signal shouldn't sign the user out or start a new token family | ADR-0011 |
| 2026-12-16 | Demo reset runs at 00:05 Europe/Lisbon with the recurring scheduler, not 03:00 UTC; the demo banner reads "data resets daily at 00:05 Lisbon time" | One scheduler and one timezone; owner's choice | — |
| 2026-12-16 | Demo isolation is asserted at startup by a marker row in the connected DB: demo mode refuses to start unless the marker exists, and non-demo mode refuses to start if it does | The check is made on the database actually reached, not on a URL string | — |
| 2026-12-16 | In demo mode, write requests (POST/PUT/PATCH/DELETE) are limited to 60 per minute per client IP, and `POST /auth/demo` to 10 per minute | Visitors can play freely; scripted abuse is bounded | — |
| 2026-12-16 | Deployment and the mobile app are deferred. New Phase 12 "Local use & web UI/UX polish" (local only, real data entered by hand, web only); the old Phase 12 (deployment) becomes 13 and the old Phase 13 (portfolio polish) becomes 14, both `⏸ Deferred`. Sessions skip deferred phases. ADRs written before this date that say "Phase 12" mean the deployment phase, now Phase 13 | Owner's choice: use the app and refine its UX before paying for and maintaining cloud infra | — |
| 2026-12-16 | Local backups: `make backup`, an automatic `pre-migrate-` backup before `make migrate` on the real DB (last 20 kept), `make restore` into a scratch DB unless `DB=kakeibo FORCE=1` | The local DB is the only copy of the owner's data until Phase 13; owner's choice to back up before migrate | ADR-0014 |
| 2026-12-16 | Web quick add: `N` opens the new transaction drawer from any page; the amount gets focus; the last-used source and category per type are prefilled while still active | Owner's choice from the Phase 12 review | ADR-0014 |
| 2026-12-16 | Phase 12 closed as Done with the owner's real-data entry and the Lighthouse run on that data moved to §9 | Owner's choice; everything else in the phase met its criteria | — |
| 2026-12-28 | New Phase 15 "Showcase & easy install", done ahead of the deferred Phases 13 and 14: the demo for friends is a recorded tour (nothing hosted), and forks install with Docker and a start script that builds locally | Owner's choice: no hosting to pay for or maintain, and one tool to install for non-developers | ADR-0015 |
| 2026-12-28 | New Phase 16 "Named budgets", ahead of the deferred phases: they sit next to the monthly budget instead of replacing it, count by category, and repeat every N weeks, month or year. Web only | Owner's choice: several budgets with their own periods, without changing safe-to-spend, dashboard or reports | ADR-0016 |
| 2026-12-29 | New Phases 17 to 20 (CSV import and export, income trends, forecast, tax set-aside), ahead of the deferred phases | Owner's choice after comparing with MyCFO: the gaps worth closing in a self-hosted app | — |
| 2026-12-29 | CSV imports use a column mapping remembered per source, flag possible duplicates instead of skipping them, never add income to the budget unasked, and can be undone as a whole | Owner approved the design; works for any bank and keeps the budget and history predictable | ADR-0017 |
| 2026-12-29 | Income trends: the monthly average counts complete months only, and the chart uses its own colours instead of the category colours | Owner's choice: an unfinished month shouldn't lower the average, and similar category colours blur together in a stack | ADR-0018 |
| 2026-12-29 | Forecast: the month of the first entry counts in the average only when that entry is dated the 1st; "first entry" means the first income or expense outside a rule | Owner's choice for the part month: accuracy over an earlier projection. Backfilled rule history would otherwise read as months without spending | ADR-0019 |
| 2026-12-29 | Tax set-aside: a rate per income category lowers free money only; safe-to-spend and budgets don't change. Future entries, archived categories and entries on archived sources count | Owner's choice: streams are taxed differently, and the daily figures stay as they are. The tax is owed wherever the money sits | ADR-0020 |

---

## 9. Follow-ups / open questions

- [ ] Final project name (Kakeibo is a placeholder).
- [ ] Custom domain? (e.g. `kakeibo.<yourdomain>`)
- [ ] Should extra income default `adds_to_budget = true`? (Spec assumes yes.)
- [x] Should the budget inherit the previous month's amount when it isn't set? Yes: Phase 4 implements inheritance, and an explicit 0 is inherited too (ADR-0006).
- [x] Implement `GET /readyz` (DB ping) when the pgx pool is wired in Phase 2.
- [ ] Add more request/response examples to `api/openapi.yaml` as endpoints are implemented.
- [ ] Check that the OpenAPI request-validation middleware (kin-openapi) handles 3.1 schemas (`type: [T, "null"]`) before relying on it in Phase 2.
- [x] Expose `demoMode` via `/me` or `/config` in Phase 11: `GET /config` (ADR-0013).
- [ ] Log a startup warning when the users table is empty and `OWNER_EMAIL` / `OWNER_PASSWORD` are missing (today bootstrap skips silently).
- [ ] If user deletion is ever added: a still-valid access token for a deleted user should get 401, not a 500 from the `users` foreign key.
- [ ] CI coverage gate for NFR-04 (domain/service ≥ 85%, Go overall ≥ 75%) — Phase 13.
- [ ] Web client must serialise `/auth/refresh` calls across tabs; concurrent refreshes trip reuse detection. Phase 7 serialises within one tab only (ADR-0004, ADR-0009).
- [ ] CORS allow-list (NFR-06) if the web app is served from a different origin than the API; Phase 7 uses a same-origin dev proxy, so decide in Phase 13 (ADR-0009).
- [x] Replace the bearer requirement on `/internal/jobs/recurring:run` with the `X-Job-Secret` check (Phase 5).
- [ ] Category unarchive endpoint (`POST /categories/{id}/unarchive`) if archived custom categories need restoring (FR-22).
- [x] Measure `GET /transactions?q=` against NFR-05 in Phase 4; add a `pg_trgm` index on note and category name if it is slow (ADR-0005). Measured p95 ≈ 31 ms with 10k transactions (`KAKEIBO_PERF=1`); no index needed yet.
- [x] Replace `service.NoExpectedIncome` with the recurrence-based expected income and fill `upcomingRecurring` on `/dashboard` (Phase 5).
- [x] Fill `allocatedToGoals` on `/dashboard` from goal contributions (Phase 6, ADR-0008).
- [x] (Phase 11: the seed stays under 1500 transactions and 100 contributions per goal; visitor writes are rate-limited, ADR-0013. A hard per-user cap is still open.) Cap per-user transaction volume on the public demo (Phase 11): enough maximum-size transactions push period and balance sums past `BIGINT`, and those endpoints return 500 for that user (ADR-0006).
- [x] Add `JOB_SECRET` to `.env.example` (blocked for Claude by the `Read(./.env*)` deny rule in Phase 5; added by the owner in 9795061).
- [ ] Test that the dashboard reads expected income in its snapshot (needs a concurrent post; deferred from Phase 4 and 5).
- [ ] Test that one failing rule doesn't stop `RunDue` posting the others (needs fault injection).
- [ ] A user's total across goals (`AllocatedToGoals`) can still pass `BIGINT` with thousands of maximum-size goals; include goals in the Phase 11 demo volume cap (ADR-0008).
- [ ] GitHub Actions cron calling `POST /internal/jobs/recurring:run` with `X-Job-Secret` as the Fly.io sleep fallback (Phase 13, ADR-0007).
- [x] Browser review of the Phase 7 screens (1280 px and 390 px, light and dark, console, numbers vs API): done in Phase 8 with Claude in Chrome and Playwright.
- [ ] Tests for the remaining shared hooks (update/delete transaction, transfers, categories, archive/unarchive, `usePutBudget`, `useSummary`, filter propagation) and for the shell (protected redirect, logout, theme toggle).
- [ ] Production routing for SPA paths that share a prefix with API routes (`/sources`, `/transactions`, …) (Phase 13, ADR-0009).
- [ ] Run Lighthouse on the dashboard in CI (accessibility ≥ 95, performance ≥ 90), signed in with seeded data (Phase 13; Phase 8 ran it by hand, ADR-0010).
- [ ] Broaden the E2E: an income and a recurring income (received and expected segments, status change), and the Day/Week switcher with prev/next on Reports.
- [ ] Check the Recharts daily chart renders bars and the budget line (Playwright screenshot or DOM check; jsdom draws nothing).
- [ ] E2E: assert `income-remaining` and `allocated` on the dashboard, cover the safe-to-spend clamp and "spent on other days" terms (§4.3), and take "today" from the server so a run across Lisbon midnight or a month end does not fail.
- [ ] Web tests for resuming a rule successfully, the "Ended" and "Reached" badges, and opening the create/edit dialogs from the Recurring and Goals pages.
- [ ] (Deferred with mobile, 2026-12-16) Phase 9 device check: run the app in Expo Go and on an Android emulator against `make dev`, sign in, add an expense and see it on web after refresh; check swipe, SecureStore persistence across restarts, the offline screen, and `todayLocal` under Hermes (Phase 9 closed without it, ADR-0011).
- [ ] Mobile: a logout during an in-flight refresh can write a server-revoked token back to SecureStore; a failed SecureStore write after rotation goes unnoticed and later ends in a logout.
- [ ] Mobile: Undo can be double-tapped; Undo is offered when the category or source is archived (restore gets 409); edit mode shows no checked chip for an archived category or source, and an archived source fails on save without saying why up front; no message when Save is impossible (no active sources or expense categories).
- [ ] Mobile: the quick-add form keeps its default date if left open past Lisbon midnight.
- [ ] Mobile tests: pull-to-refresh and `fetchNextPage` on the transactions list, the tab bar (order, centre Add opens `/add`), and the swipe buttons (they also need `role` and accessibility labels).
- [ ] Remove the unused `zod` dependency from `apps/mobile`; note in ADR-0011 that the React override moves with Expo's supported React version.
- [ ] Before an EAS release build: the API URL must be HTTPS (Android blocks cleartext in release builds).
- [ ] (Deferred with mobile, 2026-12-16) Phase 10: build the preview APK (`eas init`, then `eas build -p android --profile preview --env EXPO_PUBLIC_API_URL=...`) and install it; run the optional Maestro flow (quick-add, then Home bar updates); repeat the Phase 9 device check with the new screens.
- [ ] Mobile: category unarchive (needs an API endpoint), icon choice for categories, confirmation before archive and delete (goals, recurring, sources), a reconcile difference preview, and a free-money figure on the Goals screen.
- [ ] Mobile: the Budget screen's week value is 7 times the day value; use `/summary/week` for the exact derived value (§4.3 remainder cents and month boundaries).
- [ ] Mobile tests: the tab bar, the Reports swipe gesture itself (only the helper and buttons are tested), and the animated bar values (reanimated is mocked in Jest).
- [ ] `apps/mobile` keeps `zod` only for a type import in `lib/forms.ts`; it can become a type-only dependency through `@kakeibo/shared`.
- [x] Add `DEMO_MODE=false` to `.env.example` (Phase 12) (blocked for Claude by the `Read(./.env*)` deny rule in Phase 11).
- [ ] Phase 13: run the demo as its own deployment with its own `DATABASE_URL`, seed it once with `cmd/seed`, and route `/config` and `/auth/demo` to the API (ADR-0013); migrate before seeding.
- [ ] Demo limits are in memory per instance; add a per-user transaction count cap if the public demo is abused (ADR-0013).
- [ ] Test the `demo-db` and `dev` Makefile targets (`DEMO_MODE=true make dev`) where `make` is installed.
- [ ] Show the demo banner on every mobile screen, not only Home.
- [ ] Web, small screens: the six Transactions filters fill the first screen at 390 px; collapse them behind a "Filters" button with an active count, and give the date filters visible From/To labels (Phase 12 review; not picked by the owner for Phase 12).
- [ ] Phase 12 carry-over: the owner enters their real data by hand (sources, categories, budget, transactions, recurring rules, goals) and records the friction found as a UI/UX list.
- [ ] Phase 12 carry-over: Lighthouse on the dashboard with the owner's local data (accessibility ≥ 95; run by hand in Chrome DevTools).
- [ ] Web test: the new transaction drawer's default date near Lisbon midnight (fake clock at 23:30 UTC in winter and in summer).
- [ ] Web test: Escape on the drawer opened with `N` returns focus to the element focused before.
- [ ] `make gen` on Windows Git Bash: set `MSYS_NO_PATHCONV=1` for the sqlc `docker run` (its `-w /src` is rewritten to a Windows path).
- [ ] Give the `ui-reviewer` subagent a browser tool (Playwright MCP) or drop it from the toolkit; in Phase 12 it had only Read, Grep and Glob.
- [ ] `cmd/seed` marks an empty, unmarked database as the demo database on first run (operator intent, fails closed afterwards: normal mode refuses to start on it). Consider a `--new-demo-db` flag. The demo database must be migrated before it is seeded (ADR-0013).
- [ ] Demo isolation: the "no other users" check in `Reset` is not serialised against user creation; Reset's test only asserts another user's sources survive (not their transactions, goals, tokens); `cmd/seed` and the demo wiring in `cmd/api/main.go` (reset at start and at 00:05, a failed reset skips catch-up) have no tests.
- [ ] Demo rate limits trust `Fly-Client-IP` (ADR-0004); off Fly or with a reachable origin it can be forged. Keep the demo behind Fly's proxy only.
- [ ] E2E: a Playwright flow for seed, "Try the demo" and a populated dashboard (checked by hand with Claude in Chrome in Phase 11).
- [ ] Phase 15: try the home install on a real Mac, then remove the note in `docs/install.md`.
- [ ] Phase 15: the home install always uses Lisbon time; the web and mobile apps assume it too.
- [ ] There is no way to change or reset the password in the app. Home users can only look it up in `.env.install`.
- [ ] Web: forms show only "The request is invalid." for a server-side field error; add the first field error in `errorMessage` (`components/form.tsx`). It affects every form.
- [ ] Phase 16: named budgets on mobile.
- [ ] Phase 16: a named budget deleted in another tab disappears about 1.4 s after paging it, and keyboard focus is lost.
- [ ] `localToday` is repeated in five services; share it when one of them next changes.
- [ ] Phase 19: forecast on mobile.
- [ ] Phase 20: tax settings and reserve on mobile. Until then its Home figures don't add up once a rate is set, because free money already leaves the reserve out.
- [ ] Phase 18: income trends on mobile.
- [ ] Phase 18: averages read low and changes high in the first year, because months before the first income count as 0. Consider counting from the first transaction, as the forecast will (Phase 19).
- [ ] Phase 17: import and export on mobile.
- [ ] Phase 17: error rows in the import review show only the line and reason; show the row's text (API contract change).
- [ ] Phase 17: at 1024 px long bank descriptions wrap over many lines in the import review, and focus behind its sticky bar has no automated test.
- [ ] Phase 17: files with unsigned amounts (a D/C column, or card statements listing purchases as positive) import purchases as income; add an "amounts are reversed" option.
- [ ] Phase 17: pending or reverted rows and separate fee columns in a CSV file are not recognised.
- [ ] Phase 17: restoring a deleted imported transaction loses its link to the import, so undoing that import leaves it behind.
- [ ] Phase 17: US dates that are all in the first 12 days of a month are read as day-month.
- [ ] Phase 17: an undated line between the header and the first transaction (such as an opening balance) is taken as the header, so a currency column is not recognised and foreign amounts are read as euros.
- [ ] Phase 17: a file with two currency columns refuses foreign purchases even when the chosen amount is in euros.
- [ ] Phase 17: "Past imports" has no retry when its list fails to load.
- [ ] Web, dark mode: native checkboxes and date icons keep their light style; try `color-scheme: dark`.
- [ ] Deleting a source while one of its transactions is being edited, deleted or undone may deadlock (one request gets a 500, no data lost). Reasoned from the lock order, not reproduced.
