# Secret Santa

[![CI](https://github.com/clems4ever/secret-santa/actions/workflows/ci.yml/badge.svg)](https://github.com/clems4ever/secret-santa/actions/workflows/ci.yml)

Create a group (title, optional event date and description), share the link, draw names.
The organizer can edit the details, redraw or delete the group at any time.
Go backend + React/TypeScript/Mantine frontend, Google sign-in, in English and French.

## Layout

```
backend/
  cmd/server       production entry point (real Google OAuth)
  cmd/devserver    development entry point (simulated Google account chooser)
  internal/santa   domain model and rules (draw = random single cycle, nobody draws themselves)
  internal/store   in-memory store, optionally persisted to a JSON file
  internal/auth    OAuth flow, Google provider, HMAC-signed session cookies
  internal/api     JSON API
  internal/app     wiring; collaborators (provider, store, clock, IDs, shuffle) are injected
  internal/fakegoogle  dev-only identity provider, linked only into cmd/devserver
frontend/
  src/api          Api interface + HttpApi; components get the Api through context
  src/i18n         English/French strings, language provider and switch
  src/test         test doubles (FakeApi) and helpers, excluded from the production bundle
e2e/               Playwright end-to-end scenario (five simulated users)
.github/workflows/ CI: tests, coverage, e2e, multi-arch Docker image to GHCR
```

Test doubles never ship: `go list -deps ./cmd/server` doesn't include `fakegoogle`, and the
frontend's `src/test` and `*.test.tsx` files aren't imported by `main.tsx`.

## The draw

Members are shuffled (uniform Fisher–Yates) and each gives to the next one, closing the loop. So:

- nobody draws themselves, everyone gives and receives exactly once;
- it's one single loop, so no two people draw each other and no sub-group is closed off;
- every possible loop is equally likely, and so is every receiver for a given giver.

Before saving, every draw is checked by `santa.ValidateAssignments`. The organizer can **redraw**
(with confirmation); a redraw is always different from the previous result and is uniform over the
other possible loops. Members with the page open are notified that they have a new match.

`backend/internal/santa/draw_test.go` checks all of this: the loop and validity rules for every group
size from 3 to 60, a 2,000-person group, chi-square tests that loops and receivers are uniform, a
control experiment showing those tests catch a biased shuffle, races between concurrent
draws/joins/redraws (run with `-race`), and draws surviving a restart.
`backend/internal/api/draw_test.go` checks every member's own view over HTTP. `e2e/` does it again
in a real browser.

## Development

```sh
make dev            # http://localhost:8080, pick any test user on the fake sign-in page
make test
make coverage       # Go ≈97%, frontend ≈99% (vitest enforces an 85% threshold)
make e2e            # real-browser draw/redraw test with five simulated users
```

For hot reload, run `go run ./cmd/devserver` in `backend/` and `npm run dev` in `frontend/`
(Vite proxies `/api`, `/auth` and `/fake-google` to :8080).

## Languages

The UI is available in **English** and **French**. Everyone can switch with the EN/FR toggle (the
choice is remembered in their browser); people who haven't chosen get the server's default:

```sh
secret-santa --default-language fr      # or DEFAULT_LANGUAGE=fr
```

Strings live in `frontend/src/i18n/messages.ts`; a test fails if a language is missing a key. API
errors carry a stable `code` that the UI translates.

## Production

### Docker Compose with Traefik (HTTPS)

`docker-compose.yml` runs the app behind [Traefik](https://traefik.io) with automatic Let's Encrypt
certificates and HTTP→HTTPS redirection:

```sh
cp .env.example .env      # set SANTA_HOST, ACME_EMAIL, Google credentials, SESSION_SECRET
docker compose up -d
```

1. Point the DNS record of `SANTA_HOST` at the machine.
2. In Google Cloud Console create an OAuth client (*Web application*) and add
   `https://SANTA_HOST/auth/callback` as an authorized redirect URI.

Data is stored in the `santa-data` volume.

### Docker

```sh
docker run -d -p 8080:8080 -v santa-data:/data \
  -e GOOGLE_CLIENT_ID=… -e GOOGLE_CLIENT_SECRET=… \
  -e SESSION_SECRET="$(openssl rand -hex 32)" -e PUBLIC_URL=https://santa.example.com \
  ghcr.io/clems4ever/secret-santa:latest --default-language en
```

Images for `linux/amd64` and `linux/arm64` are published to GHCR by CI on every push to `main`
(`latest`) and on `v*` tags. The image is distroless, runs as non-root and contains only the
production server (no test sign-in).

### Configuration

| Variable / flag | Description |
|---|---|
| `GOOGLE_CLIENT_ID`, `GOOGLE_CLIENT_SECRET` | required |
| `SESSION_SECRET` | ≥32 random characters; keeps users signed in across restarts |
| `PUBLIC_URL` | e.g. `https://santa.example.com`; enables Secure cookies and fixes the redirect URI |
| `DEFAULT_LANGUAGE` / `--default-language` | `en` (default) or `fr` |
| `ADDR` / `--addr` | listen address, default `:8080` |
| `STATIC_DIR` | path to `frontend/dist` (set in the image) |
| `DATA_FILE` | JSON file for persistence (memory only if unset; `/data/santa.json` in the image) |

Flags take precedence over environment variables.

## CI

`.github/workflows/ci.yml` runs on every push and pull request:

- **Backend**: gofmt, vet, tests with the race detector, coverage ≥ 85%, and a check that the
  production server doesn't depend on the fake sign-in.
- **Frontend**: type check, lint, tests with coverage thresholds (85%), build, and a check that no test
  code reaches the bundle.
- **End-to-end**: the Playwright draw/redraw/delete/language scenario against the dev server.
- **Docker**: multi-arch build; pushed to `ghcr.io/clems4ever/secret-santa` outside pull requests.
