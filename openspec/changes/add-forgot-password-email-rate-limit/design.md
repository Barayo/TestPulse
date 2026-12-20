## Context

`add-forgot-password` already wired `/auth/forgot-password` through
`loginRateLimiter` (`apps/api/internal/server/ratelimit.go`) keyed on
client IP, same shape as login (5/min, burst 5, `TESTPULSE_LOGIN_RATE_LIMIT_*`).
That limiter is in-memory, per-process, keyed by a string — nothing about
it assumes the key is an IP. The gap it leaves: nothing stops many distinct
IPs from each individually staying under 5/min while all targeting the
same recipient, so one mailbox can still be flooded by a request pattern
spread wide enough. This matters concretely now: `testpulse.fly.dev` just
got SMTP (Resend) configured for the first time, so every match now costs
a real send against that provider's quota, not a no-op.

## Goals / Non-Goals

**Goals:**
- Bound how many reset emails any single recipient can receive in a given
  window, independent of how many source IPs the requests arrive from.
- Preserve the existing enumeration-resistance guarantee exactly: the
  `200`-always response shape must not gain a new way to distinguish
  "this email exists" from "it doesn't."
- No new dependency, no new table, no schema change — same in-memory,
  per-process shape as the existing limiter.

**Non-Goals:**
- No shared/distributed limiter store (Redis, DB-backed) — the existing
  per-IP limiter has the identical single-machine limitation
  (`ratelimit.go:17-21`); this change doesn't need to solve that any more
  than the thing it's extending already does. Fly's `min_machines_running
  = 1` makes this a non-issue today, same as it already is for the per-IP
  case.
- No change to the per-IP limiter's behavior or response (`429` stays
  exactly as-is) — this is additive.
- No user-facing indication of the per-email throttle anywhere (API
  response, UI, logs visible to the requester) — only server-side logging,
  if any, for operator visibility.

## Decisions

- **Second `loginRateLimiter` instance, keyed on normalized email, not a
  new type.** `loginRateLimiter` is already generic over its key (any
  `string`); reuse it as-is with a new key function instead of
  generalizing or renaming it. Normalization = lowercase + trim, so two
  requests differing only in case/whitespace share one bucket and can't
  evade the limiter by varying either. **Note:** this is a *new*
  normalization step for this limiter only, not a reuse of an existing
  one — `store.Users.GetByEmailWithHash` (`store/users.go:161-167`) does a
  case-sensitive exact match (`WHERE email = $1`) with no normalization at
  all, so a differently-cased request for the same real account would
  share the rate-limit bucket (correct — closes a limiter-bypass-by-casing
  gap) but still fail the actual account lookup if the stored email's
  case doesn't match (a pre-existing property of login/lookup generally,
  unrelated to and out of scope for this change).
- **Tighter default than the per-IP limiter: 3 per 10 minutes, burst 1.**
  A legitimate user who doesn't receive their email (spam folder, SMTP
  delay) retries once or twice; nothing legitimate needs more than that in
  a short window. Expressed as its own env vars,
  `TESTPULSE_FORGOT_PASSWORD_EMAIL_RATE_LIMIT_PER_10MIN` /
  `_BURST` (defaults 3 / 1) — separate from
  `TESTPULSE_LOGIN_RATE_LIMIT_PER_MINUTE`/`_BURST` since the two limiters
  protect different things (brute-force login attempts vs. a recipient's
  inbox) and an operator tuning one has no reason to need the other to
  move in lockstep.
- **Checked in the `forgotPassword` HTTP handler, right after decoding the
  body — same layer as the per-IP limiter, not inside
  `Service.ForgotPassword`.** The per-IP limiter is chi middleware because
  its key (client IP) is available before the body is parsed; the
  per-email limiter's key is the request body's `email` field, so it can't
  be chi middleware, but it can still live in `identity_handlers.go`
  itself: `h.forgotPassword` already decodes the body before calling
  `h.svc.ForgotPassword`, so the check slots in between those two lines,
  using the same normalized email the service's own lookup will use. This
  keeps `loginRateLimiter` a single reused type that only ever lives in
  `internal/server` — the `internal/service` package gains no new
  dependency and no new rate-limiting concern of its own, consistent with
  rate limiting being an HTTP-layer/infra concern everywhere else in this
  codebase.
