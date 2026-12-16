# ADR-0011: Mobile app foundation and quick-add

- Status: Accepted
- Date: 2026-12-16

## Context

Phase 9 adds the Expo app: sign-in with tokens in SecureStore and a refresh interceptor, five tabs, a quick-add expense screen built for speed (keypad first, most-used category chips, last-used source, today's date), and a transactions list grouped by day with swipe to edit or delete. The web app already had a session with refresh handling, but it was web-only, and the API does not report category usage.

## Decision

- **One session for both clients.** `createSession` and `AuthProvider` moved from `apps/web` to `packages/shared`. `createSession` takes `client: 'web' | 'mobile'` and an optional `TokenStore`. Web is unchanged: cookie refresh token, `client: 'web'`. Mobile signs in as `client: 'mobile'`, stores the refresh token from the response body in Expo SecureStore (`kakeibo.refreshToken`), sends it in the body on refresh and logout, and clears it when the API rejects a refresh or on logout. With no stored token, bootstrap returns null without a request. If a token is stored but the API can't be reached (network error or 5xx), bootstrap throws `SessionUnavailableError` and `AuthProvider` reports `offline` with a `retry()`; the app shows an offline screen and retries when it returns to the foreground, instead of sending a signed-in user to Login. Web never gets `offline` because it has no token store. Any new token pair clears the rejected-refresh flag. The access token stays in memory.
- **Ranking without an API change.** Quick-add reads the last 90 days of expenses (`GET /transactions?type=expense&from&to&limit=200`, first page). Category chips are active expense categories ordered by uses in that list, then `sortOrder`, then name. The default source is the source of the newest expense whose source is still active, else the first active source. The form waits for that list, so chips don't reorder under a finger.
- **Keypad amounts are text.** The keypad edits a string (one comma, two decimals at most, nine integer digits, leading zeros collapsed) and `parseAmountToCents` turns it into integer cents, as on web (ADR-0009).
- **Editing.** The quick-add form also edits an existing expense (`PATCH`, `note: null` clears the note). In Phase 9 only expenses can be edited on mobile; other types can be deleted. Delete has an 8-second Undo that re-creates the transaction with the same rules as web.
- **Routes.** Every screen except Login (tabs, the add modal, the edit screen) sits inside the signed-in `Stack.Protected` group, so a deep link can't open them signed out. The Transactions tab recomputes today when the app returns to the foreground.
- **Accessible rows.** Each transaction row exposes `edit` and `delete` as accessibility actions next to the swipe buttons, so screen-reader users get the same actions.
- **Monorepo setup.** Expo SDK 58 with pnpm's isolated installs. React is pinned to 19.3.0 for the whole workspace with `pnpm.overrides`, so `packages/shared` and the app load one copy (expo-doctor 20/20). `react-native-css-interop` is a direct dependency because NativeWind's JSX runtime import can't reach it otherwise. `EXPO_PUBLIC_API_URL` sets the API URL; without it Android uses `10.0.2.2:8080` (the emulator's host) and other platforms `localhost:8080`.
- **Tests.** Jest (`jest-expo`) and React Native Testing Library, with a fake `fetch` per test instead of MSW. The swipe wrapper (`ReanimatedSwipeable`) is mocked to render its children, because Reanimated 4 and Gesture Handler 3 need native runtimes; the rows are tested through their accessibility actions.

## Consequences

- Web now runs React 19.3.0 instead of 19.3.1.
- Typed routes are off: they need `expo start` to generate types, which CI doesn't run.
- The swipe gesture, SecureStore and the real network are checked on a device or emulator, not in Jest.
- A user with more than 200 expenses in 90 days has chips ranked on the newest 200.
