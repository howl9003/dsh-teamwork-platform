# Hardened local-first server fork

Unofficial fork of `dsh-teamwork/dsh-teamwork-platform`, based on commit `6653041bb2f55e267c9b2d37478693bb8e3d6db6` (Apache-2.0).
Not affiliated with or endorsed by Shushuo Ltd. The upstream name and whale mark remain subject to `NOTICE`; use your own branding before public redistribution.

## Security audit and fixes

### Go server

`govulncheck ./...` against the upstream `server/go.mod` with Go 1.26.4 reported **27 reachable standard-library vulnerabilities** in the toolchain, plus reachable vulnerable symbols in `golang.org/x/net@v0.62.0`. Fixes applied:

- Raise the required Go toolchain from `1.26.4` to **`1.26.12`**.
- Pin the server Docker build stage to **`golang:1.26.12-bookworm`**.
- Upgrade `golang.org/x/net` to **`v0.64.0`** and refresh module checksums.

The production Go server does not call `os/exec`, `eval`, or equivalent process-execution APIs. The `os/exec` hits in the repository are end-to-end test harnesses only. Relay WebSocket origin checks are skipped intentionally because native clients have no browser Origin; the socket still authenticates with a plugin token and bounded frames.

### Web console / relay client

`pnpm audit --prod` on the upstream lockfile reported 8 advisory records: high `zod` memory exhaustion, high `@libp2p/crypto` pre-auth DER DoS, high/moderate/low DOMPurify bypasses reached through analytics, and moderate `yaml` stack overflow. Fixes:

| Package | Upstream resolution | Fork resolution |
|---|---|---|
| `@libp2p/crypto` | 5.0.15 | 5.2.2 |
| `zod` | 4.6.5 | 4.6.7 |
| `dompurify` | 3.4.16 / 3.5.0 | 3.5.2 |
| `yaml` | 2.8.2 | 2.9.1 |

`packages/relay-client/src/secure-channel.ts` has the same narrow interface bridges as the hardened plugin: patched crypto returns libp2p interface-3 keys while pinned Noise 16 / peer-id 5 type against interface 2. `relay-client` typecheck succeeded; its suite passed **298 tests across 22 files** (1 live test skipped). Production audit after the upgrade: **0 advisories reported**, exit code 0.

## Local-first clearing

- **Model lookup and pricing integrations removed.** `server/modelmeta` no longer contains HTTP clients or endpoints for Models.dev, OpenRouter, or Frankfurter. `Search`, `Endpoints`, and `ExchangeRate` are offline stubs returning `ErrDisabled`/empty values. The admin UI controls that called them were removed, and automatic reference lookup now returns nothing. Administrators enter model limits and token rates manually. The legacy API route remains only as a disabled compatibility error and makes no outbound request.
- `compose.yaml` no longer pulls `ghcr.io/dsh-teamwork/server`; it builds this checkout as `dsh-teamwork-hardened:local`.
- Published port binds to **`127.0.0.1`** by default. A private tunnel connector on another LAN host can set `BIND_ADDRESS` to this host's LAN address. Expose it only through your own HTTPS reverse proxy or private tunnel; never expose the plain-HTTP port directly to the internet.
- `ALLOW_PRIVATE_PROVIDERS` defaults to **false** in Compose. Enable it explicitly only when every team administrator is trusted to configure private-network model endpoints.
- The web console no longer falls back to `www.dshteamwork.com/cloud`; the hosted-service menu item appears only when the deployment explicitly supplies its own `workspace.cloudLink`.
- Support/contact and repository links in the public console point at this fork.
- Browser analytics remains **off** unless the server operator explicitly sets `POSTHOG_KEY`. Leave it unset on this NAS. No server events are sent to PostHog; no account behaviour is tracked by the Go server.
- The Go API additionally supports optional Google/OpenRouter/model-catalogue lookups. They are not enabled by default for a password/SQLite self-hosted instance. The default password sign-in, SQLite and local artifact storage require no third-party account.

## Deploy notes

1. Copy/clone this fork to the NAS.
2. Create a private `.env` with at least `APP_URL`, `AUTH_SECRET`, `PROVIDER_KEYS_SECRET`; never commit it. Generate secrets with `openssl rand -base64 32`.
3. `docker compose up -d --build`.
4. Claim the first account immediately at `/setup` before sharing the URL; until claimed, the first visitor can claim it.
5. Put TLS/reverse proxy authentication in front before exposing beyond loopback.
6. Back up the `data` volume: SQLite, private artifact bytes and generated secrets must stay together.

The upstream hosted relay/mobile service is not deployed by this community repository. The open relay routes exist in the server, but the hosted relay infrastructure and mobile release channel are separate.
