# Auth Platform

A Go/PostgreSQL authentication and user-management API foundation. It provides password sign-up/sign-in, optional sign-up with a username, phone number, social account, or crypto wallet, opaque server-side sessions in HttpOnly cookies, email verification and password-reset tokens, profile and account lifecycle management, organizations, membership roles, session controls, PostgreSQL-backed throttling, and audit events.

This is not a drop-in Clerk replacement. Linking several sign-in methods to one account, passkeys, MFA, emailed invitations, tenant-specific domains, hosted frontend components, and billing are not implemented. Review authorization rules and configure monitoring, encrypted backups, and retention before launch.

## Code layout

The Go service lives in `apps/backend/`; the paths below are relative to it. Its handlers are in `internal/auth/`, the entry point in `cmd/server/`, and the SQL files in `migrations/`.

- `app.go` wires configuration, middleware, and authentication context; `routes.go` holds the route table and request types.
- `internal/sdkgen/` and `cmd/sdkgen/` generate the language SDKs from that route table.
- `authentication.go`, `users.go`, and `sessions.go` handle sign-in/sign-up, user CRUD, and session lifecycle respectively.
- `username.go`, `phone.go`, `oauth.go`, and `wallet.go` hold the optional sign-up methods; `methods.go` reads their settings, `oauth_providers.go` describes each social provider, `apple.go` and `evm.go` cover Apple keys and Ethereum signatures, and `accounts.go` creates and signs in the resulting accounts.
- `email.go`, `action_tokens.go`, and `mailer.go` separate verification/reset endpoints, token persistence, and SMTP transport.
- `organizations.go` and `invitations.go` contain organization, membership, and invitation operations; `rate_limit.go` and `audit.go` own abuse controls and audit writes.
- `http.go` and `security.go` contain shared request/response and cryptographic/validation helpers.
- `test/unit/` contains black-box unit tests for configuration and exported validation policies.
- `test/integration/` contains PostgreSQL API integration suites split by authentication, users, sessions, email, organizations, and rate limiting.
- `sdk/{js,rs,cpp,py,java}/`, at the repository root, contains the language clients; matching SDK tests live in `sdk/test/{js,rs,cpp,py,java}/`.

## Language SDKs

Each SDK wraps the same cookie-session REST API: account sign-up/sign-in, profile and account lifecycle, sessions, email verification/password reset, organizations, and membership management. Reuse a client instance to retain its session. Browser JavaScript uses credentialed requests so the browser can manage the HttpOnly cookie; server-side clients keep the cookie in the client instance.

- JavaScript: `cd sdk/js && npm test` (Node.js 20+; no runtime dependencies).
- Python: `python -m unittest discover -s sdk/test/py -p 'test_*.py'` (Python 3.10+; standard library).
- Rust: `cargo test --manifest-path sdk/rs/Cargo.toml`.
- C and C++: configure/build/test with CMake from `sdk/cpp`; requires libcurl and nlohmann/json. The C++ client has a C-compatible API in `arbeiter_auth/c_api.h`. On platforms without libcurl, build with `-DARBEITER_AUTH_WITH_CURL=OFF` and pass your own `Transport` to `AuthClient`; the ESP32 and STM32 apps do this. That build leaves out the C API.
- Java: `mvn --file sdk/java/pom.xml test` (Java 17+).

The tests under `sdk/test/` use mock HTTP servers/transports and do not require a running authentication service.

### Keeping the SDKs up to date

The endpoint methods of every SDK, and the endpoint table in the docs, are generated from `apps/backend/internal/auth/routes.go`. The router uses the same table and request types, so an endpoint cannot exist without its SDK methods. To add or change one, edit `routes.go` and commit: the Git hook in `.githooks/` regenerates the SDKs and adds them to the commit. `npm install` turns the hook on; without npm, run `git config core.hooksPath .githooks` once. CI fails if an SDK does not match the API.

