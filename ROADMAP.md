# TestPulse Roadmap

> **TestPulse** — the open-source test management platform your AI agents can use as fluently as you do.

Each release has a *story*, not just a feature list. A feature belongs in a release only if it serves that release's story. Every rung is implemented as one or more [OpenSpec changes](openspec/changes/); changes are created when their rung comes up, not before.

Current status of every rung, one card per OpenSpec change (not per task — granular task tracking stays in each change's `tasks.md`), plus the unscheduled backlog, lives on the [TestPulse Backlog board](https://github.com/orgs/Barayo/projects/1).

## Release ladder

| Version | Story | OpenSpec changes |
|---------|-------|------------------|
| v0.0 | Walking skeleton | `establish-architecture` |
| **v0.1** | **MVP: agent-usable test management** | `add-core-domain`, `add-identity-basics`, `add-mcp-server` |
| v0.2 | Team-ready | `add-sso-oidc`, `add-project-rbac` |
| v0.3 | Insight | `add-reporting`, `add-run-configurations`, `add-unit-test-inventory` |
| v0.4 | Connected | `add-jira-connector` |
| v0.5+ | Enterprise-curious | `add-social-login` (pulled forward), SAML, SCIM, advanced audit exports |

## v0.0 — Walking skeleton

A deployable, healthy, empty application proving the whole pipeline: monorepo, Go API + React UI, PostgreSQL with migrations, docker-compose, Helm, multi-arch images, CI, AGPLv3 + DCO.

## v0.1 — MVP: "an agent can manage your tests"

The differentiator ships first: the MCP server is *in* the MVP, because a generic test-CRUD tool is just a worse Kiwi TCMS. The demo: *"Claude, read `requirements.md` and create a test suite in TestPulse."* Server-side AI features are unnecessary at this stage — the MCP server outsources intelligence to the client's agent.

**In scope**

- `add-core-domain` — projects, test cases, test suites (n:m), test runs, per-case results (pass/fail/skip); REST API + a thin but complete UI (plain forms for writes, clean read views).
- `add-identity-basics` — local users (bcrypt), sessions, two roles (admin/member), **scoped API tokens for agents**, audit log recording actor identity (human or agent).
- `add-mcp-server` — **shipped**, though later than originally planned: it was listed as v0.1-scoped here but not actually implemented until `add-mcp-server` (2026-09-01, tracked as backlog #8/#109 in the interim). MCP server in the API binary over the same service layer: create/query cases and suites, start runs, record results — see [docs/mcp-server.md](docs/mcp-server.md).

**Deliberately out**: SSO, 4-role RBAC, reporting beyond run summaries, connectors, server-side AI features.

**Settled v0.1 design decisions** (to be specced in the changes above):

- **Test case versioning**: every edit creates a new immutable version. A run pins each case to the latest version *at run creation* (or when the case is added to an open run) — never at execution time — so a run's results are internally consistent and reproducible. UI hints when a newer case version exists.
- **Run execution model**: a run is a collection of run items, each `{case@version, assignee (a real user or team reference), current_status}` with statuses `pending / pass / failed / skipped / blocked / retest` (`retest` = request to execute again, not a verdict). Each run item carries an **append-only result log** `{actor, timestamp, verdict, comment}` — never edited — which yields retest history, the human-or-agent audit trail, and the raw data for v0.3 flaky-test detection.
- **MCP tool surface**: hybrid, coarse-grained domain tools (13 at v0.1, 14 once `add-unit-test-inventory` added `list_unit_test_results` — see [docs/mcp-server.md](docs/mcp-server.md) for the current full list), not a CRUD mirror and not workflow mega-tools: `upsert_test_case`, `upsert_step_group`, `upsert_test_suite`, `update_suite_membership`, `bulk_add_cases`, `create_test_run`, `record_result`, `update_run_item_status`, `search` (cross-entity FTS), `get_details`, `get_run_progress`, `list_run_items`, `list_projects`. `upsert` collapses create/update (safe under versioning); `bulk_add_cases` makes the flagship demo a single call; deletes are REST-only in v0.1. MCP tools are thin compositions over the same Go service layer as REST. Resources and prompts deferred as later sugar.
- **UI thickness**: thin everywhere except the **run execution board** — the one polished screen (assigned items, pinned case version, step-through, verdict + comment). Authoring gets plain forms; authoring is expected to flow increasingly through agents. Test case *detail* (viewing/editing a single case) was pulled forward from this thin tier by `redesign-case-detail-page` — a routed page with a content+sidebar layout, replacing the original fixed-width drawer — the same kind of conscious pull-forward `add-project-rbac` was from v0.2, prompted by a full-app UX audit.

**Validation**: dogfooding — TestPulse's own OpenSpec scenarios become the first project inside TestPulse, maintained by an agent via MCP. First user: us.

## v0.2 — Team-ready: "your whole team can log in"

- `add-sso-oidc` — OIDC (Auth Code + PKCE) against any external IdP, JIT provisioning, claim→role mapping, SSO-only enforcement toggle.
- `add-project-rbac` — **shipped**, pulled forward: one instance-wide Tenant Admin flag plus three project-scoped roles (Tester < Contributor < Project Admin), assignable to a user directly or via a Team, for humans and agents alike (an agent inherits its creator's current permission level). Fixed permission sets for now — a later release lets Tenant Admin customize them.

## v0.3 — Insight: "it tells you things you didn't know"

- `add-reporting` — pass-rate trends, run comparisons, flaky-test detection; exposed as a query API consumed equally by the UI and MCP agents.
  - **Run-level status chart — shipped**, pulled forward by `redesign-run-execution-view`: `RunStatusBreakdown` (a color-coded segmented bar + pass-rate headline + legend, `apps/web/src/components/RunStatusBreakdown.tsx`) renders `GET /runs/{key}/summary` on RunPage. The `error`-status question below is resolved as part of this: **no new status** — JUnit-XML's `<error>` element continues mapping to the existing `blocked` status (`internal/junitxml/parser.go`'s `verdictOf`), rather than adding a 7th value to `pending/pass/failed/skipped/blocked/retest`. Revisit only if real usage shows the harness-error-vs-assertion-failure distinction is needed.
  - **Suite-run linkage — shipped** (`link-runs-to-suite`, #75): a run now records the suite it was created from (`Run.suiteKey`, nullable), unblocking suite-level aggregation below.
  - **Suite-level status chart across completed runs — backend shipped, UI not started.** The server-side aggregation this line originally called for already exists: `SuiteRepo.Trend` / `GET /suites/{key}/trend` (`add-suite-pass-rate-trend`) returns each closed run's full status breakdown (`domain.SuiteTrendPoint.Counts`), not just a pass rate. The gap is UI-only: `SuitePassRateTrend.tsx` (the Stability card on `SuiteDetailPage.tsx`) deliberately collapses that breakdown to a single pass-rate line today — a real segmented/stacked-per-run chart would need a new or reworked component, no new backend work.
- `add-run-configurations` — **shipped**: an optional free-text `Configuration` field on `Run` (a browser/OS/device axis, same spirit as the existing free-text `Platform`/`Tags` fields on cases, deliberately not a managed taxonomy), plus `GET /plans/{planKey}/coverage-matrix` pivoting a Test Plan's runs into a case × configuration grid, and a "Coverage Matrix" section on the Test Plan detail page.
- `add-unit-test-inventory` — **shipped**: a lean `unit-test-inventory` capability, deliberately separate from the curated Suite/Case/Run model, for importing a project's *native* JUnit XML directly (no TestPulse plugin, no hand-authored `TestCase` per test) — auto-creates/updates a per-test identity plus a bounded result history, giving high-churn auto-discovered unit tests pass/fail trend visibility.

## v0.4 — Connected: "it meets your tools where they are"

- `add-jira-connector` — **shipped**. A test case or run item can link to a Jira issue key, with a working link the instant it's set (built from a Tenant-Admin-configured Jira site URL, not a connector-cached one) plus a cached summary/status kept fresh by a standalone connector (`tools/jira-connector`) — an *external* API client, not an in-process plugin, per the design decision in `openspec/changes/archive/2026-07-12-establish-architecture/design.md`. This connector talks to TestPulse over REST only (it predates `add-mcp-server` shipping); it has no need to switch, since a connector process isn't the "agent" MCP's tool surface targets.

## v0.5+ — Enterprise-curious

SAML, SCIM provisioning, advanced audit exports. Candidates for a future paid/hosted tier; the open core (including SSO) stays open.

- `add-social-login` — **pulled forward** (2026-12-23), the same way `add-project-rbac` was pulled forward from v0.2: dedicated, branded login buttons (Google and GitHub mandatory; Microsoft/Entra ID a likely third, already OIDC-compatible under the hood) alongside today's single admin-configured OIDC provider, not replacing it. This is "multiple simultaneous IdPs," which this section originally deferred to a future paid/hosted tier — reconsidered because the login experience (not enterprise directory federation) was the actual driver, and that experience benefits every self-hosted instance, not just enterprise buyers. GitHub and LinkedIn aren't spec-compliant OIDC like Google/Okta/Entra (no discovery document, no id_token) — each needs its own OAuth2 Authorization Code handling, not just another issuer registered against the existing generic-OIDC pipeline. See `add-sso-oidc` (v0.2) for the existing single-provider architecture this extends.

## Backlog — ideas not yet scheduled to a rung

Tracked as [GitHub issues labeled `backlog`](https://github.com/Barayo/TestPulse/issues?q=is%3Aissue+is%3Aopen+label%3Abacklog) (and, once set up, a Project board) rather than here — issues carry status, discussion, and links to the PRs/OpenSpec changes that eventually pick them up, which flat markdown can't. This file stays the release-ladder narrative; ideas not yet scheduled to a rung live on GitHub.

## Open questions

- Per-release cut lines are re-evaluated when each rung's OpenSpec change is proposed.
