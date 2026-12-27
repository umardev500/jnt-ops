---
name: jnt-ent-data
description: Use when changing Ent schemas, repository queries, database transactions, soft deletion, seeds, or migration behavior in JNT Ops.
---

# JNT Ops Ent and data lifecycle

## Ent schema workflow

- Define entities, fields, edges, indexes, and constraints under `internal/ent/schema`.
- Keep database constraints aligned with API/service validation. Use explicit uniqueness, positivity, defaults, optionality, and nillability.
- Regenerate generated code with `go generate ./internal/ent`; never hand-edit generated Ent output.
- Apply schema changes through the repository's established Ent schema/migration workflow and call out migrations required for existing databases.

## Repository behavior

- Keep Ent queries inside repository implementations. Return entities to the service layer for DTO mapping.
- Build query filters from validated pagination, search, and module filters. Use stable deterministic ordering.
- Wrap persistence failures with operation and entity context using `%w`.
- Use transactions for multi-row or multi-edge invariants. Validate referenced records in that transaction and commit only after all writes succeed.
- Use Ent predicates instead of loading broad tables into memory for filtering.

## Relationship cardinality and assignment

- Model relationships from the actual cardinality on both sides. If one entity can relate to many records and each related record can also relate to many entities, use a many-to-many edge.
- Examples: users can have many roles and roles can belong to many users; roles can have many permissions and permissions can belong to many roles.
- In Ent, define the owning `edge.To` and matching inverse `edge.From(...).Ref(...)` edges. Keep edge names explicit and consistent with the domain.
- Do not model a many-to-many assignment as one foreign-key field on either entity. Use an edge/join table and perform mutations through Ent edge APIs.
- Define the API contract for every assignment: full replacement (`PUT`) replaces the complete edge set; partial changes (`PATCH`) add or remove selected IDs and preserve all other edges.
- Validate every referenced ID exists, reject duplicate/conflicting IDs, and enforce resulting-state invariants before commit.
- Apply the entity write and edge changes in one transaction. Return the updated entity with its related items when that is part of the response contract.

## Soft deletion

- Soft deletion is the default for deletable entities in every module.
- Store nullable `deleted_at` and `deleted_by_id`; use UTC timestamps and the authenticated actor ID.
- Normal list, get, search, authentication, and relationship queries exclude deleted entities.
- Provide an explicit deleted filter for administrative inspection and restore behavior that clears both metadata fields.
- Make `DELETE /:id` soft-delete. Put permanent removal on an explicit `/hard` route behind a separate permission, with safeguards for linked records/history.
- Use lifecycle states for historical/catalog entities where deletion would undermine accountability; explain that domain choice.

## Seeds and generated data

- Keep seeds idempotent and scoped to development or application-owned catalog data.
- Preserve user-managed values and extra permission/role assignments when reconciling seed data.
- Seed accounts, role assignments, scanners, and RBAC references without relying on hard-coded sequential IDs except in clearly labeled clean-reset examples.
