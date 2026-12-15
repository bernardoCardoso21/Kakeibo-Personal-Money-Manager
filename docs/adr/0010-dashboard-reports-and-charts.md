# ADR-0010: Dashboard, reports and charts

- Status: Accepted
- Date: 2026-12-15

## Context

Phase 8 adds the visual core of the web app: the income bar, the dashboard, a Day/Week/Month reports page, and the recurring and goals screens. The spec asks for a palette chosen with the `dataviz` guidance, says category colours come from the category entities, and sets Lighthouse targets (accessibility ≥ 95, performance ≥ 90) and an E2E test that compares the dashboard with the API.

## Decision

- **Palette.** Chart, income and status colours come from the dataviz reference palette, with separate values for the light and dark surfaces, as CSS tokens in `apps/web/src/index.css` (`--chart-*`, `--status-*`). Status colours (good, warning, critical) are used only for budget state and always come with an icon and a text label.
- **Category colours stay user data.** The seeded category colours fail the dataviz colour-blindness check (green next to pink, and a grey "Other"). They are not changed, because they belong to the user and to Phase 3's seed. Every use of a category colour sits next to the category's name, so colour never carries identity alone.
- **Income bar.** It is built in HTML/CSS, not with a chart library. The track spans the capacity: received is solid and expected is hatched in the same hue. Spent is a thinner inner bar in the status colour, ringed by the card surface. When spending passes capacity, the bar rescales to the spending and a marker shows where the capacity ends; with no income there is no capacity and no marker. The geometry is a pure, tested function (`incomeBarGeometry`); any non-zero segment is at least 1% wide, so with both received and expected the capacity is at least 2%. The element has a full-sentence `aria-label`, and the legend repeats the values as text.
- **Reports.** The period lives in the URL (`/reports?period=week&key=2026-W51`). Invalid values fall back to the current period. Switching kind anchors on today if the current period contains it, otherwise on the period's start. The category breakdown is a table with horizontal bars, not a donut, for readability and screen readers. The daily series uses Recharts (bars plus a budget line) and is lazy-loaded, so its ~125 kB gzipped chunk loads only on that page. A "Show as table" view holds the same numbers.
- **Navigation.** A Reports item is added to the sidebar (it was not in the Phase 7 list).
- **E2E.** Playwright runs against the real stack: `apps/web/e2e/start-api.mjs` starts Postgres, recreates the `kakeibo_e2e` database, builds the API and runs the binary on port 8081 (not `go run`, whose child can outlive it and keep the port), and Vite runs on 5174, so `make dev` can run alongside. The test reads the `/dashboard` response, checks it against values computed independently (safe-to-spend from the §4.3 formula), and asserts that the UI shows exactly those values.
- **Edit forms with late lists.** The recurring edit dialog waits for its source and category lists before mounting its fields. An uncontrolled `<select>` otherwise drops a value whose option did not exist yet.

## Consequences

- Lighthouse on the dashboard (production build, signed in): mobile performance 94 and accessibility 98; desktop 100 and 98.
- `CardTitle` is now an `h2`, so headings under each page's `h1` don't skip a level.
- Dates in lists are formatted by hand (`Fri, 18 Dec`) because ICU versions disagree on the comma.
- A user who picks low-contrast category colours gets low-contrast dots and bars. The names and amounts stay readable.
