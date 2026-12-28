# REST Client requests

These requests use the VS Code REST Client extension. Start the API with `go run ./cmd/api` and make sure the configured PostgreSQL database is available. In development, startup creates the Ent schema and seeds the RBAC catalog, a development login, and sample scanners.

Open a `.http` file and select **Send Request** above a request. `hello.http` calls the public health and hello endpoints. `overview.http` demonstrates the dashboard summary; `audit.http` queries the audit trail; `users.http` demonstrates user CRUD and CSV import; `auth-sessions.http` demonstrates login history, logout, and admin force logout; `settings.http` demonstrates the admin login policy toggle; `rbac.http` covers roles, permissions, user-role assignment, and feature toggling; `scanners.http` demonstrates scanner inventory and usage; `scanner-maintenance.http` demonstrates maintenance tracking and status steps; `scanner-history.http` demonstrates scanner transaction history. Development startup seeds 15 sample scanners across available, in-use, maintenance, and broken states. The development login is `developer` / `dev-password-change-me` by default; configure `AUTH_DEV_USER_PASSWORD` to change the password. Send the login request first in each file, and send each create request before its corresponding follow-up requests.

Development accounts for permission testing all use the configured `AUTH_DEV_USER_PASSWORD` (default `dev-password-change-me`): `developer` has the admin role, `scanner.viewer` can read scanners, `scanner.operator` can read, check out, return, and manage scanner maintenance, and `user.manager` can read and update users. Their seeded roles are additive and preserve any extra permissions already assigned in the database.

Dashboard endpoint:

- `GET /api/overview` returns user and scanner counts, active and total scanner usage records, and the five most recent scanner transactions. Requires `dashboard.read`.

Audit endpoint:

- `GET /api/audit-logs` lists authenticated write requests newest-first. Each entry records actor, action, resource, resource ID when available, method, path, response status, IP address, user agent, and timestamp. It does not store request bodies. Requires `audit.read`.
- Filters: `q` searches action, resource, and path; `resource`, `action`, `actor_id`, and `status_code` narrow results.

RBAC endpoints:

- `GET /api/rbac/permissions` returns the sorted flat permission catalog using `feature.permission` keys, for example `users.read` and `scanners.checkout`.
- `GET /api/rbac/features?q=...&enabled=true|false` searches feature names/descriptions and filters by feature state.
- `GET /api/rbac/roles?q=...` searches role names and descriptions.
- `GET /api/rbac/features`
- `PATCH /api/rbac/features/:id` with `{"enabled":false}` or `{"enabled":true}`
- `GET /api/rbac/roles`
- `GET /api/rbac/roles/:id`
- `POST /api/rbac/roles`
- `PUT /api/rbac/roles/:id`
- `PUT /api/rbac/roles/:id/permissions` with `{"permission_ids":[...]}`; this replaces the complete permission set, and an empty list clears it.
- `DELETE /api/rbac/roles/:id` soft deletes a role and records `deleted_at` and `deleted_by_id`; `GET /api/rbac/roles?deleted=true` lists deleted roles.
- `PATCH /api/rbac/roles/:id/restore` restores a role. `DELETE /api/rbac/roles/:id/hard` permanently deletes a soft-deleted role and requires `rbac.hard_delete`.
- `PUT /api/rbac/users/:id/roles` with `{"role_ids":[...]}`; this replaces the user's complete role set, and an empty list clears it.

Authentication endpoint:

