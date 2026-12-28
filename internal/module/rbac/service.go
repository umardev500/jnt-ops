package rbac

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/umardev500/jnt-ops/internal/platform/pagination"
)

var (
	ErrInvalidInput       = errors.New("invalid RBAC input")
	ErrPermissionNotFound = errors.New("one or more permissions do not exist")
	ErrRoleNotFound       = errors.New("one or more roles do not exist")
)

var rbacValidator = validator.New()

type Service struct {
	repository Repository
}

func NewService(repository Repository) *Service {
	return &Service{repository: repository}
}

func (s *Service) ListPermissionKeys(ctx context.Context) (PermissionCatalog, error) {
	permissions, err := s.repository.ListPermissionKeys(ctx)
	if err != nil {
		return PermissionCatalog{}, fmt.Errorf("list RBAC permission keys: %w", err)
	}
	return PermissionCatalog{Permissions: permissions}, nil
}

func (s *Service) ListFeatures(ctx context.Context, page pagination.Params, enabled *bool) (pagination.CursorPage[Feature], error) {
	features, err := s.repository.ListFeatures(ctx, page, enabled)
	if err != nil {
		return pagination.CursorPage[Feature]{}, fmt.Errorf("list RBAC features: %w", err)
	}

	return pagination.BuildCursor(features, page, func(feature Feature) int { return feature.ID }), nil
}

func (s *Service) ListRoles(ctx context.Context, page pagination.Params, includePermissions, deleted bool) (pagination.CursorPage[Role], error) {
	roles, err := s.repository.ListRoles(ctx, page, includePermissions, deleted)
	if err != nil {
		return pagination.CursorPage[Role]{}, fmt.Errorf("list RBAC roles: %w", err)
	}

	return pagination.BuildCursor(roles, page, func(role Role) int { return role.ID }), nil
}

func (s *Service) GetRole(ctx context.Context, id int) (Role, error) {
	if id <= 0 {
		return Role{}, fmt.Errorf("%w: role id must be positive", ErrInvalidInput)
	}
	role, err := s.repository.GetRole(ctx, id)
	if err != nil {
		return Role{}, fmt.Errorf("get RBAC role %d: %w", id, err)
	}
	return role, nil
}

func (s *Service) CreateRole(ctx context.Context, input RoleInput) (Role, error) {
	if err := validateRoleInput(&input); err != nil {
		return Role{}, err
	}
	role, err := s.repository.CreateRole(ctx, input.Name, input.Description)
	if err != nil {
		return Role{}, fmt.Errorf("create RBAC role: %w", err)
	}
	return role, nil
}

func (s *Service) UpdateRole(ctx context.Context, id int, input RoleInput) (Role, error) {
	if id <= 0 {
		return Role{}, fmt.Errorf("%w: role id must be positive", ErrInvalidInput)
	}
	if err := validateRoleInput(&input); err != nil {
		return Role{}, err
	}
	role, err := s.repository.UpdateRole(ctx, id, input.Name, input.Description)
	if err != nil {
		return Role{}, fmt.Errorf("update RBAC role: %w", err)
	}
	return role, nil
}

func validateRoleInput(input *RoleInput) error {
	input.Name = strings.TrimSpace(input.Name)
	input.Description = strings.TrimSpace(input.Description)
	if err := rbacValidator.Struct(input); err != nil {
		return fmt.Errorf("%w: role name must contain 2 to 80 characters and description must not exceed 500 characters", ErrInvalidInput)
	}
	return nil
}

func (s *Service) DeleteRole(ctx context.Context, id, actorID int) error {
	if id <= 0 {
		return fmt.Errorf("%w: role id must be positive", ErrInvalidInput)
	}
	if actorID <= 0 {
		return fmt.Errorf("%w: actor id must be positive", ErrInvalidInput)
	}
	if err := s.repository.SoftDeleteRole(ctx, id, actorID); err != nil {
		return fmt.Errorf("delete RBAC role: %w", err)
	}
	return nil
}

func (s *Service) HardDeleteRole(ctx context.Context, id int) error {
	if id <= 0 {
		return fmt.Errorf("%w: role id must be positive", ErrInvalidInput)
	}
	if err := s.repository.HardDeleteRole(ctx, id); err != nil {
		return fmt.Errorf("hard delete RBAC role: %w", err)
	}
	return nil
}

func (s *Service) RestoreRole(ctx context.Context, id int) (Role, error) {
	if id <= 0 {
		return Role{}, fmt.Errorf("%w: role id must be positive", ErrInvalidInput)
	}
	role, err := s.repository.RestoreRole(ctx, id)
	if err != nil {
		return Role{}, fmt.Errorf("restore RBAC role: %w", err)
	}
	return role, nil
}

func (s *Service) SetRolePermissions(ctx context.Context, id int, permissionIDs []int) (Role, error) {
	if id <= 0 {
		return Role{}, fmt.Errorf("%w: role id must be positive", ErrInvalidInput)
	}
	if err := validatePermissionIDs(permissionIDs); err != nil {
		return Role{}, err
	}
	role, err := s.repository.SetRolePermissions(ctx, id, permissionIDs)
	if err != nil {
		return Role{}, fmt.Errorf("set RBAC role permissions: %w", err)
	}
	return role, nil
}

func (s *Service) SetUserRoles(ctx context.Context, userID int, roleIDs []int) ([]Role, error) {
	if userID <= 0 {
		return nil, fmt.Errorf("%w: user id must be positive", ErrInvalidInput)
	}
	if err := validateIDs(roleIDs, "role"); err != nil {
		return nil, err
	}
	roles, err := s.repository.SetUserRoles(ctx, userID, roleIDs)
	if err != nil {
		return nil, fmt.Errorf("set roles for user %d: %w", userID, err)
	}
	return roles, nil
}

func (s *Service) SetFeatureEnabled(ctx context.Context, id int, enabled bool) (Feature, error) {
	if id <= 0 {
		return Feature{}, fmt.Errorf("%w: feature id must be positive", ErrInvalidInput)
	}
	feature, err := s.repository.SetFeatureEnabled(ctx, id, enabled)
	if err != nil {
		return Feature{}, fmt.Errorf("set RBAC feature enabled state: %w", err)
	}
	return feature, nil
}

// HasPermission returns false if the user lacks the grant or the feature is disabled.
func (s *Service) HasPermission(ctx context.Context, userID int, featureName, permissionName string) (bool, error) {
	if userID <= 0 || strings.TrimSpace(featureName) == "" || strings.TrimSpace(permissionName) == "" {
		return false, fmt.Errorf("%w: user, feature, and permission are required", ErrInvalidInput)
	}
	allowed, err := s.repository.HasPermission(ctx, userID, strings.TrimSpace(featureName), strings.TrimSpace(permissionName))
	if err != nil {
		return false, fmt.Errorf("check RBAC permission: %w", err)
	}
	return allowed, nil
}

func validatePermissionIDs(ids []int) error {
	return validateIDs(ids, "permission")
}

func validateIDs(ids []int, kind string) error {
	seen := make(map[int]struct{}, len(ids))
	for _, id := range ids {
		if id <= 0 {
			return fmt.Errorf("%w: %s ids must be positive", ErrInvalidInput, kind)
		}
		if _, exists := seen[id]; exists {
			return fmt.Errorf("%w: duplicate %s id %d", ErrInvalidInput, kind, id)
		}
		seen[id] = struct{}{}
	}
	return nil
}
