## ADDED Requirements

### Requirement: Onboarding-dismissal state on the user record

The system SHALL track, per user account, whether that account has dismissed the first-run onboarding guide (`onboarding-guide` capability), as a nullable, server-set timestamp (`onboardingDismissedAt`). `GET /api/v1/users/me` SHALL include this field. The system SHALL provide an idempotent way for the caller to mark their own account's onboarding as dismissed, settable only to the current server time, never to a client-supplied value, and SHALL NOT change the value once already set.

#### Scenario: Dismissing for the first time sets the timestamp

- **WHEN** an authenticated user whose account has `onboardingDismissedAt` null calls the dismiss-onboarding action
- **THEN** the account's `onboardingDismissedAt` is set to the current time, and `GET /api/v1/users/me` subsequently reflects it

#### Scenario: Dismissing again is a no-op

- **WHEN** an authenticated user whose account already has `onboardingDismissedAt` set calls the dismiss-onboarding action again
- **THEN** the call succeeds without error and the existing timestamp is left unchanged
