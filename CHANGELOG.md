# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/).

## [Unreleased]

### Added

- A real `RunHistorySparkline` component (actual pass rates across a
  project's last 10 runs, from the already-existing bounded run-history
  endpoint) replaces the login screen's old decorative, admittedly-fake
  `RUN_STRIP_BARS` — the same component is now also mounted on the
  authenticated project landing page's summary strip, both reading
  real data; previously the only trend visualization anywhere in the
  app was fake, on the one screen with no account to back it. No new
  backend capability — the login screen's sparkline does a real two-hop
  discovery (the public Sample Project, then its run history) via
  already-existing public endpoints. (#245)
- Suites and Library pages had a short, bounded card grid/case list sitting
  atop an otherwise-empty stretch of the page. Both now show a "recent
  activity" feed below their content, reusing the project landing page's
  existing Activity panel and audit-log feed, filtered client-side to each
  page's own entity types (suite; folder and case) — no new backend
  capability. (#247)

### Changed

- `SuiteCard` (Suites page) and `ReleaseCard` (Releases page) used a flat
  `border` + generic Tailwind `shadow-md` on hover, the one pair of cards
  the visual-elevation redesign hadn't reached yet — ported over the same
  `--elev-1`/`--elev-rim` shadow and primary-tinted hover ring every other
  card (`Card`, `ProjectLandingPanels`) already uses. (#246)

### Fixed

- `HealthRing` rendered a true 0% pass rate as a fully blank ring,
  indistinguishable from the "no runs yet" (null) state; it now gets the
  same 8% visible-minimum-sliver treatment `HealthBar`/`ProgressBar`
  already use for a true 0%. (#248)

### Changed

- `RunStatusBreakdown`'s stacked status bar only exposed per-segment detail
  through a plain browser `title` tooltip, and its legend was inert.
  Segments are now real, focusable buttons with an accessible name and a
  rich hover/focus tooltip (status, count, percentage); hovering or
  focusing a segment dims its siblings, and the legend syncs
  bidirectionally with the bar — hovering a legend row highlights its
  segment too, giving thin slivers (e.g. a 1%-wide status) an easier hit
  target than the bar alone. (#279)

### Security

- Resolved 1 moderate Dependabot alert: bumped `semver` 7.8.5 → 7.8.6,
  past the ReDoS-in-range-parsing advisory's first-patched version. (#278)
- Resolved 1 moderate Dependabot alert and 2 further high-severity
  dev-tooling advisories found via `npm audit` during the same fix:
  `postcss-selector-parser` 7.1.6 → 7.2.1 (quadratic-complexity DoS,
  #75), `ws` 7.5.13/8.22.0 → 7.5.16/8.23.4 (unbounded-pong memory
  exhaustion, #282), `parse5` 8.0.1 → 8.1.1 (surrogate-pairing DoS,
  #283). All three are build/dev-only tooling (shadcn CLI, Lighthouse,
  jsdom), not reachable from runtime user input.

## [1.0.3] - 2026-12-20

### Security

- `/auth/forgot-password` was only rate-limited per client IP; a
  distributed sender (many source IPs) could still flood one recipient's
  inbox with reset emails, costing real SMTP-provider quota once self-
  service recovery is actually configured. Added a second, independent
  throttle keyed on the normalized recipient email
  (`TESTPULSE_FORGOT_PASSWORD_EMAIL_RATE_LIMIT_PER_10MIN`/`_BURST`,
  default 3/1) — tripping it no-ops silently, matching the endpoint's
  existing enumeration-safety guarantee rather than returning `429`. (#273)
- Resolved 1 critical Dependabot alert: bumped `vite` 8.3.5 → 8.4.4,
  past the dev-server remote-code-execution advisory's first-patched
  version (8.3.7). (#276)

### Fixed

- Double-clicking "Create test case" silently created a duplicate case; the
  submit button now guards against re-entrant submits. (#264)
- ProjectsPage's status accent bar was invisible in both themes (a
  border-color class with no accompanying border-width); switched to the
  bg-fill idiom already used correctly on Suites/Releases, and added the
  missing accent to the compact list view too. (#243)
- An archived project's Library rendered its write controls (New section,
  New test case, Import) fully enabled, only rejecting a write after a full
  form fill-out; they're now disabled up front with an explanatory tooltip.
  (#265)
- The Reports page's "Compare runs" card read as an unfinished stub next to
  its fully-fleshed-out siblings; added one line of supporting copy. (#266)
- Submitting an invalid OIDC Issuer URL surfaced a raw Go dial/lookup error
  to the admin-facing form instead of a readable message. (#267)
- The Sample Project's seed data had no project that reached the "Healthy"
  (80%+) pass-rate band, since the project-level rollup aggregates across
  every run's items, not just the latest; seeded a small, separate project
  with a clean run history to demonstrate it. (#249)
- README's Configuration table had no way to discover how to log in after
  the Docker Compose quickstart; ROADMAP's release ladder and MCP
  tool-surface count were both stale. (#228, #229)

## [1.0.2] - 2026-12-09

### Security

- Resolved 3 open Dependabot alerts (1 critical, 2 moderate): bumped
  `shadcn` 4.13.0 → 4.24.1, which resolved `minimatch` past both advisories
  and `cross-spawn` past its advisory as a side effect of the same
  dependency tree update. (#261, #262)

## [1.0.1] - 2026-12-02

### Security

- Resolved 14 open Dependabot alerts (3 high, 10 moderate, 1 low):
  `react-router` 8.3.1 → 8.5.3, `hono` 4.13.14 → 4.13.23,
  `@hono/node-server` 2.1.1 → 2.1.11, and
  `github.com/go-jose/go-jose/v4` 4.1.4 → 4.1.6. (#259, #260)
- Bumped the Go toolchain 1.26.10 → 1.26.11 to clear a stdlib `net/http`
  denial-of-service advisory (GO-2026-6859).

### Added

- A "How TestPulse compares" table in the README and an `llms.txt` file at
  the repo root, to improve discoverability.
- A "Requesting a change or feature" section in CONTRIBUTING.md.

## [1.0.0] - 2026-10-21

Initial public release. Core test management domain (projects, versioned
test cases, suites, runs, execution), local auth with sessions and scoped
API tokens, SSO/OIDC, project-scoped RBAC, reporting (pass-rate trends,
flaky-case detection), an MCP server for AI agents, a Jira connector, and
structural migration importers from TestRail, Qase, Zephyr Scale, Kiwi
TCMS, Xray, and Tuskr.

[Unreleased]: https://github.com/Barayo/TestPulse/compare/v1.0.3...HEAD
[1.0.3]: https://github.com/Barayo/TestPulse/compare/v1.0.2...v1.0.3
[1.0.2]: https://github.com/Barayo/TestPulse/compare/v1.0.1...v1.0.2
[1.0.1]: https://github.com/Barayo/TestPulse/compare/v1.0.0...v1.0.1
[1.0.0]: https://github.com/Barayo/TestPulse/releases/tag/v1.0.0
