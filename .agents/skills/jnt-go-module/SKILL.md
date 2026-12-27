---
name: jnt-go-module
description: Use when scaffolding a new JNT Ops module or implementing a feature across the module's API, service, persistence, and documentation files.
---

# JNT Ops module implementation

## Module structure

- Create business modules under `internal/module/<module>`.
- Use the established files and naming from sibling modules: handler, service, repository contract, repository implementation, model, module, and Wire provider set as needed.
- Register modules through the existing application composition and Wire setup. Keep `cmd/api` as the composition root.
- Put shared infrastructure in `internal/platform`, application lifecycle in `internal/app`, Ent schema in `internal/ent/schema`, and application-owned development data in `internal/seed`.

## Feature workflow

- Trace a change through the route, handler, service, repository contract, repository implementation, DTOs, wiring, permissions, and REST Client examples that it affects.
- Match established neighboring module behavior for error types, response DTOs, dependency injection, and naming.
- Add or update RBAC seed permissions when a protected operation is introduced.
- Use the dedicated skills for layer boundaries, Ent/data lifecycle, auth, pagination, RBAC, and REST Client details rather than duplicating their rules here.
- Update `tests/rest-client/README.md` when endpoint behavior, permissions, request parameters, or response contracts change.
