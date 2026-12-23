## Context

Today's SSO (`add-sso-oidc`, shipped) assumes exactly one external identity provider per instance:

- `instance_settings` has flat `oidc_issuer`/`oidc_client_id`/`oidc_client_secret_encrypted`/`oidc_group_claim`/`oidc_admin_claim_values`/`oidc_only` columns (migration `00004_sso_oidc.sql`).
- `users` has a single `oidc_subject text UNIQUE` column.
- `server.OIDCManager` holds one `*OIDCAuthenticator` behind an `atomic.Pointer` — `Get()` returns it or `nil`.
- `Service.resolveOIDCUser` looks a user up by that one `oidc_subject` column, or links/creates by verified email.
- The login screen (`LoginPage.tsx`) renders exactly one generic "Log in with SSO" link to `/api/v1/auth/oidc/login` when `ssoEnabled` is true.
- Discovery (`oidc.NewProvider`, the `go-oidc` library) assumes the provider publishes `<issuer>/.well-known/openid-configuration` — true for Google, Microsoft/Entra, Okta, Keycloak, but **not true for GitHub**, which has no discovery document and doesn't return an ID token from its token endpoint at all.

This design replaces the single-provider model with a provider registry, while keeping every existing guarantee (verified-email account linking, JIT provisioning, claim-based Tenant Admin/Team mapping, SSO-only enforcement) per-provider instead of instance-wide.

## Goals / Non-Goals

**Goals:**
- Support several concurrently enabled login providers on one instance.
- Ship Google and GitHub as first-class, branded options. Add Microsoft/Entra ID as a third using the same OIDC path as Google.
- Preserve today's "custom OIDC" option (any spec-compliant IdP) as one provider among several, not a special case.
- An account reachable via more than one provider (e.g. signed up with Google, later also uses GitHub) resolves to the same account, via the existing verified-email-match rule, applied per login attempt regardless of which provider it came through.
- A clean migration path for any instance that already has the single legacy OIDC provider configured and users already linked to it.

**Non-Goals:**
- LinkedIn, or any other provider beyond Google/GitHub/Microsoft — explicitly out of scope (proposal.md).
- SAML, SCIM provisioning — unrelated, still on the deferred v0.5+ list.
- Letting a *signed-in* user manually link/unlink additional providers to their own account after the fact (today's linking only happens implicitly, via verified-email match at login time). Revisit if requested later.
- Changing anything about local password login.

## Decisions

### D1 — Replace the flat `instance_settings.oidc_*` columns with a `sso_providers` table

One row per configured provider: `id` (e.g. `google`, `github`, `microsoft`, or a generated id for a custom OIDC entry), `provider_type` (`oidc` | `oauth2_github`), `display_name`, `enabled`, `issuer` (OIDC only — null for GitHub), `client_id`, `client_secret_encrypted`, `group_claim`, `admin_claim_values text[]` (OIDC only — GitHub has no group/role claim to map). `instance_settings.oidc_only` becomes a plain `sso_only boolean` — instance-wide, not per-provider, since "require SSO" is a statement about password login being disabled, independent of which SSO providers happen to be enabled.

**Alternative considered**: keep one row per provider *type* with nullable OIDC-only columns in a single wide table. Rejected — `oidc_team_mappings` already references a provider's claim mapping by foreign key in spirit (today, implicitly, since there's only one provider); a real `sso_providers.id` gives `oidc_team_mappings` (and the admin-claim-values) a real foreign key instead of an implicit global assumption.

