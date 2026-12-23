## 1. Design review gate (blocking — do not start task group 2+ until this passes)

- [ ] 1.1 Human review and explicit sign-off on Pepe's visual design for both surfaces (login screen multi-button layout, admin provider-list UI) — per AGENTS.md's standing rule, no implementation code before this.
- [ ] 1.2 Independent pre-implementation review (Jose: architecture; Luis: security) of `proposal.md`/`design.md` as written — the multi-provider data model (D1/D2), the registry swap (D3), and the GitHub-specific flow (D4) are the highest-risk decisions to catch problems in before code exists.

## 2. Database migration

- [ ] 2.1 Write migration: `sso_providers` table (id, provider_type, display_name, enabled, issuer, client_id, client_secret_encrypted, group_claim, admin_claim_values, timestamps), `user_identities` table (user_id, provider_id, subject, created_at; unique on provider_id+subject), `instance_settings.oidc_only` renamed `sso_only`, `oidc_team_mappings.provider_id` foreign key added.
- [ ] 2.2 Backfill logic in the same migration: if `instance_settings.oidc_issuer IS NOT NULL`, insert one `sso_providers` row (provider_type='oidc', a stable generated id) from the existing flat columns; insert one `user_identities` row per non-null `users.oidc_subject`, pointing at that provider id; default existing `oidc_team_mappings` rows to that provider id.
- [ ] 2.3 Drop `users.oidc_subject` and the old `instance_settings.oidc_*` columns (except the renamed `sso_only`) in this same migration file (migration-immutability policy: no follow-up edit to this file once merged).
- [ ] 2.4 Migration test: a pre-migration fixture with one legacy OIDC provider configured and two users linked to it ends up, post-migration, with a working `sso_providers` row and two correctly-linked `user_identities` rows — write this test failing first against the old schema shape, then passing after 2.1-2.3.

## 3. Backend: provider registry & settings API

- [ ] 3.1 Failing tests for provider CRUD (`apps/api/internal/store`): add/list/update/enable/disable/remove a provider; encrypted-secret-never-returned; omitted-secret-keeps-current; removing one provider doesn't touch another's config or identities.
- [ ] 3.2 Implement the store layer against `sso_providers`/`user_identities` to pass 3.1.
- [ ] 3.3 Failing tests for the settings HTTP endpoints replacing the single `PATCH /instance-settings` OIDC fields: add-provider (with live discovery validation for OIDC-type), update-provider, enable/disable, remove-provider, and the "can't disable the last enabled provider while sso_only is set" rejection (sso-oidc spec: "SSO-only enforcement").
- [ ] 3.4 Implement the handlers to pass 3.3; update `packages/shared/openapi.yaml`, run `make generate`.
- [ ] 3.5 Update `GET /api/v1/meta` to report the enabled-provider list (id, providerType, displayName) instead of the single `ssoEnabled` boolean, keeping `ssoOnly` as today.

## 4. Backend: OIDC multi-provider login flow

