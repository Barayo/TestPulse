## MODIFIED Requirements

### Requirement: Tenant-Admin-configurable SSO settings
The system SHALL let a Tenant Admin configure zero or more OIDC login providers, each independently — provider type (a generic/custom OIDC issuer, a Google preset, or a Microsoft/Entra ID preset), issuer URL, client ID, client secret, an admin-claim name and matching values, a Team-claim mapping, and a per-provider enabled toggle — via dedicated endpoints to add, update, enable/disable, and remove a provider, instead of a single `PATCH /api/v1/instance-settings` governing one provider instance-wide. An instance-wide SSO-only toggle (requiring at least one enabled provider) remains on `instance_settings` as today. The client secret SHALL be encrypted at rest and SHALL NOT be returned by any read; reads SHALL instead report whether one is currently set, per provider. Saving a new or updated issuer/client ID/client secret for an OIDC-type provider SHALL validate it by performing live provider discovery before persisting anything; a discovery failure SHALL reject the request with no change to stored settings. Removing a provider SHALL remove it alone, without affecting any other configured provider or any user's already-linked identity on a *different* provider.

#### Scenario: Saving valid SSO settings persists and enables SSO
- **WHEN** a Tenant Admin submits an issuer, client ID, and client secret for a reachable, spec-compliant identity provider
- **THEN** the provider is persisted and enabled, the client secret is stored encrypted, and `GET /api/v1/meta` lists it among the enabled providers

#### Scenario: An unreachable or invalid issuer is rejected before saving
- **WHEN** a Tenant Admin submits an issuer URL that does not serve a valid OIDC discovery document
- **THEN** the request is rejected and no provider is added or changed

#### Scenario: The client secret is never returned by a read
- **WHEN** a Tenant Admin (or anyone) requests the provider list after a provider has been configured
- **THEN** the response reports that a client secret is set for that provider, but never its value

#### Scenario: Omitting the client secret on update keeps the current one
- **WHEN** a Tenant Admin updates a provider's issuer or claim-mapping fields without including a client secret in the request
- **THEN** that provider's previously-stored, encrypted client secret is left unchanged

#### Scenario: Removing one provider does not affect the others
- **WHEN** a Tenant Admin removes a configured provider while at least one other provider remains configured
- **THEN** the removed provider's settings and any identities linked to it are deleted, every other configured provider is unaffected, and users who authenticated via a different provider can still log in

#### Scenario: Disabling a provider stops new logins through it without deleting its configuration
- **WHEN** a Tenant Admin disables an enabled provider (rather than removing it)
- **THEN** that provider's login/callback routes stop accepting new logins, its configuration and any already-linked identities are retained, and it no longer appears in the enabled-provider list `GET /api/v1/meta` reports

#### Scenario: Setting a client secret without an encryption key configured is rejected
- **WHEN** a Tenant Admin submits a client secret for any provider while the instance has no `TESTPULSE_ENCRYPTION_KEY` configured
- **THEN** the request is rejected with an error naming the missing environment variable, and no settings are changed

### Requirement: OIDC login against a configured external identity provider
The system SHALL let a user authenticate via OpenID Connect Authorization Code flow with PKCE against any one of the Tenant Admin's enabled OIDC-type providers, identified by a provider id in the route. The provider's standard discovery document (`<issuer>/.well-known/openid-configuration`) SHALL be used to locate its authorization, token, and JWKS endpoints, so any spec-compliant IdP works without provider-specific code — this covers the custom-issuer option as well as the Google and Microsoft/Entra ID presets, all of which are spec-compliant OIDC. `GET /auth/oidc/{providerId}/login` SHALL redirect to that provider's authorization endpoint with a PKCE code challenge and a signed `state` value scoped to that provider id, and SHALL bind that `state` to the browser making the request via a same-named `HttpOnly` cookie set in the same response. `GET /auth/oidc/{providerId}/callback` SHALL reject the request unless the presented cookie matches the `state` query parameter, in addition to verifying the signed payload itself. Only once both checks pass SHALL it exchange the returned code for tokens, validate the ID token (issuer, audience, signature, nonce), and create a session identical in shape to a password login's session.

#### Scenario: An unknown or disabled provider id is not found
- **WHEN** a request names a provider id that is not configured, or is configured but disabled
- **THEN** `GET /auth/oidc/{providerId}/login` and `GET /auth/oidc/{providerId}/callback` respond `404`

#### Scenario: Successful OIDC login creates a session
- **WHEN** a user completes the OIDC flow with a valid ID token against any enabled OIDC-type provider
- **THEN** a session is created and its cookie is set exactly as a password login's would be, and the browser is redirected to the app

#### Scenario: Tampered or expired state is rejected
- **WHEN** the callback's `state` parameter fails signature verification or its embedded expiry has passed
- **THEN** the request is rejected with `401` and no session is created