- `POST /api/auth/login` with `{"username":"developer","password":"dev-password-change-me"}` returns a bearer access token. Login uses the unique username; user email remains a separate contact field.
- Login creates a persisted session record with login time, IP address, and user agent. Tokens carry the session ID; ended or expired sessions are rejected on protected requests.
- `POST /api/auth/logout` ends the current login session. `GET /api/auth/me/sessions?limit=...&cursor=...` lists your own session history.
- `GET /api/auth/sessions?limit=...&cursor=...` lists login and logout history across all users for callers with `users.manage_sessions`. Use `active=true|false` to filter current versus ended/expired sessions, `q` to search user name, username, email, phone, or job title, and optional `user_id` to narrow to one account. Keep filters unchanged while paging. `GET /api/auth/users/:userId/sessions` lists one user's history with the same permission. Session items include a `user` summary; admin-ended sessions also include a `logged_out_by` summary, each with `id`, `name`, and `username`.
- `GET /api/auth/users/:userId/sessions?limit=...&cursor=...` lists a user's session history, and `DELETE /api/auth/users/:userId/sessions/:sessionId` force logs out an active session. Both require `users.manage_sessions`.
- The `users.manage_sessions` permission is included in the seeded admin role and is returned as `users.manage_sessions` by the flat permission catalog.
- `GET /api/settings` returns the settings catalog grouped by RBAC feature category. Settings include `updated_by_id` and an `updated_by` summary (`id`, `name`, `username`) when an account last changed the value. `GET /api/settings/session-policy` reads the login policy and `PUT /api/settings/session-policy` updates it with `{"single_session_per_user":true|false}`. Auth settings require `auth.manage`; the policy key is `auth.single_session_per_user`. Development startup seeds missing settings and preserves saved values. `PUT /api/settings/scanners/checkout_photo_required` and `PUT /api/settings/scanners/return_photo_required` accept `{"value":true|false}` and require `scanners.update`. They store the admin's checkout and return photo requirements for the scanner workflows. Settings are stored in PostgreSQL and cached in Redis; changes take effect without restarting the API. Redis must be reachable at startup.
- Protected requests check the active session in Redis. PostgreSQL stores durable login/logout history; login, logout, refresh, and admin revocation update the Redis active-session registry as session state changes.
- `AUTH_REFRESH_TOKEN_TTL` sets the rolling refresh-session lifetime. Session history is stored in the Ent `auth_sessions` table; production deployments must apply the corresponding database migration before running the updated API.
- `GET /api/auth/me` returns the authenticated user's profile, assigned roles, and effective permission keys such as `users.read`. Permissions belonging to disabled features are omitted. Use this response to build frontend navigation and affordances; API routes still enforce permissions on the server.

Pagination:

- Collection endpoints accept `limit` and `cursor` query parameters. The default limit is 20 and the maximum is 100.
- Collection endpoints accept case-insensitive substring search through `q` (up to 100 characters). Search and filters are applied before pagination; pass the returned cursor unchanged while keeping the same search and filter parameters.
- Responses use `{"items":[...],"meta":{"per_page":20,"next_cursor":"...","prev_cursor":"...","has_more":true}}`.
- Results are newest-first. Pass `next_cursor` unchanged to fetch the next page or `prev_cursor` to go back. Keep the original search and filter parameters unchanged when paging filtered results.
- This contract is shared from `internal/platform/pagination` and should be used by new collection endpoints.

Scanner endpoints:

