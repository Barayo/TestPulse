## ADDED Requirements

### Requirement: First-run onboarding modal

The system SHALL show an onboarding modal to any authenticated user whose account has not yet dismissed it (`onboardingDismissedAt` is null), on reaching an authenticated route. The modal SHALL NOT show on `/setup` or `/login`. The modal's content SHALL be one of exactly two tracks, selected by the account's current `isTenantAdmin` value at render time:

- **Base track (9 steps)**, shown to a non-Tenant-Admin account, in order: (1) "Welcome to TestPulse" — a project holds everything for one product or team; (2) "Organize in the Library" — the Library holds test cases in folders and suites; (3) "Bring in tests you already have" — CSV import and JUnit/pytest/Jest/Mocha result import bring existing cases/results into the Library; (4) "Run it, then track it" — Runs execute cases and Reports roll runs up into a pass-rate trend; (5) "Group runs into a release" — a Release rolls multiple test plans up into one go/no-go view; (6) "Trace coverage back to requirements" — linking requirements to cases shows what's covered; (7) "Catch the flaky ones" — flaky-case detection surfaces cases with inconsistent results across runs; (8) "Link cases to Jira" — a case or run item can link to a Jira issue; (9) "Your agents can do this too" — a scoped agent token lets an AI agent perform the same case/run/result workflow through the built-in MCP server.
- **Tenant Admin track (12 steps)**, shown to a Tenant Admin account: the same 9 steps above, in the same order, followed by 3 additional steps: (10) "Bring your team in" — inviting people and grouping them into Teams; (11) "Set who can do what" — project-scoped roles control who can do what on a project; (12) "Configure SSO & instance settings" — Tenant Admin-only instance configuration, including single sign-on providers.

Each step SHALL show its position as "STEP {n} OF {total}", where `{total}` is 9 or 12 depending on which track rendered. Every step SHALL offer a Skip control and, except the final step of whichever track rendered, a Next control; the final step's primary control SHALL read "Done" rather than "Next". A Back control SHALL be available on every step except the first.

#### Scenario: First authenticated landing shows the modal, track selected by role

- **WHEN** a non-Tenant-Admin user whose account has never dismissed onboarding reaches an authenticated route
- **THEN** the onboarding modal opens on step 1 of 9, the base track

#### Scenario: A Tenant Admin sees the extended track

- **WHEN** a Tenant Admin user whose account has never dismissed onboarding reaches an authenticated route
- **THEN** the onboarding modal opens on step 1 of 12, ending with "Configure SSO & instance settings" as step 12

#### Scenario: Already-dismissed account never sees the modal again

- **WHEN** a user whose account has already dismissed onboarding reaches any authenticated route, in any later session or on any other device
- **THEN** the onboarding modal does not open, regardless of which track it would have rendered

#### Scenario: Skipping and completing are indistinguishable outcomes

- **WHEN** a user clicks Skip on step 1, or instead clicks through to "Done" on the final step of whichever track rendered
- **THEN** both actions mark the account's onboarding as dismissed identically, and neither path is distinguishable in any later session

### Requirement: Onboarding dismissal is tracked per account, not per browser

The system SHALL persist onboarding-dismissal state server-side, keyed to the account, so that dismissing it from one browser or device prevents it from showing again on any other browser or device signed into the same account.

#### Scenario: Dismissing on one device suppresses it on another

- **WHEN** a user skips or completes onboarding on one device, then signs into the same account from a second device that has never seen the modal before
- **THEN** the onboarding modal does not open on the second device

### Requirement: Tips popover

The system SHALL offer a persistent help/tips entry point in the authenticated application header, independent of the first-run onboarding modal. Opening it SHALL show a small set of tips (icon plus short text each). The entry point SHALL show a visual indicator while at least one tip has not yet been opened/seen by the current browser, and SHALL clear that indicator once the popover has been opened.

#### Scenario: Unseen-tip indicator shows until the popover is opened

- **WHEN** a browser has never opened the tips popover
- **THEN** the header's help/tips entry point shows an indicator dot

#### Scenario: Opening the popover clears the indicator

- **WHEN** a user opens the tips popover
- **THEN** the indicator dot no longer shows for that browser, even after the popover is closed and the page is reloaded

#### Scenario: Tip-seen state does not require an account-wide guarantee

- **WHEN** a user who has already opened the tips popover on one browser signs into the same account on a different, new browser
- **THEN** the indicator dot MAY show again on the new browser — unlike onboarding dismissal, this is not required to be suppressed account-wide
