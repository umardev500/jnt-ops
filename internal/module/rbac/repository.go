package rbac

import (
	"context"

	"github.com/umardev500/jnt-ops/internal/platform/pagination"
)

// Repository provides read access to the application RBAC catalog.
type Repository interface {
	ListPermissionKeys(context.Context) ([]string, error)
	ListFeatures(context.Context, pagination.Params, *bool) ([]Feature, error)
	ListRoles(context.Context, pagination.Params, bool, bool) ([]Role, error)
	GetRole(context.Context, int) (Role, error)
	CreateRole(context.Context, string, string) (Role, error)
	UpdateRole(context.Context, int, string, string) (Role, error)
	SoftDeleteRole(context.Context, int, int) error
	HardDeleteRole(context.Context, int) error
	RestoreRole(context.Context, int) (Role, error)
	SetRolePermissions(context.Context, int, []int) (Role, error)
	SetUserRoles(context.Context, int, []int) ([]Role, error)
	SetFeatureEnabled(context.Context, int, bool) (Feature, error)
	HasPermission(context.Context, int, string, string) (bool, error)
}
