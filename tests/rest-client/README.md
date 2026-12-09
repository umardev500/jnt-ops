# REST Client requests

These requests use the VS Code REST Client extension. Start the API with `go run ./cmd/api` and make sure the configured PostgreSQL database is available. In development, startup creates the Ent schema and seeds the RBAC catalog.

Open either `.http` file and select **Send Request** above a request. `hello.http` calls the health and hello endpoints. `rbac.http` includes requests to list features and roles, toggle a feature, create/update/delete a role, replace a role's permission set, and assign roles to a user. After a clean schema reset, the seeded users feature is ID `1`, its permissions are IDs `1` through `4` (read, create, update, delete), and the admin role is ID `1`. Copy the ID returned by the create-role request into `roleId`. The RBAC seeder does not create users, so set `userId` to an existing user ID.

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

RBAC endpoints currently have no authentication or authorization. `HasPermission` returns false while a feature is disabled; call it from protected feature operations when authentication is added.
