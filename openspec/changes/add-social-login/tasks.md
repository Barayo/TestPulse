## 1. Design review gate

- [x] 1.1 Human review and explicit sign-off on Pepe's visual design for both surfaces (login screen multi-button layout, admin provider-list UI) — mock: https://claude.ai/code/artifact/6fea4cfb-f4a0-427d-b780-43c928f2d09f. Approved; four of Pepe's flagged findings resolved into design.md (FK cascade behavior, display-name editability), two genuinely deferred (Team-mapping UI, left as an Open Question — low stakes with only Google claim-capable in this pass).
- [x] 1.2 Independent pre-implementation review (Jose: architecture; Luis: security) of `proposal.md`/`design.md`. **Verdict: proceed with fixes** — both independently found the same blocking gap (state-signing had no provider binding, meaning a state minted for one provider's flow would also verify at a different provider's callback — contradicted the spec's own new scenario). Luis additionally found a missing DB constraint enabling a TOCTOU race on identity-linking, and — the most consequential finding — that Microsoft/Entra's "verified email" doesn't carry Google's ownership guarantee (the "nOAuth" class), so Microsoft is deferred out of this pass entirely rather than shipped as an equally-trusted preset. All findings resolved into `design.md` (D1-D5, Risks) and reflected below. **This task group is no longer blocking — implementation may proceed.**

## 2. Database migration

- [ ] 2.1 Write migration: `sso_providers` table (`id text` PRIMARY KEY — fixed `google`/`github`/`legacy-oidc`, or a generated slug for a custom entry, per design.md D1; provider_type, display_name, enabled, issuer, client_id, client_secret_encrypted, group_claim, admin_claim_values, timestamps), `user_identities` table (user_id, provider_id, subject, created_at; **`UNIQUE(provider_id, subject)` AND `UNIQUE(user_id, provider_id)`** — both constraints, per design.md D2/Luis's review), `instance_settings.oidc_only` renamed `sso_only`, `oidc_team_mappings.provider_id` foreign key added (`ON DELETE CASCADE`).
- [ ] 2.2 Backfill logic in the same migration: if `instance_settings.oidc_issuer IS NOT NULL`, insert one `sso_providers` row with the fixed id `legacy-oidc` (provider_type='oidc') from the existing flat columns; insert one `user_identities` row per non-null `users.oidc_subject`, pointing at `legacy-oidc`; default existing `oidc_team_mappings` rows to `legacy-oidc`.
- [ ] 2.3 Drop `users.oidc_subject` and the old `instance_settings.oidc_*` columns (except the renamed `sso_only`) in this same migration file (migration-immutability policy: no follow-up edit to this file once merged).
- [ ] 2.4 Migration test: a pre-migration fixture with one legacy OIDC provider configured and two users linked to it ends up, post-migration, with a working `sso_providers` row (id `legacy-oidc`) and two correctly-linked `user_identities` rows — write this test failing first against the old schema shape, then passing after 2.1-2.3.

## 3. Backend: provider registry & settings API

- [ ] 3.1 Failing tests for provider CRUD (`apps/api/internal/store`): add/list/update/enable/disable/remove a provider; encrypted-secret-never-returned; omitted-secret-keeps-current; removing one provider doesn't touch another's config or identities; **GitHub's client secret round-trips through the same `oidc_secret.go` encrypt/decrypt functions as an OIDC provider's** (per Luis's review — don't let a new provider type reimplement secret handling); `display_name` rejected on a non-custom provider's create/update (design.md D1).
- [ ] 3.2 Implement the store layer against `sso_providers`/`user_identities` to pass 3.1.
- [ ] 3.3 Failing tests for the settings HTTP endpoints replacing the single `PATCH /instance-settings` OIDC fields: add-provider (with live discovery validation for OIDC-type), update-provider, enable/disable, remove-provider, and the "can't disable the last enabled provider while sso_only is set" rejection (sso-oidc spec: "SSO-only enforcement").
- [ ] 3.4 Implement the handlers to pass 3.3; update `packages/shared/openapi.yaml`, run `make generate`.
- [ ] 3.5 Update `GET /api/v1/meta` to report the enabled-provider list (id, providerType, displayName) instead of the single `ssoEnabled` boolean, keeping `ssoOnly` as today.

## 4. Backend: OIDC multi-provider login flow

- [ ] 4.1 Failing tests for `OIDCManager` as a provider-keyed registry: two typed maps (`oidcAuthenticators`, `oauth2Authenticators`), each behind its own atomic pointer, `GetOIDC(id)`/`GetOAuth2(id)` accessors — **not** an `any`-keyed map with a type switch (design.md D3/Jose's review). Atomic whole-map swap on any settings change; `nil`/not-found for an unknown or disabled id.
- [ ] 4.2 Implement the registry to pass 4.1.
- [ ] 4.3 Failing tests for `{providerId}`-scoped login/callback routes: unknown/disabled provider 404s; **a state signed for provider A is rejected with 401 at provider B's callback, before any network call** (the blocking finding from both Jose's and Luis's review — `oidcStatePayload` gains a `ProviderID` field, checked against the route param); every existing single-provider scenario (tampered state, CSRF cookie mismatch, invalid ID token) still holds per-provider.
- [ ] 4.4 Implement `GET /auth/oidc/{providerId}/login` and `/callback` to pass 4.3 — extend `oidcStatePayload`/`signOIDCState`/`verifyOIDCState` with the provider-id binding (design.md D3), reusing today's PKCE/cookie-binding code otherwise unchanged in shape.
- [ ] 4.5 Failing tests for account resolution across providers (`Service.resolveOIDCUser`-equivalent): first login provisions; returning login matched by (provider id, subject); verified-email links an existing local account; verified-email links a *second* provider identity to an account that already has one from a different provider; unverified email rejected (with and without a colliding account); rebinding a provider's identity to a different subject rejected; **concurrent logins through the same provider for the same user never produce two different-subject identities** (exercises the `UNIQUE(user_id, provider_id)` constraint from 2.1).
- [ ] 4.6 Implement against `user_identities` to pass 4.5 — link via `INSERT ... ON CONFLICT (user_id, provider_id) DO NOTHING` + rows-affected check (design.md D2/Luis's review), not a plain check-then-insert.
- [ ] 4.7 Failing + passing tests for claim-based Tenant Admin/Team mapping scoped per-provider (today's logic, keyed by provider id instead of implicitly global). Google is the only shipping provider with claim support this pass.

## 5. Backend: GitHub OAuth2 flow (oauth2-social-login)

- [ ] 5.1 Failing tests for `OAuth2Authenticator` (GitHub): hardcoded endpoint construction (no discovery), authorization URL building with PKCE+state (including the same `ProviderID`-bound state payload as 4.3/4.4), token exchange, profile-fetch (`GET /user` for subject, `GET /user/emails` for verified primary email), rejection when no verified primary email is present, client secret round-trips through the same encryption path as 3.1 asserts for OIDC providers.
- [ ] 5.2 Implement to pass 5.1. Doc-comment on `OAuth2Authenticator` noting GitHub's PKCE is best-effort, not enforced by GitHub itself — the signed, provider-bound, cookie-bound state is the real CSRF/replay defense here (design.md D4/Luis's review).
- [ ] 5.3 Failing tests for the GitHub login/callback routes reusing the same state-signing/cookie-binding/CSRF protections as the OIDC routes (oauth2-social-login spec scenarios), and feeding the same `resolveOIDCUser`-equivalent account-resolution path (proves GitHub-then-Google and Google-then-GitHub both link to one account by verified email).
- [ ] 5.4 Implement to pass 5.3.
- [ ] 5.5 Tests confirming a GitHub provider's settings never accept/expose group-claim, admin-claim-values, or Team-mapping fields, and that a GitHub login never changes `IsTenantAdmin` or Team membership (oauth2-social-login spec: "GitHub provider configuration has no claim-mapping fields").

## 6. Frontend

(Blocked on task group 1.1 — now satisfied, Pepe's design is signed off.)

- [ ] 6.1 Failing tests for `SSOSettingsCard` as a provider list: empty state (no providers), populated state (multiple providers, mixed enabled/disabled), add/edit/enable/disable/remove per provider, GitHub-type provider never showing claim-mapping fields, per the signed-off design. Google and GitHub only — no Microsoft entry in the add-provider type picker this pass (design.md D5/Non-Goals).
- [ ] 6.2 Implement `SSOSettingsCard` to pass 6.1, per Pepe's exact copy/layout. **Remove-provider confirm dialog additionally warns when removing a provider that granted Tenant Admin to at least one currently-admin user**, naming the count (design.md Risks — Tenant Admin status isn't auto-revoked when its granting provider is removed; this makes it a visible decision).
- [ ] 6.3 Failing tests for `LoginPage` rendering one branded action per enabled provider (Google/GitHub/custom — Microsoft deferred, design.md D5/Non-Goals), `ssoOnly` hiding the password form, zero-providers rendering unchanged from today, per the signed-off design.
- [ ] 6.4 Implement `LoginPage` to pass 6.3, including the real brand-button treatment per provider (verify each against that provider's current official brand guidelines before finalizing colors/wordmarks, per design.md's flagged risk).
- [ ] 6.5 New branded icon/button components for Google and GitHub (Microsoft deferred — design.md D5/Non-Goals).

## 7. Docs & showcase

- [ ] 7.1 Update `docs/deployment.md`'s "Single sign-on" section to describe multi-provider configuration, replacing the "a Tenant Admin configures it" single-provider description.
- [ ] 7.2 Update `ROADMAP.md`'s `add-social-login` entry to reference this OpenSpec change directly once archived, and note Microsoft/Entra as a separate, not-yet-scheduled follow-up.
- [ ] 7.3 Sample Project showcase: exempt — this is an instance-level authentication configuration, not project-scoped data the Sample Project demonstrates (consistent with `add-sso-oidc` itself, which also took no seed.go task).

## 8. Post-implementation review gate

- [ ] 8.1 Independent post-implementation review (Jose: architecture; Luis: security) against the real diff and a real running instance — specifically the migration's backfill correctness, the per-provider state-signing isolation (4.3), the `UNIQUE(user_id, provider_id)`-backed linking logic (4.5/4.6), and the account-linking-across-providers logic (4.5/5.3), which is the part most likely to hide a subtle account-takeover bug if done carelessly.
- [ ] 8.2 Manual end-to-end verification against a real Google OAuth app and a real GitHub OAuth app (not just mocked discovery/tokens) before marking this done, per AGENTS.md's "automated tests passing is necessary but not sufficient" rule — this is exactly the kind of change (new external integration, real third-party redirect round trip) that needs that.