- `GET /api/scanners?q=...&status=...` searches asset tag, name, model, and serial number; `status` accepts `available`, `in_use`, `maintenance`, or `broken`.
- `GET /api/scanners/by-android-id/:androidId` returns the scanner with an exact Android ID match. Android IDs are unique when present.
- `POST /api/scanners/:id/maintenance` reports an issue, records the reporter, and atomically marks the scanner `maintenance`. Requires `scanners.maintenance`.
- `GET /api/maintenance?status=reported|in_progress|completed` lists the maintenance queue; `GET /api/scanners/:id/maintenance` shows a scanner's maintenance history. Both support `q`, pagination, and `scanners.read`.
- `PATCH /api/scanners/:id/maintenance/:maintenanceId` records `diagnosis`, `repair_notes`, `service_provider`, and `cost_cents`; move status from `reported` to `in_progress`, then to `completed`. Completion requires repair notes and returns the scanner to `available`.
- `GET /api/scanners/history?scanner_id=...&q=...&user_id=...&active=true|false` searches transaction and borrower details and filters by scanner, borrower, or active checkout state.
- `GET /api/scanners` and `GET /api/scanners/:id` show scanner details, current user, and last user.
- `POST /api/scanners` registers a scanner with a unique asset tag and optional serial number.
- Scanner create/update also accepts `android_id`, `manufacturer`, `brand`, `model`, `device`, `product`, `android_version`, and `sdk_int`. `model` is the existing scanner model field; the added Android metadata is optional. Scanner search includes these device details.
- `PUT /api/scanners/:id` updates scanner details; `PATCH /api/scanners/:id/status` sets `available` or `broken`. Use the maintenance workflow to set a scanner to `maintenance` and return it to service.
- `PATCH /api/scanners/:id` updates only supplied detail fields, such as `{"name":"Warehouse Scanner 1 North"}`. Empty strings clear optional string fields. Omitted and null fields are ignored. Requires `scanners.update`.
- `POST /api/scanners/:id/checkout` checks out a scanner to the authenticated user; `POST /api/scanners/:id/return` returns it. Only the current borrower can return it.
- Checkout and return accept an optional multipart `photo` field containing JPEG, PNG, or WebP up to 5 MB. When `scanners.checkout_photo_required` or `scanners.return_photo_required` is enabled, the matching operation requires that photo. Transaction history returns `checkout_photo_url` and `return_photo_url` when photos were recorded. `scanners.http` demonstrates both optional-photo and required-photo flows using `scanner-photo.png`.
- `GET /api/scanners/:id/maintenance?active=true` lists that scanner's active maintenance records (`reported` and `in_progress`); `active=false` lists completed records. The optional `status` filter still selects one exact maintenance status.
- Maintenance responses include `reported_by` user details on each maintenance record and `actor` user details on each status step, alongside their existing ID fields.
- `GET /api/scanners/history` lists checkout and return records across scanners in newest-first order; use `scanner_id` to scope the same response to one scanner.
- `DELETE /api/scanners/:id` soft deletes a scanner and stores `deleted_at` and `deleted_by_id`. Soft deletion is blocked while a scanner is checked out or has active maintenance.
- `GET /api/scanners?deleted=true` lists soft deleted scanners. `PATCH /api/scanners/:id/restore` restores one and clears its deletion metadata.
- `DELETE /api/scanners/:id/hard` permanently removes a scanner. Requires `scanners.hard_delete` and is blocked when usage or maintenance history exists. The audit log records who performed this permanent deletion.

User endpoints:

- `GET /api/users?q=...&role_id=...` searches name, username, email, phone, and job title, and can filter by assigned role.
- `GET /api/users`
- `GET /api/users/:id`
- `POST /api/users`
- `POST /api/users/import` imports a CSV multipart file with `name`, `username`, `email`, `phone`, `role_names`, `age`, `bio`, and `job_title` columns. `username`, `email`, `phone`, and `role_names` are required; `role_names` accepts `|`-separated role names. Existing usernames or emails and duplicates within the CSV are skipped and returned in `skipped` with their row number and reason. New rows are created atomically; other validation or role errors fail the import without creating any new rows. The endpoint supports up to 500 users and 5 MB and returns each generated temporary password once. The `users.http` example reads `users-import.csv`; rename or remove imported accounts before replaying it.
- `PUT /api/users/:id`
- `DELETE /api/users/:id`
- User creation requires `username`, `email`, `phone`, and at least one `role_ids` value. The API generates a random temporary password and returns it once with the created user. A missing display name is filled from the username; age and other profile fields are optional.
- `PUT /api/users/me/password` lets the authenticated user replace their temporary password using `current_password` and `new_password`.
- `GET /api/users/me` returns the authenticated user's profile.
- `PUT /api/users/me/profile` updates `name`, `bio`, `phone`, and `job_title` for the authenticated user. Name is required; bio, phone, and job title can be empty.
- `PUT /api/users/me/avatar` accepts multipart form data with an `avatar` file (JPEG, PNG, or WebP, up to 5 MB). The returned `avatar_url` is directly fetchable, for example `http://localhost:3001/uploads/avatars/1/<filename>`; the app serves these files through its static `/uploads` route. Other modules can use the shared upload service with their own category, size limit, and allowed media types.

All `/api` endpoints except `POST /api/auth/login` and `POST /api/auth/refresh` require a bearer access token. User routes also require the matching `users.read`, `users.create`, `users.update`, `users.delete`, or `users.manage_sessions` permission. RBAC management routes require `rbac.manage`. Permanent scanner deletion requires `scanners.hard_delete`. Permission checks deny access while their feature is disabled.
