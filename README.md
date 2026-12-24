<p align="center"><img src="https://raw.githubusercontent.com/dsh-teamwork/dsh-teamwork-platform/main/apps/web/public/icon.png" width="72" height="72" alt="DSH Teamwork"></p>

# DSH Teamwork Platform

English · [简体中文](README.zh-CN.md)

> **Unofficial hardened local-first fork (`howl9003/dsh-teamwork-platform`).** Not affiliated with or endorsed by Shushuo Ltd.
> This fork does not default to the upstream hosted service. Compose builds and runs the reviewed local source only.
> See [FORK.md](FORK.md) for the security changes and NAS/self-hosting notes.

[![CI](https://github.com/dsh-teamwork/dsh-teamwork-platform/actions/workflows/ci.yaml/badge.svg)](https://github.com/dsh-teamwork/dsh-teamwork-platform/actions/workflows/ci.yaml)
[![License: Apache-2.0](https://img.shields.io/badge/License-Apache--2.0-blue.svg)](LICENSE)

**Publish your team's DSH models, plugins and skills from one place.**

This is the open-source community server and web console for
DSH Teamwork. Administrators publish shared
resources; members connect through the
[DSH plugin](https://github.com/dsh-teamwork/dsh-teamwork). Team model calls
use the server's gateway, keeping provider keys on the server.

![A demonstration team's home in the English web console](apps/web/public/docs-media/en/home.webp)

## What your team gets

| Capability | Community edition |
| --- | --- |
| Team resources | Shared models, exact plugin versions and skills, across a person's teams. |
| Team workspace | A session started in a team's workspace works for that team: its skills and knowledge, on the member's own DSH preset. |
| Team assets | Members publish plugins and skills to the team catalog, and admins choose default versions. |
| Versions and backups | Retained publication history, comparison, resource exports and reviewed restoration. |
| Usage and budgets | Usage reports, model reference prices and team/member/provider limits. Reference points are not a cash wallet. |
| Private plugin storage | Local directory or S3-compatible private storage, authenticated downloads and digest checks. |
| Instance administration | A separate instance-admin role, directories and non-secret diagnostics. |

The console supports English and Simplified Chinese. Screenshots use a local
demonstration team. Publication makes resources available to team members;
it does not install plugins on their computers.

## Choose how to use Teamwork

| Route | Start here |
| --- | --- |
| Self-hosted community edition | Run the prebuilt image with Docker Compose, `npx @dsh-teamwork/server`, or a release binary. |
| Hardened fork | Use this repository's [compose.yaml](compose.yaml) to build locally; it binds the published port to loopback. |
| DSH plugin | Install the hardened `howl9003/dsh-teamwork` fork in your DSH host; it defaults to loopback and refuses upstream-hosted domains. |

The upstream hosted relay and Teamwork mobile App are separate from the
community server. This fork has no hosted-service default and does not include
the closed commercial wallet/payment components.

## Self-host with Docker

Requires Docker and Docker Compose. Clone this fork and build its reviewed
source locally. The compose file never pulls the upstream image implicitly:

```sh
git clone https://github.com/howl9003/dsh-teamwork-platform.git
cd dsh-teamwork-platform
docker compose up -d --build
docker compose logs server
```

Open the console and create the first account, which its sign-in page offers
until one exists. The local
console is at `http://localhost:3000`; Compose retains the database, secrets and
local plugin archives in its `data` volume. Create a team and add members in
the console.

For access from other computers, set `APP_URL` to your HTTPS origin and put a
TLS proxy in front. In each member's Teamwork sign-in panel, select that server
and authorize DSH. Plain HTTP is accepted by the plugin only on loopback.

Without Docker, `npx @dsh-teamwork/server` (Node.js 18 or later) or a binary
from the [releases](https://github.com/dsh-teamwork/dsh-teamwork-platform/releases/latest)
runs the same server on `127.0.0.1:3800`, with its data in `~/.dsh-teamwork`.
The [self-hosting runbook](docs/ops/self-hosting.md) covers configuration,
storage, first accounts, upgrades, verification and backups.

## Connect DSH and start a team session

In **DSH Desktop**, open **Plugins → Add plugin**, install
  the hardened plugin fork from `github:howl9003/dsh-teamwork`, enable it, and follow any restart prompt.
For a **CLI web profile**:

```sh
dsh plugin --profile web add @dsh-teamwork/dsh-teamwork
dsh web
```

Open Teamwork, choose your self-hosted server on the sign-in screen, authorize,
and sync. Start a session in your team's workspace (any other session binds a team
once, at `/teamwork`'s team question) and pick a team model. Ask `/teamwork` about the team's
configuration or your usage.

Members publish plugins and skills. Administrators manage team defaults,
configuration and budgets, and can restore historical configurations. Provider keys
and initial account passwords use the web console's forms.
See the [plugin user guide](https://github.com/dsh-teamwork/dsh-teamwork/blob/main/docs/en/guide.md)
for commands and local approval behavior.

## Data and administration

- The Go binary serves the API, console, model gateway and instance-management
  console. SQLite is the local default; Postgres and MySQL are supported.
- Provider keys are encrypted under the server's provider-key secret. Team
  prompts and model context pass through the gateway to the configured provider.
- Keep database, private plugin bytes and generated secrets together in an
  operator backup. Resource exports do not replace a full server backup.
- An instance administrator is an explicit `ADMIN_EMAILS` entry, independent
  of team membership; open `/manage` with an allowlisted account. `SERVICE_ROLE` supports combined, user or management
  processes. Separate package-serving processes need the same retained bytes.

Private archives use `teams/{teamId}/plugins/{packageId}.tgz` in either store.
Startup verifies and copies referenced flat objects before a member process
serves, retaining the originals; `--migrate-artifact-paths` runs this pass offline.
See [storage migration](docs/tech/shared-resources.md#private-plugin-packages)
before an upgrade or rollback.

[Documentation](docs/README.md) explains architecture, team resource contracts,
usage accounting, storage and administration.

![Retained publication versions and resource backup actions](docs/tech/images/versions-and-backups-en.png)

## Build from source and contribute

Use the repository's Node version (`.nvmrc`), pnpm 10.18.1 and the Go version in
`server/go.mod`:

```sh
pnpm install --frozen-lockfile
pnpm build
./server/dist/dsh-teamwork
```

The local default is `http://127.0.0.1:3800`, with private data in
`~/.dsh-teamwork`. Open it to create the
first account. [CLAUDE.md](CLAUDE.md) contains development commands and the complete
pre-push gate. Pull requests run that gate; commits carry a `Signed-off-by:`
line (`git commit -s`) certifying the [DCO](https://developercertificate.org/).
[Report issues here](https://github.com/dsh-teamwork/dsh-teamwork-platform/issues).

## License

[Apache License 2.0](LICENSE). The DSH Teamwork name and whale mark are covered
by [NOTICE](NOTICE); a fork uses its own branding. A directory with its own
license is covered by that file.
