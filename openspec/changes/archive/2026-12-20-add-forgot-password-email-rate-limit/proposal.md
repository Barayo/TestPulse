## Why

`POST /auth/forgot-password` is only rate-limited per source IP (shared
`loginRateLimiter`, default 5/min, burst 5). A distributed sender — many
source IPs, each individually staying under that cap — can still flood one
victim's inbox with reset emails, and since every match triggers a real SMTP
send, this also means unbounded consumption of the configured provider's
sending quota/cost. This is live now: `testpulse.fly.dev` just had SMTP
(Resend) configured for the first time, turning `passwordResetEnabled` on.
Filed as `#273`, board status Planned (highest priority).

## What Changes

- Add a second, independent rate-limit dimension to `forgotPassword` keyed
  on the normalized target email address, tighter than the existing per-IP
  limiter (a legitimate user essentially never needs more than one or two
  reset emails in quick succession).
- A request must pass **both** the existing per-IP limiter and the new
  per-email limiter to proceed to `Service.ForgotPassword`.
- When the per-email limiter trips, the response **stays `200`**, identical
  to every other outcome of this endpoint (unknown email, deactivated
  account, SMTP not configured, legitimate success) — the per-IP limiter's
  `429` response is a visible signal that's fine to expose (it's keyed on
  the caller's own IP, not a target), but a `429`-on-this-email signal
  would let one IP probe across many candidate emails and use the
  throttled/not-throttled distinction as a new enumeration side-channel.
  Tripping the per-email limiter instead causes `ForgotPassword` to silently
  no-op (same internal shape as "account doesn't exist").

## Capabilities

### New Capabilities
(none)

### Modified Capabilities
- `password-recovery`: adds a per-recipient-email throttle on top of the
  existing per-client-IP throttle on the forgot-password request; the
  existing "response never reveals whether the account exists" guarantee
  now also covers the per-email throttle outcome, not just unknown
  email/deactivated/no-SMTP.

## Impact

- `apps/api/internal/server/ratelimit.go` — reused as-is for the per-IP
  limiter; the new per-email limiter is a second instance of the same
  `loginRateLimiter` type (or a sibling with the same in-memory,
  per-process shape), keyed on normalized email instead of client IP.
- `apps/api/internal/server/identity_handlers.go` — the `forgotPassword`
  handler gains the per-email check right after decoding the request body
  and before calling `h.svc.ForgotPassword`, instantiated in `mountAuth`
  (`identity_handlers.go:27`) alongside the existing `forgotPasswordLimiter`
  (line 45); `identity.go`'s `Service.ForgotPassword` itself is unchanged.
  The per-IP limiter keeps producing `429` as today (unaffected); the
  per-email limiter produces a silent `200` no-op instead, from the
  handler, without ever reaching the service layer.
- `apps/api/internal/config/config.go` — two new fields
  (`ForgotPasswordEmailRateLimitPer10Min`, `..._Burst`), parsed the same
  way as the existing `LoginRateLimitPerMinute`/`_Burst` pair.
- `apps/api/cmd/testpulse-api/main.go` and `apps/api/internal/server/server.go`
  (`New()`'s signature, `server.go:34`) — thread the two new config values
  through to `mountAuth`, the same path `loginRateLimitPerMinute`/`Burst`
  already take today.
- No API contract change (`packages/shared/openapi.yaml` unaffected): the
  endpoint's response shapes are unchanged, only an additional internal
  condition is added to the existing "no-op" path.
- `docs/deployment.md`'s SMTP/rate-limit configuration reference gets a
  note about the new per-email throttle.
