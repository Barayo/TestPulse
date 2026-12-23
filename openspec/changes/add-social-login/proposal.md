## Why

As a user of a self-hosted TestPulse instance, when I want to log in, I want to click a single branded button for the identity provider I already use (Google, GitHub), instead of being limited to local password login or whichever single OIDC provider the Tenant Admin happened to configure for the whole instance.

Today's SSO (`add-sso-oidc`, v0.2, shipped) is **one provider per instance**: a Tenant Admin configures exactly one issuer/client ID/secret in Instance Settings, and every user sees one generic "Log in with SSO" button. This was deliberately deferred from broader "multiple simultaneous IdPs" support to a future paid/hosted tier (`ROADMAP.md`'s v0.5+ rung), but is pulled forward now (2026-12-23, #281) — the login-experience improvement benefits every self-hosted instance, not just enterprise buyers trying to federate a corporate directory.

## What Changes

- An instance can have **several concurrently enabled login providers** instead of exactly one. The login screen renders one branded button per enabled provider (plus local password login, unless SSO-only is set and at least one provider remains enabled).
- **Google** and **GitHub** ship in this change. **Microsoft/Entra ID is deliberately deferred to a follow-up** — the registry is built generically enough to add it with no new backend capability, but Luis's pre-implementation security review found Entra's "verified email" doesn't carry Google's ownership guarantee (a tenant admin can set it without proof), which this design's account-linking logic would otherwise trust equally; shipping it needs its own resolved trust decision first (design.md D5/Non-Goals). **LinkedIn is explicitly out of scope** — an unusual choice for this product's engineering/QA audience, not worth the ongoing maintenance cost.
- Today's custom "any spec-compliant OIDC IdP" option (Okta, Keycloak, a company's own Entra tenant, etc.) is preserved as one configurable entry among several, not replaced.
- **GitHub is not spec-compliant OIDC** (no discovery document, no ID token) — it needs its own OAuth2 Authorization Code flow plus a provider-specific profile-fetch call (`GET /user`, `GET /user/emails` for the verified primary email), distinct from the existing `go-oidc`-based discovery/verification pipeline Google/Microsoft/custom-OIDC share.
- **Account identity becomes multi-valued.** Today a user has at most one linked external identity (`users.oidc_subject`, a single unique column). Supporting several concurrent providers means one account can be reached via more than one linked identity (e.g. a user who first signs up with Google later also uses GitHub) — this needs a dedicated identities table, not another column on `users`. The existing link-by-verified-email behavior (`sso-oidc`'s "Just-in-time user provisioning and account linking" requirement) must hold per-provider: a verified email match links a new provider identity to an existing account rather than creating a second one, the same guarantee that exists today for the single provider case.
- Admin configuration (Instance Settings' "Single sign-on" card) changes from one static form to a **list of providers**, each independently enabled/disabled/configured, added or removed without affecting the others.
- **BREAKING**: `instance_settings.oidc_*` columns and the `users.oidc_subject` column are replaced by the new providers/identities tables (migration, not a dual-write period — see design.md for the cutover plan for any already-live SSO configuration).

## Capabilities

### New Capabilities

- `oauth2-social-login`: non-OIDC OAuth2 Authorization Code login (GitHub first) — authorization/callback flow, provider-specific profile-fetch, and the same account-resolution guarantees (verified-email linking, JIT provisioning) `sso-oidc` already provides for OIDC providers, extended to a provider type that isn't OIDC.

### Modified Capabilities

- `sso-oidc`: broadens from "exactly one configured OIDC provider" to "zero or more concurrently enabled OIDC providers," including a first-class Google preset (discovery issuer pre-filled, admin only supplies client ID/secret) alongside the existing free-form custom-issuer option. The registry is built generically enough for a Microsoft/Entra preset to slot in later (design.md D5), but that's not part of this change. Every requirement describing "the configured provider" (settings, login, JIT provisioning/account linking, claim-based Tenant Admin/Team mapping, SSO-only enforcement, login-page rendering) becomes per-provider, and the account-resolution requirement ("Just-in-time user provisioning and account linking") is broadened to match across both this capability and the new `oauth2-social-login` one, since a single account can now be reached via identities from either.

## Impact

**Backend** — `apps/api/internal/service/sso_oidc.go` (`resolveOIDCUser` becomes provider-aware), `apps/api/internal/server/oidc_manager.go` (single `atomic.Pointer[OIDCAuthenticator]` → a provider-keyed registry), `apps/api/internal/server/oidc_handlers.go` (routes gain a `{provider}` segment), `apps/api/internal/store/sso_oidc.go`, a new `apps/api/internal/server/oauth2_social_handlers.go` (or similar) for GitHub's non-OIDC flow, a new migration replacing `users.oidc_subject` and `instance_settings.oidc_*` with provider-config and linked-identity tables, `packages/shared/openapi.yaml` contract changes.

**Frontend** — `apps/web/src/components/SSOSettingsCard.tsx` (static form → provider list management), `apps/web/src/pages/LoginPage.tsx` (one generic SSO button → one branded button per enabled provider), new branded button components/icons for Google and GitHub.

**Needs a visual design reviewed by a human before any implementation** (standing rule, AGENTS.md): the login screen's new multi-button layout and the admin settings' new provider-list UI are both real UI changes, not just wiring.
