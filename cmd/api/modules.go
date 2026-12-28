package main

import (
	"github.com/umardev500/jnt-ops/internal/module"
	"github.com/umardev500/jnt-ops/internal/module/audit"
	"github.com/umardev500/jnt-ops/internal/module/overview"
	"github.com/umardev500/jnt-ops/internal/module/rbac"
	"github.com/umardev500/jnt-ops/internal/module/scanner"
	"github.com/umardev500/jnt-ops/internal/module/settings"
	"github.com/umardev500/jnt-ops/internal/module/user"
)

func provideModules(userModule *user.Module, rbacModule *rbac.Module, scannerModule *scanner.Module, settingsModule *settings.Module, overviewModule *overview.Module, auditModule *audit.Module) []module.Module {
	return []module.Module{userModule, rbacModule, scannerModule, settingsModule, overviewModule, auditModule}
}
