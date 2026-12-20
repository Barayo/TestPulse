## MODIFIED Requirements

### Requirement: The response never reveals whether the account exists
The system SHALL ensure a forgot-password request's response status and
body are identical (`200`, no email sent) regardless of whether the
submitted email belongs to no account, a deactivated account, an account
whose per-email request throttle has been exhausted, or the instance has
no SMTP configured — none of these conditions, nor any combination of
them, SHALL be distinguishable from the response status or body. (Response
*timing* is a known, separate, pre-existing gap — see the standalone
timing-oracle issue — not something this requirement or this change
claims to close.)

#### Scenario: Requesting a reset for a real, active account
- **WHEN** a user submits their email to the forgot-password endpoint, and
  an active account with that email exists, and the instance has SMTP
  configured, and the per-email throttle (below) is not exhausted
- **THEN** a single-use reset token is created (expiring in 30 minutes) and
  an email containing a reset link is sent to that address

#### Scenario: The response never reveals whether the account exists
- **WHEN** a forgot-password request is submitted for an email that does
  not exist, belongs to a deactivated account, has its per-email throttle
  exhausted, or arrives while the instance has no SMTP configured
- **THEN** the response is identical (`200`) to the success case, and no
  email is sent

### Requirement: Requesting a reset is rate-limited
The system SHALL rate-limit forgot-password requests along two independent
dimensions: the requesting client (by IP) and the targeted recipient (by
normalized email address). A request SHALL only proceed to the
account lookup/email-send step if it passes both checks. The two
dimensions SHALL produce different outcomes when exhausted: the per-client
limit SHALL reject with `429` (revealing nothing about any target, since
the key is the caller's own identity); the per-email limit SHALL instead
cause the request to silently no-op exactly as if the target account did
not exist, per the enumeration-safety requirement above — a per-email
`429` would let a single caller distinguish "this target's bucket exists
and is full" from "it doesn't exist," reintroducing enumeration through
the rate limiter itself.

#### Scenario: Per-client-IP limit exceeded
- **WHEN** more than 5 forgot-password requests arrive from the same
  client within a minute (after an initial burst of 5)
- **THEN** further requests from that client are rejected with `429`

#### Scenario: Per-recipient-email limit exceeded
- **WHEN** more than 3 forgot-password requests targeting the same
  normalized email address arrive within a 10-minute window (after an
  initial burst of 1), regardless of how many distinct client IPs they
  arrive from
- **THEN** further requests targeting that email are silently no-opped —
  response `200`, no email sent — identically to a request for an email
  with no matching account

#### Scenario: The per-email limit is consumed even for nonexistent accounts
- **WHEN** repeated forgot-password requests target an email with no
  matching account
- **THEN** the per-email throttle is still consumed for that normalized
  address, so the bucket's fullness never differs between an existing and
  a nonexistent account
