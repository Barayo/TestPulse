# TestPulse

**The open-source test management platform your AI agents can use as fluently as you do.**

TestPulse is an AI-native, MCP-first test management platform. Humans get a clean UI for authoring and executing test cases, suites, and runs; AI agents get a first-class seat at the table — their own identity, scoped API tokens, and an [MCP](https://modelcontextprotocol.io) server — so *"Claude, read `requirements.md` and create a test suite in TestPulse"* just works.

> **Status**: approaching 1.0 — the core test management domain (projects, versioned test cases, suites, runs, execution), local auth with sessions and scoped API tokens, SSO/OIDC, project-scoped RBAC, reporting (pass-rate trends, flaky-case detection), and a Jira connector are all implemented and usable. See [ROADMAP.md](ROADMAP.md) for the full release ladder and what's still ahead.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="assets/screenshots/project-overview-dark.png">
  <img alt="TestPulse project overview — suites, runs, releases, and reports for the always-seeded Sample Project" src="assets/screenshots/project-overview.png">
</picture>

## Why TestPulse?

- **AI-native, not AI-bolted-on** — agents are real actors in the RBAC model and audit log, and the MCP server is part of the core product, not a plugin.
- **Genuinely open source** — AGPLv3, built entirely on open-source technology. The open core includes SSO.
- **Trivially self-hostable** — a single Go binary, a PostgreSQL database, multi-arch container images (amd64 + arm64). One `docker compose up` to evaluate; a Helm chart for production Kubernetes.

## How TestPulse compares

| | License | Built-in MCP / AI-agent server |
|---|---|---|
| **TestPulse** | AGPLv3 (open source) | ✅ part of the core binary |
| TestRail | Proprietary | ❌ |
| Qase | Proprietary | ❌ |
| Zephyr Scale | Proprietary | ❌ |
| Kiwi TCMS | Open source | ❌ |
| Xray | Proprietary | ❌ |
| Tuskr | Proprietary | ❌ |

TestRail, Qase, Zephyr Scale, Kiwi TCMS, Xray, and Tuskr are trademarks of
their respective owners; this comparison is independent and unofficial, and
TestPulse is not affiliated with, endorsed by, or sponsored by any of them
(see [docs/integrations.md](docs/integrations.md) for full per-tool
attribution). Moving an existing case library from any of the six into
TestPulse is a built-in, structural import — see
[docs/integrations.md](docs/integrations.md).

## Screenshots

### Run execution

Every case in a run carries a clear pass/fail/blocked verdict; a failure stays visible in context instead of hiding in a summary count.

![Run execution board for Release 1.2 — go/no-go, showing a 90% pass rate and one failed case called out in red among nine passing cases](assets/screenshots/run-execution.png)

### Test case detail

Steps, classification, suite membership, linked requirements and Jira issue, result history, and full version history — one case, one page.

![Test case detail page for "User can log in with valid credentials", showing three numbered steps, a Properties sidebar with priority/automation/Jira linkage, a 7-run result-history strip, and version history back to v1](assets/screenshots/case-detail.png)

### Agent tokens

Creating a token for a CI pipeline or an AI agent works the same way as inviting a person: give it a name, then scope it to exactly one project and one role — never a single master key with the run of the instance.

![New API token form named "release-bot", scoped to the Sample Project with the Contributor role — the same project-and-role scoping a human teammate's access gets](assets/screenshots/agent-tokens.png)

## Quickstart

### Docker Compose (evaluation)

```bash
git clone https://github.com/Barayo/TestPulse.git
cd TestPulse
docker compose -f deploy/compose/docker-compose.yml up --build -d
```

Open http://localhost:8080 — the UI, API (`/api/v1`), and health probes
(`/healthz`, `/readyz`) all serve from the same port. Data persists in a named
Docker volume across restarts.

### Kubernetes (Helm)

```bash
helm install testpulse deploy/helm/testpulse
```

The default install bundles a PostgreSQL instance for evaluation. For
production, bring your own database:

```bash
helm install testpulse deploy/helm/testpulse \
  --set postgresql.enabled=false \
  --set externalDatabase.host=your-postgres-host \
  --set externalDatabase.existingSecret=your-db-secret
```

### Configuration

| Variable | Default | Description |
|---|---|---|
| `TESTPULSE_DATABASE_URL` | *(required)* | PostgreSQL connection string |
| `TESTPULSE_ADDR` | `:8080` | HTTP listen address |
| `TESTPULSE_LOG_LEVEL` | `info` | `debug`, `info`, `warn`, or `error` |
| `TESTPULSE_ADMIN_EMAIL`, `TESTPULSE_ADMIN_PASSWORD` | — | Seed one admin user on first startup. If left unset, the first person to visit the running instance sets up the admin account themselves at `/setup` instead |

Schema migrations run automatically and idempotently at startup. See
[docs/deployment.md](docs/deployment.md) for the full configuration
reference, including SSO, SMTP, and TLS options.

## Documentation

Full documentation lives in [`docs/`](docs/README.md): [getting started](docs/getting-started.md) · [test management](docs/test-management.md) · [deployment & configuration](docs/deployment.md) · [architecture](docs/architecture.md) · [database](docs/database.md) · [development](docs/development.md) · [API](docs/api.md).

## Architecture at a glance

- **Backend**: Go — REST API, MCP server, auth; one static binary
- **Frontend**: React + TypeScript + Vite
- **Database**: PostgreSQL 16+
- **Contract**: OpenAPI 3 — the frontend, agents, and connectors all consume the same API
- **Deployment**: docker-compose and Helm, multi-arch images

Architecture decisions are recorded in [`openspec/`](openspec/) — this project is developed spec-first with AI assistance.

## License

TestPulse is licensed under the [GNU AGPLv3](LICENSE).

**Using TestPulse inside your company?** Deploying and using an unmodified TestPulse internally — even commercially, even over your network — imposes no obligations on you. The AGPL's source-sharing requirement applies only if you *modify* TestPulse and make the modified version available to others over a network.

## Contributing

Contributions are welcome! See [CONTRIBUTING.md](CONTRIBUTING.md) — TestPulse uses the [Developer Certificate of Origin](https://developercertificate.org/) (DCO): sign your commits with `git commit -s`.

Have an idea or want something changed but don't want to write the code yourself? See [Requesting a change or feature](CONTRIBUTING.md#requesting-a-change-or-feature) in CONTRIBUTING.md — [open an issue](https://github.com/Barayo/TestPulse/issues/new), no PR required.
