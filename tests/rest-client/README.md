# REST Client requests

These requests use the VS Code REST Client extension. Start the API with `go run ./cmd/api` and make sure the configured PostgreSQL database is available. In development, startup creates the Ent schema and seeds the RBAC catalog.

Open a `.http` file and select **Send Request** above a request. `hello.http` calls the health and hello endpoints. `users.http` demonstrates user CRUD; `rbac.http` covers roles, permissions, user-role assignment, and feature toggling. After a clean schema reset, the seeded `users` feature, its read/create/update/delete permissions, the `admin` role, and development user have IDs `1`, `1`–`4`, `1`, and `1`. The user and role CRUD requests capture their new IDs from the create responses, so send each create request before its corresponding get/update/delete requests.

RBAC endpoints:

- `GET /api/rbac/features`
- `PATCH /api/rbac/features/:id` with `{"enabled":false}` or `{"enabled":true}`
- `GET /api/rbac/roles`
- `GET /api/rbac/roles/:id`
- `POST /api/rbac/roles`
- `PUT /api/rbac/roles/:id`
- `PUT /api/rbac/roles/:id/permissions` with `{"permission_ids":[...]}`; this replaces the complete permission set, and an empty list clears it.
- `DELETE /api/rbac/roles/:id`
- `PUT /api/rbac/users/:id/roles` with `{"role_ids":[...]}`; this replaces the user's complete role set, and an empty list clears it.

User endpoints:

- `GET /api/users`
- `GET /api/users/:id`
- `POST /api/users`
- `PUT /api/users/:id`
- `DELETE /api/users/:id`

RBAC endpoints currently have no authentication or authorization. `HasPermission` returns false while a feature is disabled; call it from protected feature operations when authentication is added.
