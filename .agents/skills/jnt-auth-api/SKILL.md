---
name: jnt-auth-api
description: Use when implementing authentication, refresh tokens, guards, RBAC enforcement, or protected JNT Ops API routes.
---

# JNT Ops authentication and API security

## Authentication flow

- Keep authentication in `internal/module/auth`; use the auth repository for user credential/current-user reads and the auth service for login/token logic.
- Login uses the username and password. Hash stored passwords with bcrypt; never store or return plaintext passwords or password hashes.
- Access tokens are signed JWTs with issuer, subject, issued-at, expiry, and a token-use claim. Access tokens must be distinguishable from refresh tokens.
- Refresh requests must validate the refresh token and issue access credentials according to the auth contract. Never accept a refresh token as an API bearer access token.
- Keep token durations and signing configuration environment-driven through `internal/config`; update `.env.example` and validate config.
- Treat temporary passwords as one-time output. Require authenticated users to prove the current password when changing it.

## Middleware and permissions

- Keep bearer authentication middleware separate from permission guards.
- Extract claims from request context through the existing auth helper instead of decoding tokens repeatedly in handlers.
- Protect each route with the narrowest matching `feature.permission` guard. Add catalog permission seeds for new protected operations.
- Disabled features deny access even when a role has the corresponding permission.
- Return 401 for missing/invalid credentials and 403 for valid users lacking permission. Do not leak token/parser/database details.
- Exclude soft-deleted users from login, current-user resolution, and permission checks.

## Auth endpoints and REST Client

- Keep login and refresh endpoints public; protect user profile, password change, and module endpoints as defined by the route contract.
- Document request and response fields, expiry behavior, required headers, and required RBAC permissions.
- Keep examples in `tests/rest-client`; capture access and refresh tokens from named responses. Use the current returned token values in follow-up calls.
- Never add real secrets or production credentials to `.env.example` or REST Client files.
