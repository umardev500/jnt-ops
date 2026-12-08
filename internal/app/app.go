package app

import (
	"context"
	"fmt"

	"github.com/gofiber/fiber/v3"
	"github.com/umardev500/jnt-ops/internal/config"
	"github.com/umardev500/jnt-ops/internal/ent"
)

type App struct {
	Config *config.Config
	DB     *ent.Client
	Server *fiber.App
}

func New(cfg *config.Config, db *ent.Client) (*App, error) {
	server := fiber.New(fiber.Config{
		AppName: cfg.App.Name,
	})

	app := &App{
		Config: cfg,
		DB:     db,
		Server: server,
	}

	app.RegisterRoutes()

	// Auto-create/update tables from Ent schema.
	// Use this for local development; production should use managed migrations.
	if cfg.App.Env == "development" {
		if err := db.Schema.Create(context.Background()); err != nil {
			_ = db.Close()
			return nil, fmt.Errorf("create database schema: %w", err)
		}
	}

	return app, nil
}

func (a *App) Start() error {
	addr := fmt.Sprintf(":%d", a.Config.App.Port)

	return a.Server.Listen(addr)
}

func (a *App) Close() error {
	return a.DB.Close()
}
