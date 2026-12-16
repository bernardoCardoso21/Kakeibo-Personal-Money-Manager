# Kakeibo mobile

Expo (SDK 58) app with Expo Router, NativeWind and TanStack Query. It shares the API client and hooks with the web app through `packages/api-client` and `packages/shared`.

## Run against the local API

1. Start the API from the repo root: `make dev` (port 8080).
2. Pick the API URL the device can reach and start Metro:

   | Target                   | API URL                                |
   | ------------------------ | -------------------------------------- |
   | Android emulator         | default, `http://10.0.2.2:8080`        |
   | iOS simulator            | default, `http://localhost:8080`       |
   | Phone with Expo Go (LAN) | `http://<your computer's LAN IP>:8080` |

   ```sh
   cd apps/mobile
   pnpm start                                          # emulator / simulator defaults
   EXPO_PUBLIC_API_URL=http://192.168.1.20:8080 pnpm start   # a phone on the same Wi-Fi
   ```

   On Windows PowerShell: `$env:EXPO_PUBLIC_API_URL='http://192.168.1.20:8080'; pnpm start`.

3. Scan the QR code with Expo Go, or press `a` for the Android emulator. Expo Go must support SDK 58.

The More tab shows which API URL the app is using. The phone needs to reach port 8080 on your computer, so allow it through the firewall if needed.

## Scripts

| Command          | What it does                        |
| ---------------- | ----------------------------------- |
| `pnpm start`     | Start Metro for Expo Go             |
| `pnpm android`   | Start Metro and open the emulator   |
| `pnpm test`      | Jest + React Native Testing Library |
| `pnpm typecheck` | `tsc --noEmit`                      |
| `pnpm lint`      | ESLint                              |

## Building an installable APK (EAS)

`eas.json` has two Android profiles that both produce an `.apk`:

| Profile       | Use                                                   |
| ------------- | ----------------------------------------------------- |
| `development` | Development client; connects to Metro on your machine |
| `preview`     | Standalone APK to install on a phone and test         |

```bash
npm i -g eas-cli
eas login
eas init                       # first time only: links the project and writes the project id into app.json
eas build -p android --profile preview
```

`EXPO_PUBLIC_API_URL` is read at build time. Add it to the profile's `env` block in `eas.json` (the CLI has no `--env` flag), and use an `https://` API: Android release builds block plain `http://`. For testing on your home Wi-Fi, the `preview-lan` profile allows cleartext and points at this computer's LAN address (edit it in `eas.json`; the phone must be on the same network and the firewall must allow port 8080). `eas build` prints a link to download and install the APK.

## Notes

- Refresh tokens are kept in Expo SecureStore; the access token stays in memory. The app signs in as `client: "mobile"`, so the API returns the refresh token in the body instead of a cookie (ADR-0004, ADR-0011).
- React is pinned to one version for the whole workspace (`pnpm.overrides` in the root `package.json`). Keep it at the version Expo's SDK expects (`npx expo install --check`).