- **Tripping the per-email limiter takes the exact same silent-no-op path
  as "account doesn't exist" — not a `429`.** This is the one place this
  change deviates from copy-pasting the per-IP pattern, and it's
  deliberate: the per-IP limiter's `429` is safe to expose because it's
  keyed on the caller's own identity (their IP), so it reveals nothing
  about any target. A `429` keyed on the *target* email would do the
  opposite — a caller from a single IP, probing many candidate emails one
  at a time, could use "did I get throttled yet" as an oracle for "have I
  already sent enough requests against a real, existing account to trip
  its bucket" (a bucket only starts filling on first real match... no —
  simpler problem: if the bucket is only created/consumed when the account
  actually exists, its mere existence after N requests leaks that the
  account exists; if it's consumed unconditionally, the signal disappears
  entirely into the existing "always 200, might-or-might-not have sent
  email" shape). So: consume the per-email bucket unconditionally for
  every request that reaches the handler with a syntactically-emailish
  string, whether or not an account exists for it, and silently no-op
  (return `200` without calling `Service.ForgotPassword` at all) if the
  bucket is exhausted — identical in outward shape to the account not
  existing — and let `ForgotPassword` itself handle the "account doesn't
  exist" no-op if the bucket allowed the request through.
- **Bucket is consumed before the existence check, every time.** Following
  from the point above: the handler calls the per-email limiter first,
  and only calls `h.svc.ForgotPassword` (which does the real
  `store.Users.GetByEmailWithHash` lookup) if it allows the request. This
  means a nonexistent email's bucket also fills up under repeated
  requests — wasted memory/bookkeeping for an attacker spraying junk
  addresses, bounded by the same `rateLimiterEvictAfter` (10 min)
  idle-eviction the per-IP limiter already uses, so it's not unbounded
  growth.

## Risks / Trade-offs

[This change does not, and cannot by itself, close an account-existence
timing oracle: `sendPasswordResetEmail` (`identity.go:342-360`)
synchronously awaits the real SMTP send for a match, versus a plain DB
miss (no send) for a non-match or a bucket-exhausted no-op (no DB call at
all) — three measurably different response-time shapes. Per Jose's and
Luis's gating review of this change, this is a *pre-existing* gap in
`add-forgot-password`'s original design, only now practically observable
since `testpulse.fly.dev` got a real SMTP provider (Resend) configured —
this change's spec delta must not claim to close it (dropped the "nor
timing" wording from the modified requirement), and the gap itself is
tracked as its own separate issue, not folded into this change's scope.]
→ Out of scope here; see the standalone issue filed for the timing oracle
itself.

[An attacker who knows a specific victim is about to request a reset
(e.g. right after triggering an "account locked" state socially, or just
opportunistically) can pre-emptively exhaust that victim's per-email
bucket (3 requests in 10 minutes) to deny them a real reset email for up
to 10 minutes — this is adversarial, not just a legitimate user's own
retry pattern tripping their own limit.] → Accepted as a deliberate
trade-off, not an oversight: a 10-minute denial window is a far smaller
blast radius than today's status quo (no per-email limit at all, so the
same attacker could flood the victim's inbox indefinitely and run up
real SMTP cost against the configured provider's quota). The victim can
still fall back to a Tenant Admin's generate-temporary-password path
(`add-update-user`) immediately, with no 10-minute wait.

[A legitimate user who genuinely needs a 4th reset email within 10 minutes
(e.g. they keep fat-fingering the new password) is silently stuck with no
feedback that anything is wrong] → Accepted: the UI already shows a
generic "if that account exists, check your email" message regardless of
outcome (`password-recovery`'s existing enumeration-safe scenario), so
this isn't a new regression in feedback quality — it's the same
"indistinguishable" UX the feature already committed to. They can still
fall back to contacting a Tenant Admin (`add-update-user`'s
generate-temporary-password path).

[Memory bound: an attacker spraying many distinct junk email strings grows
the limiter map] → Same shape and same mitigation as the existing per-IP
limiter already accepted (`rateLimiterEvictAfter`, 10-minute idle
eviction) — not a new risk class, just the same one on a second map.

[Two separate in-memory limiters (per-IP, per-email) both have to allow a
request for it to proceed — slightly more to reason about than one] →
Acceptable: each guards a genuinely different dimension (source vs.
target), and the code-level change is two independent `allow()` calls, not
new coordination logic between them.