- [ ] 4.1 Failing tests for `OIDCManager` as a provider-keyed registry (`Get(providerID)`, atomic whole-map swap on any settings change, `nil`/not-found for an unknown or disabled id).
- [ ] 4.2 Implement the registry to pass 4.1, rebuilding on every settings change exactly as today's single-pointer swap does.
- [ ] 4.3 Failing tests for `{providerId}`-scoped login/callback routes: unknown/disabled provider 404s; state signed for one provider rejected at a different provider's callback (new sso-oidc scenario); every existing single-provider scenario (tampered state, CSRF cookie mismatch, invalid ID token) still holds per-provider.
- [ ] 4.4 Implement `GET /auth/oidc/{providerId}/login` and `/callback` to pass 4.3, reusing today's PKCE/state-signing/cookie-binding code unchanged in shape, just keyed by provider id.
- [ ] 4.5 Failing tests for account resolution across providers (`Service.resolveOIDCUser`-equivalent): first login provisions; returning login matched by (provider id, subject); verified-email links an existing local account; verified-email links a *second* provider identity to an account that already has one from a different provider; unverified email rejected (with and without a colliding account); rebinding a provider's identity to a different subject rejected.
- [ ] 4.6 Implement against `user_identities` to pass 4.5.
- [ ] 4.7 Failing + passing tests for claim-based Tenant Admin/Team mapping scoped per-provider (today's logic, keyed by provider id instead of implicitly global).

## 5. Backend: GitHub OAuth2 flow (oauth2-social-login)

- [ ] 5.1 Failing tests for `OAuth2Authenticator` (GitHub): hardcoded endpoint construction (no discovery), authorization URL building with PKCE+state, token exchange, profile-fetch (`GET /user` for subject, `GET /user/emails` for verified primary email), rejection when no verified primary email is present.
- [ ] 5.2 Implement to pass 5.1.
- [ ] 5.3 Failing tests for the GitHub login/callback routes reusing the same state-signing/cookie-binding/CSRF protections as the OIDC routes (oauth2-social-login spec scenarios), and feeding the same `resolveOIDCUser`-equivalent account-resolution path (proves GitHub-then-Google and Google-then-GitHub both link to one account by verified email).
- [ ] 5.4 Implement to pass 5.3.
- [ ] 5.5 Tests confirming a GitHub provider's settings never accept/expose group-claim, admin-claim-values, or Team-mapping fields, and that a GitHub login never changes `IsTenantAdmin` or Team membership (oauth2-social-login spec: "GitHub provider configuration has no claim-mapping fields").

## 6. Frontend

(Blocked on task group 1.1 — Pepe's design sign-off.)

- [ ] 6.1 Failing tests for `SSOSettingsCard` as a provider list: empty state (no providers), populated state (multiple providers, mixed enabled/disabled), add/edit/enable/disable/remove per provider, GitHub-type provider never showing claim-mapping fields, per the signed-off design.
- [ ] 6.2 Implement `SSOSettingsCard` to pass 6.1, per Pepe's exact copy/layout.
- [ ] 6.3 Failing tests for `LoginPage` rendering one branded action per enabled provider (Google/GitHub/Microsoft/custom), `ssoOnly` hiding the password form, zero-providers rendering unchanged from today, per the signed-off design.
- [ ] 6.4 Implement `LoginPage` to pass 6.3, including the real brand-button treatment per provider (verify each against that provider's current official brand guidelines before finalizing colors/wordmarks, per design.md's flagged risk).
- [ ] 6.5 New branded icon/button components for Google and GitHub (and Microsoft, if included this pass).

## 7. Docs & showcase

- [ ] 7.1 Update `docs/deployment.md`'s "Single sign-on" section to describe multi-provider configuration, replacing the "a Tenant Admin configures it" single-provider description.
- [ ] 7.2 Update `ROADMAP.md`'s `add-social-login` entry to reference this OpenSpec change directly once archived.
- [ ] 7.3 Sample Project showcase: exempt — this is an instance-level authentication configuration, not project-scoped data the Sample Project demonstrates (consistent with `add-sso-oidc` itself, which also took no seed.go task).

## 8. Post-implementation review gate

- [ ] 8.1 Independent post-implementation review (Jose: architecture; Luis: security) against the real diff and a real running instance — specifically the migration's backfill correctness, the per-provider state-signing isolation (4.3's new scenario), and the account-linking-across-providers logic (4.5/5.3), which is the part most likely to hide a subtle account-takeover bug if done carelessly.
- [ ] 8.2 Manual end-to-end verification against a real Google OAuth app and a real GitHub OAuth app (not just mocked discovery/tokens) before marking this done, per AGENTS.md's "automated tests passing is necessary but not sufficient" rule — this is exactly the kind of change (new external integration, real third-party redirect round trip) that needs that.
