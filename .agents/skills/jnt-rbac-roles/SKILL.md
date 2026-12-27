---
name: jnt-rbac-roles
description: Use when implementing or changing roles, permissions, feature toggles, user-role assignments, or permission guards in JNT Ops.
---

# JNT Ops RBAC conventions

## RBAC model

- Features are the application capability catalog; permissions belong to features; roles group permissions; users may have multiple roles.
- Keep feature and permission catalog seeds idempotent. Preserve administrator customizations while ensuring required seeded permissions exist.
- Use stable permission keys in the `feature.permission` form at guards, seed definitions, frontend permission responses, and REST Client docs.
- Disabled features must deny their permissions even when a role contains those permissions.
- Protect RBAC management endpoints with `rbac.manage`; protect feature endpoints with the permission matching the operation.
- Model relationship cardinality and define full-replacement versus partial-assignment semantics using the shared [Ent data lifecycle skill](../jnt-ent-data/SKILL.md). Apply that general rule to user-role and role-permission relationships.
- User creation requires one or more existing role IDs and creates the user plus role edges in one repository transaction.

## API and persistence

- Keep HTTP parsing in handlers, role/business rules in services, and Ent operations in repository implementations.
- Use Ent transactions for multi-edge updates and validate referenced IDs before applying mutations.
- Keep role and permission fields in stable snake_case response DTOs. Avoid exposing Ent entities.
- Paginated roles and features follow the shared contract in the [cursor pagination skill](../jnt-cursor-pagination/SKILL.md).
- Deletable role records follow the shared soft-delete, restore, and explicit hard-delete conventions. Do not hard-delete records that would break retained audit/history relationships.

## REST Client examples

- Keep RBAC requests in `tests/rest-client/rbac.http`, grouped with the common comment separator format.
- Include examples for feature list/search/filter, roles with and without permission edges, full role-permission replacement, role CRUD, user-role full replacement, and cursor navigation where pagination applies.
- Make examples clear whether an assignment request replaces all existing items or only adds/removes selected items.
- Capture IDs returned by create requests; do not assume database IDs except for documented seed examples.
- Include bearer tokens and use role/permission IDs from actual responses when possible.
