---
name: jnt-clean-architecture
description: Use when designing, scaffolding, or refactoring JNT Ops modules and deciding handler, service, repository, DTO, dependency, and transaction boundaries.
---

# JNT Ops clean architecture

## Dependency direction

- Keep modules under `internal/module/<module>` and separate transport, application rules, and persistence.
- The handler depends on the service. The service depends on a repository contract. The repository implementation depends on Ent and infrastructure.
- Keep dependencies pointing inward: business behavior must not depend on Fiber or generated Ent entity types.
- Compose dependencies in `cmd/api` through existing Wire provider sets.

## Layer responsibilities

- Handler: register routes, decode and parse HTTP input, call service methods, choose HTTP status codes, and map known errors.
- Service: normalize and validate input, enforce business invariants, coordinate repository calls, and map entities into response DTOs.
- Repository contract: expose only operations needed by its service. Define it in the consuming module.
- Repository implementation: use Ent for queries and persistence, own atomic database transactions, and wrap persistence errors with operation context.
- Model: define input and output DTOs with explicit JSON and validator tags. Never expose Ent entities as API responses.

## Cross-cutting rules

- Pass `context.Context` first through request-scoped operations. Do not retain request contexts.
- Put transactions around complete business operations that update multiple records or edges. Avoid splitting one invariant across handler calls.
- Use small cohesive functions and packages. Add abstractions when they express a real boundary used by the project.
- Return explicit errors; wrap with `%w` where callers need classification. Keep HTTP status mapping in handlers.
- Keep response contracts stable and update REST Client examples and docs with API changes.
- Follow Effective Go and Go Code Review Comments; format with `gofmt`.

## Module change checklist

- Trace the feature from route through handler, service, repository contract, implementation, and model.
- Add or update RBAC permissions and seeds when a route needs a permission.
- Use shared cursor pagination for collection reads.
- Add plain HTTP REST Client requests for new or changed endpoint flows.
- Run `go build ./...` and `git diff --check` when practical. Run tests when requested.
