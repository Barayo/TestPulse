# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/).

## [Unreleased]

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

[Unreleased]: https://github.com/Barayo/TestPulse/compare/v1.0.2...HEAD
[1.0.2]: https://github.com/Barayo/TestPulse/compare/v1.0.1...v1.0.2
[1.0.1]: https://github.com/Barayo/TestPulse/compare/v1.0.0...v1.0.1
[1.0.0]: https://github.com/Barayo/TestPulse/releases/tag/v1.0.0
