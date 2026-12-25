# REST Client requests

These requests use the VS Code REST Client extension. Start the API with `go run ./cmd/api` and make sure the configured PostgreSQL database is available. In development, startup creates the Ent schema and seeds the RBAC catalog, a development login, and sample scanners.

Open a `.http` file and select **Send Request** above a request. `hello.http` calls the public health and hello endpoints. `overview.http` demonstrates the dashboard summary; `audit.http` queries the audit trail; `users.http` demonstrates login and user CRUD; `rbac.http` covers roles, permissions, user-role assignment, and feature toggling; `scanners.http` demonstrates scanner registration and maintenance; `scanner-history.http` demonstrates scanner transaction history. Development startup seeds three sample scanners: one available scanner with a completed use history, one in maintenance, and one marked broken. The development login is `developer` / `dev-password-change-me` by default; configure `AUTH_DEV_USER_PASSWORD` to change the password. Send the login request first in each file, and send each create request before its corresponding follow-up requests.

Development accounts for permission testing all use the configured `AUTH_DEV_USER_PASSWORD` (default `dev-password-change-me`): `developer` has the admin role, `scanner.viewer` can read scanners, `scanner.operator` can read, check out, return, and manage scanner maintenance, and `user.manager` can read and update users. Their seeded roles are additive and preserve any extra permissions already assigned in the database.

Dashboard endpoint:

- `GET /api/overview` returns user and scanner counts, active and total scanner usage records, and the five most recent scanner transactions. Requires `dashboard.read`.

Audit endpoint:

- `GET /api/audit-logs` lists authenticated write requests newest-first. Each entry records actor, action, resource, resource ID when available, method, path, response status, IP address, user agent, and timestamp. It does not store request bodies. Requires `audit.read`.
- Filters: `q` searches action, resource, and path; `resource`, `action`, `actor_id`, and `status_code` narrow results.

RBAC endpoints:

- `GET /api/rbac/features?q=...&enabled=true|false` searches feature names/descriptions and filters by feature state.
- `GET /api/rbac/roles?q=...` searches role names and descriptions.
- `GET /api/rbac/features`
- `PATCH /api/rbac/features/:id` with `{"enabled":false}` or `{"enabled":true}`
- `GET /api/rbac/roles`
- `GET /api/rbac/roles/:id`
- `POST /api/rbac/roles`
- `PUT /api/rbac/roles/:id`
- `PUT /api/rbac/roles/:id/permissions` with `{"permission_ids":[...]}`; this replaces the complete permission set, and an empty list clears it.
- `DELETE /api/rbac/roles/:id`
- `PUT /api/rbac/users/:id/roles` with `{"role_ids":[...]}`; this replaces the user's complete role set, and an empty list clears it.

Authentication endpoint:

- `POST /api/auth/login` with `{"username":"developer","password":"dev-password-change-me"}` returns a bearer access token. Login uses the unique username; user email remains a separate contact field.
- `GET /api/auth/me` returns the authenticated user's profile, assigned roles, and effective permission keys such as `users.read`. Permissions belonging to disabled features are omitted. Use this response to build frontend navigation and affordances; API routes still enforce permissions on the server.

Pagination:

- Collection endpoints accept `limit` and `cursor` query parameters. The default limit is 20 and the maximum is 100.
- Collection endpoints accept case-insensitive substring search through `q` (up to 100 characters). Search and filters are applied before pagination; pass the returned cursor unchanged while keeping the same search and filter parameters.
- Responses use `{"items":[...],"pagination":{"limit":20,"next_cursor":"...","has_more":true}}`.
- Results are newest-first. When `has_more` is true, pass `next_cursor` unchanged as the next request's `cursor`; continue until `has_more` is false.
- This contract is shared from `internal/platform/pagination` and should be used by new collection endpoints.

Scanner endpoints:

