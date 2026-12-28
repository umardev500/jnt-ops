package app

import (
	"context"
	"fmt"
	"net"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/umardev500/jnt-ops/internal/config"
	"github.com/umardev500/jnt-ops/internal/ent"
	"github.com/umardev500/jnt-ops/internal/module"
	"github.com/umardev500/jnt-ops/internal/module/audit"
	"github.com/umardev500/jnt-ops/internal/module/auth"
	"github.com/umardev500/jnt-ops/internal/seed"
)

type App struct {
	Config  *config.Config
	DB      *ent.Client
	Server  *fiber.App
	auth    *auth.Module
	audit   *audit.Service
	modules []module.Module
}

const schemaCreationTimeout = 30 * time.Second

func New(cfg *config.Config, db *ent.Client, authModule *auth.Module, auditService *audit.Service, modules ...module.Module) (*App, error) {
	server := fiber.New(fiber.Config{
		AppName: cfg.App.Name,
	})

	app := &App{
		Config:  cfg,
		DB:      db,
		Server:  server,
		auth:    authModule,
		audit:   auditService,
		modules: modules,
	}

	app.RegisterRoutes()

	// Auto-create/update tables from Ent schema.
	// Use this for local development; production should use managed migrations.
	if cfg.App.Env == "development" {
		ctx, cancel := context.WithTimeout(context.Background(), schemaCreationTimeout)
		defer cancel()
		if err := db.Schema.Create(ctx); err != nil {
			_ = authModule.Close()
			_ = db.Close()
			return nil, fmt.Errorf("create database schema: %w", err)
		}
		if err := seed.SeedRBAC(ctx, db); err != nil {
			_ = authModule.Close()
			_ = db.Close()
			return nil, fmt.Errorf("seed RBAC data: %w", err)
		}
		if err := seed.SeedDevelopmentUser(ctx, db, cfg.Auth.DevUserPassword); err != nil {
			_ = authModule.Close()
			_ = db.Close()
			return nil, fmt.Errorf("seed development user: %w", err)
		}
		if err := seed.SeedSystemSettings(ctx, db, cfg.Auth.SingleSessionPerUser); err != nil {
			_ = authModule.Close()
			_ = db.Close()
			return nil, fmt.Errorf("seed system settings: %w", err)
		}
		if err := seed.SeedDevelopmentScanners(ctx, db); err != nil {
			_ = authModule.Close()
			_ = db.Close()
			return nil, fmt.Errorf("seed development scanners: %w", err)
		}
	}

	return app, nil
}

func (a *App) Start() error {
	addr := net.JoinHostPort("", a.Config.App.Port)

	return a.Server.Listen(addr)
}

func (a *App) Close() error {
	if err := a.auth.Close(); err != nil {
		return err
	}
	for _, current := range a.modules {
		if closer, ok := current.(interface{ Close() error }); ok {
			if err := closer.Close(); err != nil {
				return err
			}
		}
	}
	return a.DB.Close()
}