`npm run sdk:generate` updates the SDKs without committing, and `npm run sdk:check` only reports differences. Do not edit code between the `GENERATED ENDPOINTS` markers. Request fields must be strings; the generator stops with an error on other types.

## Product apps

Everything deployable is under `apps/`:

- `apps/backend/`: the Go API.
- `apps/api/`: React/Vite API console with a tRPC server. In production the same server also serves the built console. It forwards each browser session to the Go API through the JavaScript SDK.
- `apps/blog/`: Astro journal with a landing page and article routes.
- `apps/docs/`: Astro Starlight API and SDK documentation.
- `apps/web/`: Next.js product site and account front end powered by the JavaScript SDK: sign-up, sign-in, email verification and password reset pages, plus a dashboard for the profile, sessions, organizations, and members.
- `apps/mobile/`: Expo iOS/Android sign-in and account screen. The SDK uses Expo SecureStore to persist the session cookie.
- `apps/esp32/`: ESP-IDF ESP32 touchscreen user manager using LVGL 9, ILI9341/XPT2046, and SQLite on `/sdcard/app.db`, with account sign-in over Wi-Fi through the C++ SDK.
- `apps/stm32/nucleo-f746zg/`: NUCLEO-F746ZG firmware demo that signs in through the C++ SDK over RJ45 Ethernet, using lwIP, mbedTLS, CMSIS GPIO drivers, and FreeRTOS; see its README for CubeIDE setup.

The API console separates tRPC transport, session forwarding, state hooks, and screen components. The web app composes its landing page from section components and keeps auth state in a hook. The mobile app separates its SDK/SecureStore adapter, auth hook, screen, and reusable form/header components. The Astro blog keeps article data separate from its article card and route templates; the docs are divided by API topic and SDK.

Install workspace dependencies once with `npm install`. Start the Go API and PostgreSQL with `docker compose up --build backend` (see below), then run the desired app from the repository root:

```sh
npm run dev:api
npm run dev:blog
npm run dev:docs
npm run dev:web
npm run dev:mobile
```

Each command runs one app; use separate terminals for apps you want open together. The API console uses `apps/api/.env` (`AUTH_API_URL`, default `http://localhost:8080`); copy its `.env.example` as a starting point. The Next.js app reads `NEXT_PUBLIC_AUTH_API_URL`. Expo reads `EXPO_PUBLIC_AUTH_API_URL`; on an Android emulator use `http://10.0.2.2:8080`, and on a physical phone use the computer's LAN address. For browser sign-in on the web app, configure the Go API's `APP_ORIGIN` to the web app origin (`http://localhost:3000` locally). Verification and reset emails link to pages on that origin. The API accepts one browser origin.

The ESP32 app is built separately with ESP-IDF. See `apps/esp32/README.md` for TFT/SD wiring, menuconfig settings, account sign-in, and the local SQLite database behavior.

Local app addresses are API console `http://localhost:5173`, blog `http://localhost:4321`, docs `http://localhost:4322`, web `http://localhost:3000`, and the Expo development launcher. Deploy each app independently and replace local cross-links and API origins with the deployed domains.

## Run with Docker Compose

1. Copy `.env.example` to `.env`. Set unique random `TOKEN_PEPPER` and `POSTGRES_PASSWORD` values and real SMTP settings. Use hex or URL-safe database password characters. `APP_ORIGIN` must be the address where the browser opens the web app: `http://localhost:3000` locally.
2. Run `docker compose up --build`. To run only some of the apps, name them: `docker compose up --build backend web`.
3. Organizations need a verified email. Without working SMTP, verify a local account by hand: `docker compose exec db psql -U auth -d auth -c "UPDATE users SET email_verified=true WHERE email='you@example.com'"`.
4. Open the apps. All ports bind to `127.0.0.1`; if one is taken, set its variable in `.env`.

