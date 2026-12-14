# ADR-0004: Authentication — tokens, refresh rotation, rate limiting and route protection

- Status: Accepted
- Date: 2026-12-14

## Context

NFR-06 asks for argon2id password hashing, short-lived JWT access tokens, rotating refresh tokens, a rate-limited login and no secrets in the repo. The web app keeps the refresh token in an httpOnly cookie, and the mobile app keeps it in Expo SecureStore (§5.1). Phase 2 has to pick the libraries and fix the exact token, cookie and rate-limit rules.

## Decision

### Passwords

- argon2id from `golang.org/x/crypto/argon2`, using the RFC 9106 second recommended option: t=3, m=64 MiB, p=4, a 16-byte salt and a 32-byte key. Hashes are stored as PHC strings (`$argon2id$v=19$m=…,t=…,p=…$salt$key`), and the comparison runs in constant time.
- When the email is unknown, login still verifies the password against a dummy hash. Unknown email and wrong password then take about the same time and return the same 401 body.

### Access tokens

- `golang-jwt/jwt/v5`, HS256 only (`WithValidMethods`), with `exp` required, `sub` set to the user UUID, and a 15-minute TTL.
- `JWT_SECRET` must be at least 32 bytes, or the server refuses to start.
- The parser's clock is injected so tests can control time.

### Refresh tokens

- 32 random bytes, base64url-encoded. Only the SHA-256 hex digest is stored (`refresh_tokens.token_hash`).
- Each token is single-use. A refresh runs in one DB transaction:
  - `SELECT … FOR UPDATE` on the presented token.
  - If it is valid: revoke it and issue a new token in the same `family_id`.
  - If it was already revoked (reuse): revoke the whole family, commit, and return 401.
  - If it has expired: return 401.
- The 30-day lifetime restarts at every rotation, so the expiry slides.
- Refresh-token queries look rows up by `token_hash` (and revoke by `family_id`), not by `user_id`. The hash comes from a 256-bit secret only its holder has, so it already scopes the lookup to one user's session.
- Logout revokes the presented token's family. It returns 204 for any token, unknown or missing; only a malformed body returns 400.
- Transport: `client=web` (the default) gets the cookie `kakeibo_refresh`, set `HttpOnly; Secure; SameSite=Strict; Path=/auth; Max-Age=2592000`. `COOKIE_SECURE=false` exists only for local HTTP. `client=mobile` gets the token in the JSON body instead. On input, a token in the request body wins over the cookie.
- Every logout response, including a 400 or a 500, sends an expired cookie, so web clients drop it.
- A token sent in the body without `client` is treated as `client=mobile`. Otherwise the rotated token would go only into a cookie that a mobile client ignores, and its next refresh would count as reuse.

### Route protection

- A chi middleware runs before any routing or body decoding. It requires `Authorization: Bearer <jwt>` on every path except an exact allow-list: `/healthz`, `/readyz`, `/docs`, `/openapi.yaml`, `/auth/login`, `/auth/refresh`, `/auth/logout`. The allow-list fails closed: unknown paths also return 401.
- The user ID goes into the request context. Every query is scoped by it, so another user's resources return 404, never 403.
- `/internal/jobs/recurring:run` currently needs a bearer token too. Phase 5 replaces this with the `X-Job-Secret` check.

### Login rate limit

- A sliding-window log in memory allows 5 attempts per minute per client IP, counting failed and successful attempts. The limit is checked before the body is decoded. Over the limit, login returns 429 Problem Details with `Retry-After`.
- Client IP: `Fly-Client-IP` if it holds a valid IP, otherwise the TCP peer address. `X-Forwarded-For` is ignored because clients can forge it. The Fly.io proxy overwrites `Fly-Client-IP`. Outside Fly, put the app behind a proxy that strips that header.

### Request limits
- Request bodies are capped at 64 KiB before authentication. A larger body returns 413 Problem Details.
- The server sets `ReadHeaderTimeout` 5 s, `ReadTimeout` 15 s, `WriteTimeout` 30 s and `MaxHeaderBytes` 64 KiB, so slow or huge public requests cannot hold memory.
- Money amounts (opening balances, actual balances) are bounded at ±10^15 cents (€10 trillion), so the balance sums in `source_balances` cannot overflow `BIGINT`.

### Timestamps
- `created_at`, `updated_at` and `archived_at` on sources come from Postgres `now()`, not the injected clock. A frozen test clock would give every row the same `created_at` and make list order random. The injected clock drives business time only: "today" in `APP_TIMEZONE` and token expiry.

### Errors

- Handlers return service errors. One mapper turns them into RFC 9457 Problem Details:
  - unauthorized → 401 with `WWW-Authenticate: Bearer`
  - not found → 404
  - conflict → 409
  - validation → 400 with `errors[]`
  - not implemented → 501
  - anything else → 500, which is logged.
- Unknown routes (404), wrong methods (405) and recovered panics (500) also return Problem Details.
- Request decode errors from the generated code also return 400 Problem Details.

## Alternatives considered

- **Opaque access tokens stored in the DB:** easy to revoke, but they add a DB read to every request. With a 15-minute JWT, revocation waits at most 15 minutes.
- **`lestrrat-go/jwx`:** a full JOSE suite, more than HS256 needs.
- **A rate limiter in Postgres or Redis:** survives restarts and works across instances. One Fly machine is enough for v1, and memory is enough for a 5/min login cap.
- **Revoking only the presented token on reuse:** a stolen token would then stay usable. Revoking the family follows the OAuth 2.0 Security BCP.

## Consequences

- Two browser tabs that refresh at the same moment can trigger reuse detection and log the user out. The web client must serialise refresh calls (Phase 7).
- The rate limiter's state is lost on restart and is not shared between machines. Revisit it if the API scales out.
- The `Fly-Client-IP` trust is tied to the hosting choice (§5.1).
