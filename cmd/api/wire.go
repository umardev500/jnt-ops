//go:build wireinject
// +build wireinject

package main

import (
	"github.com/google/wire"
	"github.com/umardev500/jnt-ops/internal/app"
	"github.com/umardev500/jnt-ops/internal/config"
	"github.com/umardev500/jnt-ops/internal/module/audit"
	"github.com/umardev500/jnt-ops/internal/module/auth"
	"github.com/umardev500/jnt-ops/internal/module/overview"
	"github.com/umardev500/jnt-ops/internal/module/rbac"
	"github.com/umardev500/jnt-ops/internal/module/scanner"
	"github.com/umardev500/jnt-ops/internal/module/settings"
	"github.com/umardev500/jnt-ops/internal/module/user"
	"github.com/umardev500/jnt-ops/internal/platform/database"
	"github.com/umardev500/jnt-ops/internal/platform/upload"
)

var appSet = wire.NewSet(
	config.Load,
	database.NewClient,
	app.New,
)

func InitializeApp() (*app.App, error) {
	wire.Build(
		appSet,

		auth.ProviderSet,
		audit.ProviderSet,
		overview.ProviderSet,
		rbac.ProviderSet,
		scanner.ProviderSet,
		settings.ProviderSet,
		user.ProviderSet,
		wire.Bind(new(auth.PermissionChecker), new(*rbac.Service)),
		wire.Bind(new(auth.SessionPolicyProvider), new(*settings.Service)),
		wire.Bind(new(scanner.PhotoPolicy), new(*settings.Service)),
		wire.Bind(new(scanner.PhotoStorage), new(*upload.Service)),

		provideModules,
	)

	return nil, nil
}