| Service   | Image source              | Address                 | Port variable  |
| --------- | ------------------------- | ----------------------- | -------------- |
| `backend` | `apps/backend/Dockerfile` | `http://localhost:8080` | `API_PORT`     |
| `web`     | `apps/web/Dockerfile`     | `http://localhost:3000` | `WEB_PORT`     |
| `console` | `apps/api/Dockerfile`     | `http://localhost:5173` | `CONSOLE_PORT` |
| `docs`    | `apps/docs/Dockerfile`    | `http://localhost:4322` | `DOCS_PORT`    |
| `blog`    | `apps/blog/Dockerfile`    | `http://localhost:4321` | `BLOG_PORT`    |

If you change `WEB_PORT`, change `APP_ORIGIN` to match. The API address is compiled into the web app, so rebuild `web` after changing `API_PORT` or `PUBLIC_API_URL`. The JavaScript images build from the repository root, for example `docker build -f apps/web/Dockerfile .`; the backend builds from `apps/backend`. The mobile app and firmware run on devices and have no images.

Compose uses development mode for its private local database. Put an HTTPS reverse proxy in front before production use.

The migration service applies the numbered SQL files on startup. They are idempotent, but use a migration runner with recorded versions for future schema changes. Back up PostgreSQL regularly, test restoration, and store production secrets in a secrets manager.

## Configuration

