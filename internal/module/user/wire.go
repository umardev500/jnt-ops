package user

import (
	"github.com/google/wire"
	"github.com/umardev500/jnt-ops/internal/platform/upload"
)

var ProviderSet = wire.NewSet(
	upload.NewService,
	NewRepository,
	wire.Bind(new(AvatarStorage), new(*upload.Service)),
	NewService,
	NewHandler,
	NewModule,
)