**`display_name` is editable only for a custom-OIDC provider.** Google, GitHub, and Microsoft's rows get a fixed display name tied to their `provider_type`/preset — an admin can't relabel a branded button away from matching its own logo, which would be actively misleading. Enforced server-side (reject a `display_name` on a non-custom provider's create/update), not just hidden in the UI.

### D2 — Replace `users.oidc_subject` with a `user_identities` table

`user_identities(user_id, provider_id, subject, created_at)`, unique on `(provider_id, subject)` — the same uniqueness guarantee `oidc_subject UNIQUE` gave today, now scoped per provider instead of globally (a `subject` value from Google and a numeric GitHub user ID are different namespaces and should never be compared to each other). `resolveOIDCUser`-equivalent logic becomes: look up `(provider_id, subject)` first; if not found, require a verified email and look up by email, then insert the `(user_id, provider_id, subject)` row (today's `LinkOIDCSubject`, now an insert into a table instead of a single-column update); if no existing account, JIT-provision one and insert the identity row.

**`user_identities.provider_id` is `ON DELETE CASCADE`.** Removing a `sso_providers` row deletes every `user_identities` row that referenced it — it does **not** delete, lock, or otherwise touch the `users` rows those identities belonged to, the same way disabling SSO instance-wide today doesn't delete any account. A user who only ever authenticated via the removed provider keeps their account (and any other provider identity or password they have) but loses that specific login path until the provider is reconfigured or a Tenant Admin sets them a password. This is a real, if narrow, lockout edge case (a JIT-provisioned, no-password user whose one linked identity is on the removed provider) — accepted, since it's symmetric with what already happens if an admin disables SSO entirely today, and the alternative (blocking provider removal because *someone* once used it) is a worse admin experience for no real safety gain. `oidc_team_mappings.provider_id` is `ON DELETE CASCADE` too, for the same reason — a mapping scoped to a provider that no longer exists is meaningless.

### D3 — `OIDCManager` becomes a provider-keyed registry

`server.OIDCManager.current` becomes `atomic.Pointer[map[string]*OIDCAuthenticator]` (swap the whole map on any settings change, same single-atomic-pointer-swap pattern as today — avoids partial-update races between concurrent settings saves). `Get(providerID string)` replaces `Get()`. Routes gain a path segment: `GET /api/v1/auth/oidc/{providerId}/login` and `/callback`, replacing the fixed `/api/v1/auth/oidc/login`.

### D4 — GitHub is a separate authenticator type behind the same manager

Introduce `server.OAuth2Authenticator` (bespoke OAuth2 Authorization Code, no OIDC discovery/verification) alongside `OIDCAuthenticator`, and let `OIDCManager`'s registry hold either by provider type. GitHub's known, hardcoded endpoints (`https://github.com/login/oauth/authorize`, `https://github.com/login/oauth/access_token`) need no discovery step. The callback exchanges the code for an access token, then calls `GET https://api.github.com/user` (for the numeric `id` — GitHub's stable subject) and `GET https://api.github.com/user/emails` (to find the verified primary email — GitHub's `/user` response only includes a public email if the user opted to make one public, so the dedicated emails endpoint, requiring the `user:email` scope, is the only reliable source). Feeds the exact same `service.OIDCClaims`-shaped data (subject, email, emailVerified) into the same `resolveOIDCUser` logic D2 describes — GitHub's identity resolution is identical once it has those three values, only *getting* them differs. No group/role claim equivalent — GitHub users are never auto-granted Tenant Admin or auto-added to a Team via this path (`admin_claim_values`/`group_claim` stay null for this provider type, enforced at the settings-save validation level).

**Alternative considered**: use GitHub's own OIDC-like layer via a third-party proxy or treat its OAuth2 token response as OIDC-compatible. Rejected — GitHub's token endpoint genuinely does not return an `id_token`; there's no way to make this spec-compliant-OIDC-shaped without a translation layer that adds complexity for one provider.

### D5 — Google and Microsoft/Entra ID are presets on the existing `oidc` provider type, not new code paths

Both are spec-compliant OIDC and go through the exact same `OIDCAuthenticator`/discovery/verification path today's custom-OIDC option already uses. "Preset" means the add-provider UI pre-fills `provider_type=oidc`, a known `display_name`/icon, and (Google only) a fixed `issuer` (`https://accounts.google.com`) and default scopes — the admin still supplies client ID/secret either way. **Microsoft/Entra has no single fixed issuer** (`https://login.microsoftonline.com/{tenant}/v2.0` is tenant-specific) — its preset pre-fills the icon/label/scopes and the issuer *pattern*, but the admin still supplies their tenant ID. This is a UI/preset-data distinction only; no new backend capability beyond what `oidc` providers already support.

### D6 — Login-page rendering: fetch the enabled-provider list, not one boolean pair

Today's public config read (`ssoEnabled`/`ssoOnly` booleans) becomes a list: `[{id, providerType, displayName}]` for every *enabled* provider (never leaking disabled-but-configured providers, matching today's instance-wide `ssoEnabled` leaking nothing about the issuer either), plus the existing `ssoOnly` boolean (now meaning "at least one provider is enabled and password login is disabled," instance-wide as today). `LoginPage.tsx` maps that list to one branded button per entry instead of one generic link.

## Risks / Trade-offs

- **[Risk] Existing single-provider SSO instances must not lose login access on upgrade.** → Migration Plan below converts the one existing `instance_settings.oidc_*` row (if `oidc_issuer` is non-null) into a single `sso_providers` row with a stable, predictable id, and every existing `users.oidc_subject` value into a `user_identities` row scoped to that same provider id — login continues working immediately post-migration with zero admin action required.
- **[Risk] Brand usage guidelines.** Google, GitHub, and Microsoft each publish brand/logo usage requirements for third-party "Sign in with X" buttons (exact colors, minimum padding, approved wordmark). → The visual design (human-reviewed before implementation, per the standing rule) must be built against each provider's current official brand guidelines, not freehand icon work.
- **[Trade-off] GitHub accounts can't be auto-granted Tenant Admin or auto-joined to a Team via claim mapping**, unlike OIDC providers with a group claim. Accepted — GitHub has no equivalent concept; an admin can still grant those manually after a GitHub-provisioned account's first login, the same as any password-created account today.

## Migration Plan

1. New migration: create `sso_providers` and `user_identities`; backfill `sso_providers` from `instance_settings.oidc_*` (one row, a stable generated id, `provider_type='oidc'`) if `oidc_issuer IS NOT NULL`; backfill `user_identities` from every non-null `users.oidc_subject`, pointing at that same backfilled provider id. Drop the old columns (`users.oidc_subject`, `instance_settings.oidc_*` except `oidc_only` → renamed `sso_only`) in the same migration — per this repo's migration policy, a migration file is never edited after it ships, so backfill-then-drop happens in one forward migration, not split across two.
2. `OIDCManager`/service/handlers switch to the registry model; `oidc_team_mappings` gains a `provider_id` foreign key (defaulting existing rows to the backfilled provider id).
3. Frontend: `SSOSettingsCard` becomes a provider list; `LoginPage` renders from the enabled-provider list.
4. No dual-write or feature-flag period — this ships as one coordinated change (API + migration + UI together), consistent with how `add-sso-oidc` itself shipped.

## Open Questions

- Exact scopes/claims to request from Microsoft/Entra by default (`openid email profile` matches Google/custom today — confirm Entra doesn't need `User.Read` or similar for basic profile/email, which would be a Graph API call rather than an ID-token claim).
- Whether a future "let a signed-in user link an additional provider from their own Profile page" is worth scoping into this change or deferring (currently a Non-Goal) — revisit once the base multi-provider login flow is built and real usage patterns are visible.
- **The `oidc_team_mappings` admin UI needs its own small design pass**, not just a bolt-on dropdown, once it gains a `provider_id` scope (D1) — Pepe's design mock sketched a minimal version but explicitly flagged it as mock-only/lower-fidelity (the add-row needs a provider selector populated with enabled OIDC-type providers only, since GitHub has no claim to map per D4; each existing mapping needs to show which provider it's scoped to). Treat the mock's version as a placeholder, not the signed-off design for that specific piece.
- **Microsoft's "Tenant ID" input** (admin supplies a tenant ID rather than hand-editing the tenant-templated issuer URL, per D5/Pepe's mock) is a UI convenience, not a settled backend contract — confirm the settings-save endpoint either accepts a tenant ID directly (building the issuer server-side) or the frontend builds the full issuer string before sending it; either works, but pick one before implementation starts.
