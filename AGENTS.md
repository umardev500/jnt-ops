# Repository instructions

Use the focused skill that matches the work:

- Module boundaries and dependency design: [.agents/skills/jnt-clean-architecture/SKILL.md](.agents/skills/jnt-clean-architecture/SKILL.md)
- Module scaffolding and API implementation: [.agents/skills/jnt-go-module/SKILL.md](.agents/skills/jnt-go-module/SKILL.md)
- Ent schemas, transactions, and data lifecycle: [.agents/skills/jnt-ent-data/SKILL.md](.agents/skills/jnt-ent-data/SKILL.md)
- Authentication and protected routes: [.agents/skills/jnt-auth-api/SKILL.md](.agents/skills/jnt-auth-api/SKILL.md)
- Cursor pagination: [.agents/skills/jnt-cursor-pagination/SKILL.md](.agents/skills/jnt-cursor-pagination/SKILL.md)
- Roles, permissions, and feature access: [.agents/skills/jnt-rbac-roles/SKILL.md](.agents/skills/jnt-rbac-roles/SKILL.md)
- VS Code REST Client files: [.agents/skills/jnt-rest-client/SKILL.md](.agents/skills/jnt-rest-client/SKILL.md)

Follow user requirements and existing repository behavior when they differ from a general skill recommendation. Run `gofmt` on changed Go files. Run `go build ./...` and `git diff --check` when practical; run tests when the user requests them.
