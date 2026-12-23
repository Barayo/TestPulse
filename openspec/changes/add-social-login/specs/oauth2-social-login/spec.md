## ADDED Requirements

### Requirement: OAuth2 login against a non-OIDC provider
The system SHALL let a user authenticate via plain OAuth2 Authorization Code flow against a provider that is not spec-compliant OpenID Connect (first: GitHub, which publishes no discovery document and does not return an ID token). Such a provider's endpoints (authorization, token exchange, and profile-fetch URLs) SHALL be hardcoded per provider type, not discovered. The authorization and callback routes, state-signing, PKCE, and browser-binding cookie SHALL work identically to the `sso-oidc` capability's OIDC flow, so the two provider families are indistinguishable to an attacker and to the rest of the login pipeline. After exchanging the authorization code for an access token, the system SHALL call that provider's profile endpoint(s) to resolve a stable subject identifier and a verified email, then feed them into the exact same account-resolution logic (`sso-oidc`'s "Just-in-time user provisioning and account linking" requirement) used for OIDC logins.

#### Scenario: Successful GitHub login creates a session
- **WHEN** a user completes the OAuth2 flow against an enabled GitHub provider, and GitHub's profile endpoints return a stable user id and a verified primary email
- **THEN** a session is created and its cookie is set exactly as a password login's would be, and the browser is redirected to the app

#### Scenario: GitHub login resolves to the same account as an existing OIDC-linked identity, by verified email
- **WHEN** a person already reachable via a linked OIDC identity (e.g. Google) logs in for the first time via GitHub, and GitHub reports the same verified email
- **THEN** they are authenticated as that same existing account, a GitHub identity is additionally recorded against it, and they can subsequently log in via either provider

#### Scenario: No verified email available from GitHub is rejected
- **WHEN** GitHub's profile endpoints report no email marked as both primary and verified for the authenticating account
- **THEN** the login is rejected — an unverified or absent email is never trusted, matching the OIDC flow's equivalent rejection

#### Scenario: Tampered or expired state is rejected
- **WHEN** the callback's `state` parameter fails signature verification or its embedded expiry has passed
- **THEN** the request is rejected with `401` and no session is created

#### Scenario: A valid state without its binding cookie is rejected (login CSRF)
- **WHEN** the callback's `state` parameter is validly signed and unexpired, but the request carries no matching `state`-binding cookie
- **THEN** the request is rejected with `401` and no session is created

#### Scenario: An unknown or disabled GitHub provider is not found
- **WHEN** GitHub login is not configured, or is configured but disabled
- **THEN** the GitHub login and callback routes respond `404`

### Requirement: GitHub provider configuration has no claim-mapping fields
The system SHALL NOT expose group-claim, admin-claim-values, or Team-mapping configuration for a GitHub (or any future `oauth2-social-login`-type) provider, since these providers assert no equivalent of an OIDC group claim. A GitHub login SHALL NEVER grant `IsTenantAdmin` or add Team membership as a side effect of authenticating — those remain entirely manual for accounts reached through this provider family, exactly as they are for a directly-password-created account today.

#### Scenario: GitHub provider settings have no claim-mapping fields to configure
- **WHEN** a Tenant Admin configures a GitHub provider
- **THEN** no group-claim, admin-claim-values, or Team-mapping fields are presented or accepted for it

#### Scenario: A GitHub login never changes Tenant Admin or Team membership
- **WHEN** a user authenticates via GitHub, whether for the first time or a returning login
- **THEN** their `IsTenantAdmin` status and Team memberships are left entirely unchanged by this login