#### Scenario: A valid state without its binding cookie is rejected (login CSRF)
- **WHEN** the callback's `state` parameter is validly signed and unexpired, but the request carries no matching `state`-binding cookie (e.g. an attacker replaying their own validly-signed `state` against a different browser)
- **THEN** the request is rejected with `401` and no session is created

#### Scenario: A valid state with a mismatched binding cookie is rejected
- **WHEN** the callback's `state` parameter is validly signed and unexpired, but the presented cookie's value does not match it
- **THEN** the request is rejected with `401` and no session is created

#### Scenario: An invalid ID token is rejected
- **WHEN** the token exchange returns an ID token with the wrong issuer, audience, or signature
- **THEN** the request is rejected with `401` and no session is created

#### Scenario: A state signed for one provider is rejected against a different provider's callback
- **WHEN** a signed `state` value generated for provider A's login flow is presented to provider B's callback route
- **THEN** the request is rejected with `401` and no session is created — a state is only ever valid for the specific provider that issued it

### Requirement: Just-in-time user provisioning and account linking
The system SHALL create a new user account automatically on a person's first successful login via any enabled provider (OIDC or `oauth2-social-login`), without requiring a Tenant Admin to have created it first. Matching a login to a TestPulse account SHALL proceed in order: by a previously-linked identity for that specific provider (provider id + subject); then, only when the login asserts a verified email, by matching email against an existing account, regardless of which provider (if any) that account was previously reached through. A login that does not assert a verified email SHALL be rejected outright — whether or not an existing account holds that email — since a provider that lets a user self-assert an arbitrary, unverified email would otherwise let an attacker provision an account under a colleague's real email address before that colleague ever uses SSO themselves. A verified-email match to an existing account SHALL link that account to the new provider identity (recording it as an additional linked identity, alongside any identity it already has for other providers) only when no identity already linked to that account for *this specific provider* points at a *different* subject; if it does, the login SHALL be rejected rather than silently rebinding. When no account holds that (verified) email at all, a new account SHALL be created with the new identity linked and no password. A JIT-provisioned account's `displayName` SHALL default the same way a Tenant-Admin-created account's does.

#### Scenario: First login for a new email provisions an account
- **WHEN** a person completes login via any enabled provider with a verified email that has no existing TestPulse account
- **THEN** a new account is created with that email, no password set, and the provider identity (provider id + subject) recorded

#### Scenario: A returning user is matched by their linked identity
- **WHEN** a person who has logged in via a given provider before logs in again via that same provider
- **THEN** they are authenticated as the same account, even if their email changed at that provider since their last login

#### Scenario: An existing local account is linked on first SSO login by verified email
- **WHEN** a person with an existing password-based TestPulse account logs in via any enabled provider using the same, verified email
- **THEN** they are authenticated as that same existing account, and that provider's identity is recorded against it

#### Scenario: A second provider links to the same account as a first, by verified email
- **WHEN** a person already reachable via a previously-linked identity on provider A logs in for the first time via provider B, using the same verified email
- **THEN** they are authenticated as that same existing account, provider B's identity is additionally recorded against it, and they can subsequently log in via either provider

#### Scenario: An unverified email colliding with an existing account is rejected
- **WHEN** a login's asserted email matches an existing account but is not verified
- **THEN** the login is rejected — no linking, and no duplicate account (email is unique per account, so a "distinct" account with the same email is not possible)

#### Scenario: An unverified email with no existing account is rejected too
- **WHEN** a login asserts an unverified email and no account holds that email yet
- **THEN** the login is rejected and no account is created — an unverified email is never trusted, whether or not it collides with an existing account

#### Scenario: Rebinding an already-linked identity to a different subject is rejected
- **WHEN** a login's verified email matches an existing account that already has an identity linked for *that same provider*, pointing at a *different* subject
- **THEN** the login is rejected and the account's existing identity for that provider is left unchanged — an identity, once linked for a given provider, is only ever linked once

### Requirement: Claim-based Tenant Admin mapping
The system SHALL grant `IsTenantAdmin` to a user, re-evaluated on every OIDC login against an enabled OIDC-type provider, when that provider has a group claim name and a set of matching admin values configured and the ID token's named claim contains one of them. This mapping is only available for OIDC-type providers with claim support (the custom-issuer, Google, and Microsoft/Entra ID options) — not for `oauth2-social-login` providers (e.g. GitHub), which have no equivalent concept and never affect `IsTenantAdmin` via login. Direct per-project role assignment that bypasses `Team` remains out of scope; project-level access via claim mapping happens only through the Team-mapping requirement below.

#### Scenario: A matching claim grants Tenant Admin
- **WHEN** an ID token's configured claim, from a provider with admin-claim mapping configured, contains one of the configured admin values
- **THEN** the authenticated user has `IsTenantAdmin: true`, whether the account was just provisioned or already existed

#### Scenario: A missing or non-matching claim does not grant admin
- **WHEN** an ID token lacks the configured claim, or its value doesn't match any configured admin value
- **THEN** the user's `IsTenantAdmin` status is unaffected by this login