- `GET /api/scanners?q=...&status=...` searches asset tag, name, model, and serial number; `status` accepts `available`, `in_use`, `maintenance`, or `broken`.
- `GET /api/scanners/by-android-id/:androidId` returns the scanner with an exact Android ID match. Android IDs are unique when present.
- `POST /api/scanners/:id/maintenance` reports an issue, records the reporter, and atomically marks the scanner `maintenance`. Requires `scanners.maintenance`.
- `GET /api/maintenance?status=reported|in_progress|completed` lists the maintenance queue; `GET /api/scanners/:id/maintenance` shows a scanner's maintenance history. Both support `q`, pagination, and `scanners.read`.
- `PATCH /api/scanners/:id/maintenance/:maintenanceId` records `diagnosis`, `repair_notes`, `service_provider`, and `cost_cents`; move status from `reported` to `in_progress`, then to `completed`. Completion requires repair notes and returns the scanner to `available`.
- `GET /api/scanners/:id/history?q=...&user_id=...&active=true|false` searches by borrower name/username and filters by borrower or active checkout state.
- `GET /api/scanners` and `GET /api/scanners/:id` show scanner details, current user, and last user.
- `POST /api/scanners` registers a scanner with a unique asset tag and optional serial number.
- Scanner create/update also accepts `android_id`, `manufacturer`, `brand`, `model`, `device`, `product`, `android_version`, and `sdk_int`. `model` is the existing scanner model field; the added Android metadata is optional. Scanner search includes these device details.
- `PUT /api/scanners/:id` updates scanner details; `PATCH /api/scanners/:id/status` sets `available` or `broken`. Use the maintenance workflow to set a scanner to `maintenance` and return it to service.
- `PATCH /api/scanners/:id` updates only supplied detail fields, such as `{"name":"Warehouse Scanner 1 North"}`. Empty strings clear optional string fields. Omitted and null fields are ignored. Requires `scanners.update`.
- `POST /api/scanners/:id/checkout` checks out a scanner to the authenticated user; `POST /api/scanners/:id/return` returns it. Only the current borrower can return it.
- `GET /api/scanners/:id/history` lists all checkout and return records in newest-first order.
- `DELETE /api/scanners/:id` soft deletes a scanner and stores `deleted_at` and `deleted_by_id`. Soft deletion is blocked while a scanner is checked out or has active maintenance.
- `GET /api/scanners?deleted=true` lists soft deleted scanners. `PATCH /api/scanners/:id/restore` restores one and clears its deletion metadata.
- `DELETE /api/scanners/:id/hard` permanently removes a scanner. Requires `scanners.hard_delete` and is blocked when usage or maintenance history exists. The audit log records who performed this permanent deletion.

User endpoints:

- `GET /api/users?q=...&role_id=...` searches name, username, email, phone, and job title, and can filter by assigned role.
- `GET /api/users`
- `GET /api/users/:id`
- `POST /api/users`
- `PUT /api/users/:id`
- `DELETE /api/users/:id`
- User creation requires `username`, `email`, `phone`, and at least one `role_ids` value. The API generates a random temporary password and returns it once with the created user. A missing display name is filled from the username; age and other profile fields are optional.
- `PUT /api/users/me/password` lets the authenticated user replace their temporary password using `current_password` and `new_password`.
- `GET /api/users/me` returns the authenticated user's profile.
- `PUT /api/users/me/profile` updates `name`, `bio`, `phone`, and `job_title` for the authenticated user. Name is required; bio, phone, and job title can be empty.
- `PUT /api/users/me/avatar` accepts multipart form data with an `avatar` file (JPEG, PNG, or WebP, up to 5 MB). The returned `avatar_url` is directly fetchable, for example `http://localhost:3001/uploads/avatars/1/<filename>`; the app serves these files through its static `/uploads` route. Other modules can use the shared upload service with their own category, size limit, and allowed media types.

All `/api` endpoints except `POST /api/auth/login` require a bearer access token. User routes also require the matching `users.read`, `users.create`, `users.update`, or `users.delete` permission. RBAC management routes require `rbac.manage`. Permanent scanner deletion requires `scanners.hard_delete`. Permission checks deny access while their feature is disabled.
