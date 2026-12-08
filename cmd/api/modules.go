package main

import (
	"github.com/umardev500/jnt-ops/internal/module"
	"github.com/umardev500/jnt-ops/internal/module/user"
)

func provideModules(
	userModule *user.Module,
) []module.Module {
	return []module.Module{
		userModule,
	}
}
