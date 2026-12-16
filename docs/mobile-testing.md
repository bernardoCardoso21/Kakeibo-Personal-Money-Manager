# Mobile app test guide

Everything needed to run the Phase 9 and 10 device check later. Phases 9 and 10 were closed without running the app on a device or emulator (no Android SDK, no Expo login at the time). Automated checks already pass (156 mobile Jest tests, typecheck, lint, Android bundle export); this guide covers what only a device can show.

## 1. Prerequisites

- Docker running (the API needs Postgres).
- `OWNER_EMAIL` and `OWNER_PASSWORD` set in `.env` so the owner user is bootstrapped on first start. Use these to sign in on the phone.
- Dependencies installed: `pnpm install` from the repo root.
- One of:
  - A phone with Expo Go that supports SDK 58, on the same Wi-Fi as the computer (fastest).
  - An Android emulator (needs Android Studio / the Android SDK).
  - An EAS-built APK (section 4).

## 2. Run against the local API

1. From the repo root, start the API: `make dev` (port 8080).
2. Start Metro:

   | Target                   | Command (from `apps/mobile`)                                              |
   | ------------------------ | ------------------------------------------------------------------------- |
   | Android emulator         | `pnpm android` (API URL defaults to `http://10.0.2.2:8080`)               |
   | Phone with Expo Go (LAN) | PowerShell: `$env:EXPO_PUBLIC_API_URL='http://<LAN IP>:8080'; pnpm start` |

3. Scan the QR code with Expo Go, or press `a` for the emulator.
4. Find the LAN IP with `ipconfig` (IPv4 of the Wi-Fi adapter).
5. Allow inbound TCP 8080 in Windows Firewall, or the phone cannot reach the API.
6. Confirm the URL on the More tab, which shows the API URL in use.

Quick reachability check from the phone browser: `http://<LAN IP>:8080/healthz`.

## 3. Test checklist

### Phase 9: foundation and quick-add (the device check left open in ADR-0011)

- [ ] Login with the owner credentials; the Home tab loads.
- [ ] Kill and reopen the app: still signed in (refresh token in SecureStore).
- [ ] Logout from More, then confirm you land on Login and cannot go back.
- [ ] Stop the API, reopen the app with a stored session: the offline screen with Retry appears. Start the API, tap Retry, and it recovers.
- [ ] Quick-add: keypad opens first; category chips are ordered by recent use; source defaults to the last used one; the date is today (Europe/Lisbon). Check the date under Hermes, because `todayLocal` is untested on device.
- [ ] Add an expense with the amount plus two taps (chip, Save). Double-tapping Save creates only one transaction.
- [ ] The expense appears on the web app after refresh (acceptance criterion).
- [ ] Transactions list: grouped by day, pull-to-refresh, infinite scroll.
- [ ] Swipe a row: edit and delete work. Delete shows the 8-second Undo, and Undo restores the row.
- [ ] Tab bar: Home, Transactions, centre Add, Reports, More; the centre button opens quick-add.

### Phase 10: feature parity

- [ ] Home: the animated income bar (received, expected, spent segments) animates; safe-to-spend, net worth, allocated and free money match the web dashboard.
- [ ] Quick-add is optimistic: after Save the form closes at once, Home updates, and a haptic fires. Stop the API and add an expense: the change rolls back with an alert.
- [ ] Reports: Day, Week and Month; previous/next buttons and the horizontal swipe both change the period; totals, budget status and category breakdown match web.
- [ ] Sources: list with balances, create, edit, transfer (with note), reconcile, archive, show and restore archived.
- [ ] Budget: set the month budget; base, extra, effective, per-day and per-week values update.
- [ ] Recurring: list, add, edit, pause and resume, delete. Schedule text reads correctly.
- [ ] Goals: progress, create, edit, contribute and withdraw (with note), archive, delete.
- [ ] Categories: list, create, rename, colour, archive.
- [ ] Income: add a regular and an extra income (add-to-budget toggle), and edit incomes and transfers. Adjustments are read-only.
- [ ] Transaction search and filters: text, category, source, dates, amount range.
- [ ] Dark and light mode; text is readable and the layout holds on a small screen.

### Known gaps (do not report as new bugs)

- Category unarchive and icon choice are not available on mobile (FR-22 partial).
- No confirmation prompt before archive or delete for goals, recurring and sources.
- The Budget screen's week value is 7 times the day value, not the exact `/summary/week` figure.
- Undo is offered even if the category or source was archived in the meantime (restore returns 409).
- The quick-add default date does not refresh if the form stays open past Lisbon midnight.
- Swipe gestures and the reanimated bar are not covered by Jest, so only the device check covers them.

## 4. Build an installable APK (EAS)

Profiles in `apps/mobile/eas.json`:

| Profile       | Use                                                                                     |
| ------------- | --------------------------------------------------------------------------------------- |
| `development` | Development client; connects to Metro                                                   |
| `preview`     | Standalone APK; needs an `https://` API URL (Android release builds block plain `http`) |
| `preview-lan` | Like `preview`, but allows cleartext and points at `http://192.168.1.88:8080`           |

For a quick home Wi-Fi test:

1. Edit `EXPO_PUBLIC_API_URL` in the `preview-lan` profile in `apps/mobile/eas.json` to this computer's current LAN IP (it is `192.168.1.88` now).
2. Run:

   ```sh
   npm i -g eas-cli
   eas login
   cd apps/mobile
   eas init                                  # first time only; writes the project id into app.json
   eas build -p android --profile preview-lan
   ```

3. Open the download link EAS prints on the phone and install the APK (allow installs from unknown sources).
4. Keep `make dev` running and the firewall open on port 8080.

`EXPO_PUBLIC_API_URL` is read at build time, so changing the IP means a new build. The `--env` flag does not exist; set it in the profile's `env` block.

## 5. Open items after the device check

- [ ] Optional Maestro flow: quick-add, then the Home bar updates (Phase 10 task, skipped).
- [ ] Tick the Phase 9 and Phase 10 device-check follow-ups in `docs/KakeiboSPEC.md` §9.
- [ ] Phase 10 acceptance: an installable preview APK built via EAS.

## 6. Troubleshooting

| Symptom                                  | Likely cause and fix                                                                        |
| ---------------------------------------- | ------------------------------------------------------------------------------------------- |
| Login fails or spins on a phone          | Wrong `EXPO_PUBLIC_API_URL`, firewall blocks 8080, or the phone is on a different network   |
| Works in Expo Go, fails in the APK       | The APK used plain `http` without the `preview-lan` profile, or the LAN IP changed          |
| Expo Go says the project is incompatible | Expo Go must support SDK 58; update it or use the emulator / a dev build                    |
| Emulator cannot reach the API            | Use `http://10.0.2.2:8080`, not `localhost`                                                 |
| Stale API URL after changing the env var | Restart Metro with `pnpm start -c`                                                          |
| No owner user to sign in with            | Set `OWNER_EMAIL` and `OWNER_PASSWORD`, then reset the DB (`make db-down`, then `make dev`) |
