## ADDED Requirements

### Requirement: Persistent help/tips entry point in the header

The web UI's persistent authenticated header SHALL include a help/tips icon alongside the existing admin/user menu entries, present on every authenticated page regardless of project context. Activating it SHALL open the tips popover (`onboarding-guide` capability) without navigating away from the current page.

#### Scenario: Help icon is present across pages

- **WHEN** an authenticated user navigates between a project's Library, Suites, Runs, and Reports pages
- **THEN** the same help/tips icon remains visible in the header on every one of those pages
