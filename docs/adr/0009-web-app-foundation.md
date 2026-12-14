# ADR-0009: Web app foundation

- Status: Accepted
- Date: 2026-12-14

## Context

Phase 7 adds the Vite + React web app and the TanStack Query hooks in `packages/shared` that the mobile app will reuse. The spec leaves open how the browser reaches the API (CORS or same origin), where the access token lives, how a 401 is handled, and how forms are built.

## Decision

- **Same origin in development.** The Vite dev server proxies the API route prefixes (`/auth`, `/sources`, …) to `localhost:8080`, so no CORS allow-list is needed yet. The refresh cookie is scoped to `Path=/auth`, so the proxy forwards the real paths rather than an `/api` prefix. Some SPA routes (`/sources`, `/transactions`, `/budgets`, …) share a prefix with API routes, so a request that accepts `text/html` is served `index.html` instead of being proxied. Phase 12 must apply the same rule where the SPA and API share an origin, or serve the API under its own host and add the CORS allow-list.
- **Tokens.** The access token lives in memory only. On load the app calls `/auth/refresh` (httpOnly cookie) and then `/me`. A request that gets a 401 triggers one refresh, shared by every concurrent request in the tab, and is retried once with the new token. A failed refresh clears the session and sends the owner to `/login` with the current page as `redirect`. Auth endpoints never trigger a refresh. Only same-origin paths are accepted as `redirect`.
- **Shared package.** `packages/shared` holds no DOM or router code: money and date helpers, zod schemas, and hooks that take an `ApiClient` from an `<ApiProvider>`. Hooks throw `ApiError` (RFC 9457 fields) so screens show `detail`. Every money-affecting mutation invalidates sources, transactions, budgets, summaries and the dashboard.
- **Forms.** Amounts are typed as text (`12,50`, `1 234,56`, `12.50`) and parsed to integer cents by string arithmetic, never floats. Form schemas turn them into `…Cents` values; the API body is built with `money()`. Selects are native `<select>` elements, controlled so options that load late still pick up the default.
- **Delete with undo.** Deleting calls the API immediately; Undo re-creates the transaction (new id). Adjustments are not editable or deletable from the list.
- **UI kit.** shadcn-style components over `radix-ui`, Tailwind v4 with CSS variable tokens (teal primary, warm neutrals, light and dark), class-based dark mode set before first paint.

## Consequences

- Cross-tab refresh serialisation is not solved: two tabs refreshing at once can still trip reuse detection (§9).
- The generated `routeTree.gen.ts` is committed so `tsc` and tests run without a build.
- Undo changes the transaction id and `createdAt`.