| Variable                              |   Required | Description                                                                                                                               |
| ------------------------------------- | ---------: | ----------------------------------------------------------------------------------------------------------------------------------------- |
| `DATABASE_URL`                        |        Yes | PostgreSQL URL. Production requires `sslmode=verify-full`.                                                                                |
| `TOKEN_PEPPER`                        |        Yes | Stable secret for hashing opaque session/action tokens; at least 32 characters.                                                           |
| `APP_ORIGIN`                          |        Yes | Exact frontend origin for CORS and email links. Production requires HTTPS.                                                                |
| `COOKIE_SECURE`                       | Production | Must be `true` outside development.                                                                                                       |
| `SMTP_HOST`, `SMTP_PORT`, `SMTP_FROM` | Production | SMTP endpoint and sender. STARTTLS is mandatory.                                                                                          |
| `SMTP_USERNAME`, `SMTP_PASSWORD`      |   Optional | SMTP credentials when required.                                                                                                           |
| `LISTEN_ADDR`                         |         No | Bind address, defaults to `:8080`.                                                                                                        |
| `APP_ENV`                             |         No | Defaults to production checks. Use `development` only locally.                                                                            |
| `PUBLIC_API_URL`                      |      OAuth | Public address of the API. Providers redirect to it. Production requires HTTPS.                                                           |
| `OAUTH_<ID>_CLIENT_ID`, `_CLIENT_SECRET` |         No | Enables a social provider. See [Optional sign-up methods](#optional-sign-up-methods).                                                     |
| `USERNAME_SIGN_UP`                    |         No | `true` allows accounts with a username instead of an email address.                                                                       |
| `TWILIO_ACCOUNT_SID`, `TWILIO_AUTH_TOKEN`, `TWILIO_FROM` |         No | Enable phone sign-in. `TWILIO_FROM` is a number or messaging service ID.                                                                  |
| `PHONE_COUNTRY_CODES`                 |         No | Country codes that may receive texts, such as `+1,+90`. Empty allows all.                                                                 |
| `WALLET_PROVIDERS`                    |         No | Any of `base`, `coinbase_wallet`, `metamask`, `okx_wallet`, `solana`, separated by commas.                                                |
| `BASE_RPC_URL`                        |     `base` | Base JSON-RPC address for checking smart contract wallet signatures.                                                                      |
| `NATIVE_REDIRECT_URL`                 |         No | App link that finishes social sign-in in the mobile app, such as `arbeiter-auth://oauth`.                                                 |
| `TRUSTED_PROXY_CIDRS`                 |         No | Comma-separated trusted proxy IP ranges. Forwarded IP is honored only for a trusted direct peer. Proxies must sanitize `X-Forwarded-For`. |

## Optional sign-up methods

Email and password always work. Everything else is off until configured, and `GET /v1/auth/methods` tells the apps what to show.

- **Username:** `USERNAME_SIGN_UP=true`.
- **Phone:** six-digit codes by text message through Twilio. Set `PHONE_COUNTRY_CODES` to the countries you serve; open SMS endpoints attract fraud.
- **Social accounts:** `google`, `github`, `apple`, `facebook`, `x`, `microsoft`, `linkedin`, `dropbox`, `discord`, `twitch`, `tiktok`, `gitlab`, `huggingface`, `slack`, `linear`, `atlassian`, `bitbucket`, `hubspot`, `coinbase`, `notion`, `box`, `line`, `xero`, `vercel`, and `agentid`. Register an app with the provider, use `<PUBLIC_API_URL>/v1/oauth/<id>/callback` as its redirect address, and set `OAUTH_<ID>_CLIENT_ID` and `OAUTH_<ID>_CLIENT_SECRET`. Apple uses `OAUTH_APPLE_CLIENT_ID`, `_TEAM_ID`, `_KEY_ID`, and `_PRIVATE_KEY` instead. Apple and TikTok accept only HTTPS redirect addresses, and Coinbase approves OAuth partners individually.
- **Wallets:** set `WALLET_PROVIDERS`. People sign a message; nothing is sent to a blockchain. One Ethereum address is one account, whichever wallet app signs.

How these accounts behave:

- An email address is stored only when the provider says it is verified. Google, GitHub, Apple, LinkedIn, Dropbox, Discord, Twitch, GitLab, Hugging Face, Slack, Bitbucket, and AgentID do; the others do not, so those people add an address with `POST /v1/me/email`. Organizations need a verified address.
- Signing in with a provider never joins an existing account with the same email. The API answers 409 and the person signs in the way they did before.
- Accounts without a password confirm sensitive actions, such as deletion, by having signed in within the last 10 minutes. They can set a password with a reset email.

## API

All request and response bodies use JSON. The `session` cookie is HttpOnly, SameSite=Lax, and lasts 30 days. Browser clients should send credentials and use the configured origin.

| Method          | Path                                     | Purpose                                                                            |
| --------------- | ---------------------------------------- | ---------------------------------------------------------------------------------- |
| `GET`           | `/health/live`                           | Liveness probe                                                                     |
| `GET`           | `/health/ready`                          | PostgreSQL readiness probe                                                         |
| `POST`          | `/v1/sign-up`                            | Create account (`email`, `password`, optional `name`)                              |
| `POST`          | `/v1/sign-in`                            | Authenticate and set session cookie                                                |
| `POST`          | `/v1/sign-out`                           | Revoke current session                                                             |
| `GET`           | `/v1/sessions`                           | List current user's active and recent sessions                                     |
| `DELETE`        | `/v1/sessions/{session}`                 | Revoke one of the current user's sessions                                          |
| `GET`, `PATCH`  | `/v1/me`                                 | Read/update current profile                                                        |
| `DELETE`        | `/v1/me`                                 | Delete account after password confirmation; requires resolving owned organizations |
| `GET`           | `/v1/auth/methods`                       | List the enabled optional sign-up methods                                          |
| `POST`          | `/v1/username/sign-up`, `/v1/username/sign-in` | Create or open an account with a `username` and `password`                   |
| `POST`          | `/v1/phone/code`, `/v1/phone/verify`     | Text a code to `phone`, then sign in or up with `code`                             |
| `POST`          | `/v1/oauth/{provider}/start`             | Get `authorization_url` to open and a `verifier` to keep                           |
| `GET`, `POST`   | `/v1/oauth/{provider}/callback`          | Receives the browser from the provider; not called by clients                      |
| `POST`          | `/v1/oauth/complete`                     | Sign in or up with the returned `code` and the `verifier`                          |
| `POST`          | `/v1/wallet/challenge`, `/v1/wallet/verify` | Get a message for `wallet` and `address`, then sign in or up with its `signature` |
| `POST`          | `/v1/me/email`                           | Set the address of an account that has not verified one (`email`, `password` if it has one) |
| `POST`          | `/v1/email/verification`                 | Send verification email                                                            |
| `POST`          | `/v1/email/verification/consume`         | Consume `{ "token": "..." }`                                                       |
| `POST`          | `/v1/password/reset`                     | Request reset email (`email`)                                                      |
| `POST`          | `/v1/password/reset/consume`             | Consume `{ "token": "...", "password": "..." }`                                    |
| `GET`, `POST`   | `/v1/organizations`                      | List/create organization (`name`, `slug`)                                          |
| `DELETE`        | `/v1/organizations/{org}`                | Soft-delete organization (owner only)                                              |
| `GET`           | `/v1/organizations/{org}/members`        | List members                                                                       |
| `PUT`           | `/v1/organizations/{org}/members/{user}` | Change a role, or invite a non-member (only the owner manages admins)              |
| `DELETE`        | `/v1/organizations/{org}/members/{user}` | Remove a member, or leave the organization                                         |
| `POST`          | `/v1/organizations/{org}/transfer`       | Transfer ownership (`user_id`, `password`; owner only)                             |
| `GET`           | `/v1/organizations/{org}/invitations`    | List pending invitations                                                           |
| `DELETE`        | `/v1/organizations/{org}/invitations/{user}` | Cancel an invitation                                                               |
| `GET`           | `/v1/invitations`                        | List the current user's invitations                                                |
| `POST`          | `/v1/invitations/{org}/accept`           | Accept an invitation                                                               |
| `DELETE`        | `/v1/invitations/{org}`                  | Decline an invitation                                                              |

Passwords require at least 12 bytes and are capped at bcrypt's 72-byte limit. Action tokens expire after 30 minutes and are single-use. Password reset revokes all active sessions and marks the email as verified. Creating, joining, or managing organizations requires a verified email. Reset requests return the same response whether or not an account exists. Account deletion scrubs personal information, revokes sessions/action tokens, and disables the account.

## Verification and CI

- From `apps/backend`, `go test ./...` runs unit tests from `test/unit/` and the domain suites from `test/integration/`. PostgreSQL integration coverage runs when `AUTH_TEST_DATABASE_URL` points to a disposable database; each suite creates and drops an isolated schema.
- CI runs `go vet`, race-enabled tests, and `govulncheck` with PostgreSQL, and builds every Docker image. Dependabot checks Go modules and GitHub Actions weekly.
- PostgreSQL-backed limits currently allow 10 sign-ins and 5 sign-ups/reset/verification requests per client IP per minute. Password attempts are also limited to 20 per email in 15 minutes, and reset emails to 3 per account in 15 minutes, across all IPs. Other known API paths have a higher limit. Limits fail closed if the rate-limit store is unavailable. Old limit buckets are removed hourly.
- Audit events are stored without request payloads or credentials. Export them to a protected append-only system and configure an explicit retention period.

## Operations and security

- Put the API behind TLS termination and keep edge connection, request-size, and abuse limits enabled. Built-in distributed limits supplement edge controls.
- Set `TRUSTED_PROXY_CIDRS` only to known proxy networks; configure those proxies to sanitize forwarded headers.
- Configure authenticated SMTP with STARTTLS and monitor delivery failures. Tokens are stored hashed, never returned by the API, and never logged.
- Restrict database credentials to this service, require TLS for remote PostgreSQL, rotate credentials, and use encrypted backups.
- Organization owners cannot be demoted or removed. Only owners can grant, change, or remove admins. Account deletion is blocked until organization ownership has been transferred or the organization deleted.
- Production startup requires secure cookies, HTTPS `APP_ORIGIN`, SMTP configuration, and PostgreSQL `sslmode=verify-full`.

Dependency downloads require Go module proxy access. The workspace network restrictions prevented downloading dependencies here, so the local build could not be confirmed; CI performs compilation, tests, and vulnerability scanning after the changes are pushed.

## Feedback

The one who coded is fatty. We love PuTTY and GeTTY.
Apple pie and tart make me fart hard.
