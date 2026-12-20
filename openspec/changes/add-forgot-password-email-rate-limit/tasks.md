## 1. Config

- [x] 1.1 Add `TESTPULSE_FORGOT_PASSWORD_EMAIL_RATE_LIMIT_PER_10MIN` /
      `_BURST` to `apps/api/internal/config/config.go` (defaults 3 / 1),
      alongside the existing `TESTPULSE_LOGIN_RATE_LIMIT_*` vars.
- [x] 1.2 Write a failing config test asserting the defaults and that an
      explicit override is respected, then make it pass.

## 2. Per-email limiter

- [x] 2.1 Write a failing test for a normalized-email key helper
      (lowercase + trim) for the new limiter's key. Note:
      `store.Users.GetByEmailWithHash` does its own case-sensitive exact
      match with no normalization at all — this helper is new, not a
      reuse of an existing one (corrected after Jose's design-gate
      review flagged the original wording's false shared-precedent
      claim).
- [x] 2.2 Write a failing `server` package test instantiating a second
      `loginRateLimiter` keyed on normalized email (reusing the existing
      type from `ratelimit.go` — no new type), asserting it allows up to
      burst+rate requests for one email and rejects further ones within
      the window, independent of a different email's bucket. Then make it
      pass by wiring the instantiation into `mountAuth`
      (`identity_handlers.go:27`) alongside the existing per-IP
      `forgotPasswordLimiter` (line 45), threading the two new config
      values through `config.go` → `main.go` → `server.New()` the same
      way `loginRateLimitPerMinute`/`Burst` already are.

## 3. Handler wiring

- [x] 3.1 Write a failing `identity_handlers_test.go` scenario: N+1 request
      bodies targeting the same email from N+1 *different* source IPs (so
      the per-IP limiter never trips) all hit `/auth/forgot-password`;
      assert every response is `200` and that only the allowed count
      actually triggers `Service.ForgotPassword` (inject a fake
      service/mailer and assert call count, matching how `add-forgot-
      password`'s own tests already fake the mailer).
- [x] 3.2 Implement: in `h.forgotPassword`, after `decode[...]` succeeds
      and before calling `h.svc.ForgotPassword`, check the per-email
      limiter on the normalized `in.Email`; if denied, `w.WriteHeader(http
      .StatusOK)` and return without calling the service. Make 3.1 pass.
- [x] 3.3 Write a failing test asserting a request for an email with *no*
      matching account still consumes the per-email bucket (repeat enough
      times and assert the N+1th such request is still a plain `200` with
      no observable difference — this is really just confirming the
      bucket-consumption-order decision doesn't accidentally get skipped
      for nonexistent accounts). Make it pass (should already follow from
      3.2's placement, since the handler doesn't know existence at check
      time — this test is the regression guard for that invariant).

## 4. Spec-scenario coverage check

- [x] 4.1 Confirm each new/modified scenario in
      `specs/password-recovery/spec.md` maps to a test written above:
      per-client-IP limit (already covered pre-existing), per-recipient-
      email limit (2.2/3.1), bucket consumed for nonexistent accounts
      (3.3), response always `200` regardless of which condition tripped
      (3.1/3.3). Add any missing case as its own task before moving on.

## 5. Docs

- [x] 5.1 Update `docs/deployment.md`'s configuration reference table with
      the two new env vars, same row style as
      `TESTPULSE_LOGIN_RATE_LIMIT_PER_MINUTE`/`_BURST`.
- [x] 5.2 Add a line to `CHANGELOG.md` under `[Unreleased]`.

## 6. Verification

- [x] 6.1 `make test-api` (or equivalent package-scoped `go test`) green,
      including new tests above.
- [x] 6.2 `make lint` clean.
- [x] 6.3 Manually exercise against a real running instance (per AGENTS.md
      standing rule: automated tests passing is necessary but not
      sufficient) — issue several forgot-password requests for the same
      email from curl with a spoofed `Fly-Client-IP` header varying each
      time (or just confirm via unit test call counts if a local multi-IP
      exercise isn't practical), confirm the configured mailer only sends
      up to the per-email cap.
