# 🎁 Secret Santa

[![CI](https://github.com/clems4ever/secret-santa/actions/workflows/ci.yml/badge.svg)](https://github.com/clems4ever/secret-santa/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

Organize a Secret Santa in a minute: create a group, share the link, draw names.
Everyone signs in with Google and unwraps who they're gifting.

<p align="center">
  <img src="docs/screenshots/group.png" alt="A group page with members, event date and the Draw names button" width="100%">
</p>
<p align="center">
  <img src="docs/screenshots/landing.png" alt="Sign-in page" width="64%">
  &nbsp;
  <img src="docs/screenshots/match-mobile.png" alt="Unwrapping your match on a phone" width="30%">
</p>

## Features

- Google sign-in, works on desktop and mobile
- Groups with a title, an optional date and a description
- Invite by link; the organizer can remove people before the draw
- Fair draw: one random loop, nobody draws themselves; redraw if needed
- The organizer can see the full table of who gives to whom, e.g. to sort things out on the day
- English and French

## Run it

You need a Google OAuth client (*Web application*) with
`https://YOUR_HOST/auth/callback` as an authorized redirect URI.

**Docker Compose with Traefik and HTTPS:**

```sh
cp .env.example .env   # fill in your host, email, Google credentials and a session secret
docker compose up -d
```

**Or just Docker:**

```sh
docker run -d -p 8080:8080 -v santa-data:/data \
  -e PUBLIC_URL=https://santa.example.com \
  -e GOOGLE_CLIENT_ID=... -e GOOGLE_CLIENT_SECRET=... \
  -e SESSION_SECRET="$(openssl rand -hex 32)" \
  ghcr.io/clems4ever/secret-santa:latest --default-language en
```

| Setting | |
|---|---|
| `GOOGLE_CLIENT_ID`, `GOOGLE_CLIENT_SECRET` | required |
| `SESSION_SECRET` | at least 32 random characters |
| `PUBLIC_URL` | the app's public URL |
| `--default-language` / `DEFAULT_LANGUAGE` | `en` (default) or `fr` |

## Develop

Go backend, React + TypeScript + Mantine frontend.

```sh
make dev    # http://localhost:8080 with a fake Google sign-in to switch between test users
make test   # Go and frontend tests
make e2e    # browser test of the full flow
make lint   # golangci-lint, oxlint, tsc and actionlint; warnings are errors
```

## License

[MIT](LICENSE)
