# ADR-0012: Mobile feature parity

Status: accepted (2026-12-16)

## Context

Phase 9 shipped login, quick-add and read-only Home and Budgets. Phase 10 makes every core feature reachable from the phone, on the hooks and zod schemas that `@kakeibo/shared` already provides for web.

## Decisions

- **Navigation.** Tabs are Home, Transactions, Add, Reports and More. Budget, Sources, Recurring, Goals and Categories are stack routes opened from More, all behind the signed-in guard.
- **Reports.** Day, Week and Month share one screen. The period moves with Previous and Next buttons and a horizontal swipe (`PanResponder`, threshold in `swipeStep`). The category chart is a stacked bar plus a table, not a chart library: Skia-based libraries need a native build and would break Expo Go.
- **Forms.** One small set of primitives (`components/form.tsx`) and `parseForm` run the shared zod schemas, so web and mobile validate the same way and show the same messages.
- **Shared code.** The income-bar geometry and the recurring schedule text moved from the web app to `@kakeibo/shared` so both clients render the same thing.
- **Optimistic quick-add.** Saving a new expense updates the cached dashboard, leaves the form at once, and rolls back with an alert if the API rejects it. The rollback is chained on `mutateAsync`, because callbacks passed to `mutate` are dropped when the form unmounts. Edits still wait for the server, so errors show in the form.
- **Haptics.** A success pattern on every save through one helper that ignores devices without a haptic engine.
- **EAS.** `eas.json` has `development` (dev client, internal) and `preview` (internal APK). `EXPO_PUBLIC_API_URL` is passed at build time. Release builds need an HTTPS API (Phase 12).

## Consequences

- The optimistic update only adjusts spent, remaining and safe-to-spend; the server value replaces it on the next refetch.
- Reanimated is mocked in Jest, so animation values are not tested.
- Category unarchive and the exact week budget wait for API or follow-up work (§9).
