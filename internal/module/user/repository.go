package user

import (
	"context"

	"github.com/umardev500/jnt-ops/internal/platform/pagination"
)

// Repository defines the data operations used by the user service.
type Repository interface {
	Hello(context.Context) (string, error)
	List(context.Context, pagination.Params, ListFilters) ([]User, error)
	Get(context.Context, int) (User, error)
	GetPasswordHash(context.Context, int) (string, error)
	Create(context.Context, string, string, string, *int, string, string, string, string, []int) (User, error)
	Import(context.Context, []UserImportRecord) (UserImportBatch, error)
	Update(context.Context, int, string, string, string, *int, string, string, string, *string) (User, error)
	Patch(context.Context, int, PatchInput) (User, error)
	UpdateProfile(context.Context, int, ProfileInput) (User, error)
	SetAvatar(context.Context, int, string) (User, error)
	SetPasswordHash(context.Context, int, string) error
	SoftDelete(context.Context, int, int) error
	HardDelete(context.Context, int) error
	Restore(context.Context, int) (User, error)
}
