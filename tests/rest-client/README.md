# REST Client requests

These requests use the VS Code REST Client extension. Start the API with `go run ./cmd/api` and make sure the configured PostgreSQL database is available. In development, startup creates the Ent schema and seeds the RBAC catalog plus a development login.

Open a `.http` file and select **Send Request** above a request. `hello.http` calls the public health and hello endpoints. `users.http` demonstrates login and user CRUD; `rbac.http` covers login, roles, permissions, user-role assignment, and feature toggling. After a clean schema reset, the seeded `users` feature, its read/create/update/delete permissions, the `admin` role, and development user have IDs `1`, `1`–`4`, `1`, and `1`. The development login is `developer` / `dev-password-change-me` by default; configure `AUTH_DEV_USER_PASSWORD` to change the password. Send the login request first in each file, and send each create request before its corresponding get/update/delete requests.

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

Authentication endpoint:

- `POST /api/auth/login` with `{"username":"developer","password":"dev-password-change-me"}` returns a bearer access token. Login uses the unique username; user email remains a separate contact field.

User endpoints:

- `GET /api/users`
- `GET /api/users/:id`
- `POST /api/users`
- `PUT /api/users/:id`
- `DELETE /api/users/:id`

All `/api` endpoints except `POST /api/auth/login` require a bearer access token. User routes also require the matching `users.read`, `users.create`, `users.update`, or `users.delete` permission. RBAC management routes require `rbac.manage`. Permission checks deny access while their feature is disabled.
