package auth

import (
	"context"
	"time"

	"github.com/umardev500/jnt-ops/internal/platform/pagination"
)

type Repository interface {
	FindCredentialsByUsername(context.Context, string) (UserCredentials, error)
	FindCurrentUser(context.Context, int) (CurrentUserResponse, error)
	CreateSession(context.Context, NewSession) error
	IsSessionActive(context.Context, int, string) (bool, error)
	UpdateSessionExpiry(context.Context, int, string, time.Time) error
	EndSession(context.Context, int, string, int, string) error
	ListSessions(context.Context, int, pagination.Params, SessionFilters) ([]LoginSession, error)
}
