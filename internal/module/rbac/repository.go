package rbac

import (
	"context"

	"github.com/umardev500/jnt-ops/internal/ent"
	"github.com/umardev500/jnt-ops/internal/platform/pagination"
)

// Repository provides read access to the application RBAC catalog.
type Repository interface {
	ListFeatures(context.Context, pagination.Params, *bool) ([]*ent.Feature, error)
	ListRoles(context.Context, pagination.Params, bool) ([]*ent.Role, error)
	GetRole(context.Context, int) (*ent.Role, error)
	CreateRole(context.Context, string, string) (*ent.Role, error)
	UpdateRole(context.Context, int, string, string) (*ent.Role, error)
	DeleteRole(context.Context, int) error
	SetRolePermissions(context.Context, int, []int) (*ent.Role, error)
	SetUserRoles(context.Context, int, []int) ([]*ent.Role, error)
	SetFeatureEnabled(context.Context, int, bool) (*ent.Feature, error)
	HasPermission(context.Context, int, string, string) (bool, error)
}