#### Scenario: Losing the claim demotes on next login
- **WHEN** a user previously granted Tenant Admin via a matching claim on a given provider logs in again via that provider with an ID token that no longer contains a matching value
- **THEN** `IsTenantAdmin` is set to `false` for that account

#### Scenario: A provider with no claim-mapping support never affects Tenant Admin status
- **WHEN** a user logs in via an `oauth2-social-login` provider (e.g. GitHub), which has no claim concept at all
- **THEN** the login proceeds normally and the user's `IsTenantAdmin` status is entirely unaffected by it

### Requirement: Claim-based Team mapping
The system SHALL let a Tenant Admin configure, per OIDC-type provider with claim support, a list of {claim value, Team} pairs, matched against that provider's own configured group claim. On every login via that provider, for each configured pair whose claim value appears among the ID token's group-claim values, the user SHALL be added to that Team if not already a member. This mapping SHALL be additive only: a claim value no longer present SHALL NOT remove the user from a Team they were previously added to by this mechanism, or from any Team an admin added them to directly. `oauth2-social-login` providers (e.g. GitHub) have no claim-mapping concept and never add Team membership via login.

#### Scenario: A matching claim value adds the user to the mapped Team
- **WHEN** a Tenant Admin has mapped claim value "engineers" to Team "Platform" on a given provider, and a user's ID token from that provider includes "engineers" in its group claim
- **THEN** the user is added as a member of Team "Platform"

#### Scenario: Already being a member is a no-op
- **WHEN** a user who is already a member of a mapped Team logs in again via the same provider with the same matching claim value
- **THEN** their membership is unchanged — no duplicate membership, no error

#### Scenario: A non-matching claim value does not add Team membership
- **WHEN** a user's ID token's group claim does not include any configured mapping's claim value for that provider
- **THEN** no Team membership changes as a result of this login

#### Scenario: Losing a claim value does not remove existing Team membership
- **WHEN** a user previously added to a Team via a matching claim value on a given provider logs in again via that provider with an ID token that no longer contains that value
- **THEN** the user remains a member of that Team — this mapping never removes membership automatically

#### Scenario: Multiple mapped claim values add membership to multiple Teams
- **WHEN** a user's ID token's group claim includes values matching more than one configured mapping for that provider
- **THEN** the user is added to every matching Team

### Requirement: SSO-only enforcement
The system SHALL let a Tenant Admin disable password-based login instance-wide via the SSO-only setting, only usable while at least one login provider (OIDC-type or `oauth2-social-login`) is enabled. While enabled, `POST /auth/login` SHALL reject every request regardless of credentials, and the `password-recovery` capability's endpoints SHALL no-op the same way they already do when SMTP is unconfigured. Disabling the last remaining enabled provider while SSO-only is active SHALL be rejected, to prevent an instance from locking out every login method at once.

#### Scenario: Password login is rejected when SSO-only is enabled
- **WHEN** SSO-only is enabled and any request is made to `POST /auth/login`
- **THEN** the request is rejected with `401`, regardless of whether the submitted credentials are otherwise correct

#### Scenario: Instance metadata reflects SSO-only mode
- **WHEN** a client requests `GET /api/v1/meta` while SSO-only is enabled
- **THEN** the response reports `ssoOnly: true` and lists every currently enabled provider, so the login page can hide the password form entirely

#### Scenario: Disabling the last enabled provider while SSO-only is active is rejected
- **WHEN** a Tenant Admin attempts to disable or remove the only remaining enabled provider while SSO-only is enabled
- **THEN** the request is rejected, and both the provider and SSO-only remain enabled — the admin must disable SSO-only first

### Requirement: Login page reflects SSO configuration
The web UI's login page SHALL show one branded login action per enabled provider (OIDC-type or `oauth2-social-login`), each navigating the full page (not a fetch call) to that provider's own `/auth/{providerType}/{providerId}/login` route, whenever instance metadata reports at least one enabled provider. When `ssoOnly: true`, the password email/password form SHALL NOT render at all — only the provider actions. When no provider is enabled, the page SHALL render exactly as it does today, with no provider affordance.

#### Scenario: One or more providers configured alongside password login
- **WHEN** a user visits the login page, at least one provider is enabled, and `ssoOnly: false`
- **THEN** both the password form and one branded action per enabled provider are shown

#### Scenario: SSO-only hides the password form
- **WHEN** a user visits the login page and `ssoOnly: true`
- **THEN** only the enabled providers' branded actions are shown, with no email or password fields

#### Scenario: No provider configured shows today's page unchanged
- **WHEN** a user visits the login page and no provider is enabled
- **THEN** the page renders exactly as it does before this change, with no provider affordance

#### Scenario: Multiple enabled providers each render their own distinctly branded action
- **WHEN** a user visits the login page and both Google and GitHub are enabled
- **THEN** two distinctly branded actions are shown — one for each — and clicking either navigates to that provider's own login route
