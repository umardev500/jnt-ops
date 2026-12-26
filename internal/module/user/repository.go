package user

import (
	"context"

	"github.com/umardev500/jnt-ops/internal/ent"
	"github.com/umardev500/jnt-ops/internal/platform/pagination"
)

// Repository defines the data operations used by the user service.
type Repository interface {
	Hello(context.Context) (string, error)
	List(context.Context, pagination.Params, ListFilters) ([]*ent.User, error)
	Get(context.Context, int) (*ent.User, error)
	Create(context.Context, string, string, string, *int, string, string, string, string, []int) (*ent.User, error)
	Update(context.Context, int, string, string, string, *int, string, string, string, *string) (*ent.User, error)
	Patch(context.Context, int, PatchInput) (*ent.User, error)
	UpdateProfile(context.Context, int, ProfileInput) (*ent.User, error)
	SetAvatar(context.Context, int, string) (*ent.User, error)
	SetPasswordHash(context.Context, int, string) error
	Delete(context.Context, int) error
	SoftDelete(context.Context, int, int) error
	HardDelete(context.Context, int) error
	Restore(context.Context, int) (*ent.User, error)
}
