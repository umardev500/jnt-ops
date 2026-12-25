package rbac

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/umardev500/jnt-ops/internal/ent"
	"github.com/umardev500/jnt-ops/internal/platform/pagination"
)

var (
	ErrInvalidInput       = errors.New("invalid RBAC input")
	ErrPermissionNotFound = errors.New("one or more permissions do not exist")
	ErrRoleNotFound       = errors.New("one or more roles do not exist")
)

type Service struct {
	repository Repository
}

func NewService(repository Repository) *Service {
	return &Service{repository: repository}
}

func (s *Service) ListFeatures(ctx context.Context, page pagination.Params, enabled *bool) (pagination.CursorPage[Feature], error) {
	features, err := s.repository.ListFeatures(ctx, page, enabled)
	if err != nil {
		return pagination.CursorPage[Feature]{}, fmt.Errorf("list RBAC features: %w", err)
	}

	result := make([]Feature, 0, len(features))
	for _, entity := range features {
		result = append(result, toFeature(entity))
	}
	return pagination.BuildCursor(result, page, func(feature Feature) int { return feature.ID }), nil
}

func (s *Service) ListRoles(ctx context.Context, page pagination.Params, includePermissions bool) (pagination.CursorPage[Role], error) {
	entities, err := s.repository.ListRoles(ctx, page, includePermissions)
	if err != nil {
		return pagination.CursorPage[Role]{}, fmt.Errorf("list RBAC roles: %w", err)
	}

	result := make([]Role, 0, len(entities))
	for _, entity := range entities {
		result = append(result, toRole(entity))
	}
	return pagination.BuildCursor(result, page, func(role Role) int { return role.ID }), nil
}

func (s *Service) GetRole(ctx context.Context, id int) (Role, error) {
	if id <= 0 {
		return Role{}, fmt.Errorf("%w: role id must be positive", ErrInvalidInput)
	}
	entity, err := s.repository.GetRole(ctx, id)
	if err != nil {
		return Role{}, fmt.Errorf("get RBAC role %d: %w", id, err)
	}
	return toRole(entity), nil
}

func (s *Service) CreateRole(ctx context.Context, name, description string) (Role, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return Role{}, fmt.Errorf("%w: role name is required", ErrInvalidInput)
	}
	entity, err := s.repository.CreateRole(ctx, name, strings.TrimSpace(description))
	if err != nil {
		return Role{}, fmt.Errorf("create RBAC role: %w", err)
	}
	return toRole(entity), nil
}

func (s *Service) UpdateRole(ctx context.Context, id int, name, description string) (Role, error) {
	name = strings.TrimSpace(name)
	if id <= 0 || name == "" {
		return Role{}, fmt.Errorf("%w: positive role id and non-empty name are required", ErrInvalidInput)
	}
	entity, err := s.repository.UpdateRole(ctx, id, name, strings.TrimSpace(description))
	if err != nil {
		return Role{}, fmt.Errorf("update RBAC role: %w", err)
	}
	return toRole(entity), nil
}

func (s *Service) DeleteRole(ctx context.Context, id int) error {
	if id <= 0 {
		return fmt.Errorf("%w: role id must be positive", ErrInvalidInput)
	}
	if err := s.repository.DeleteRole(ctx, id); err != nil {
		return fmt.Errorf("delete RBAC role: %w", err)
	}
	return nil
}

func (s *Service) SetRolePermissions(ctx context.Context, id int, permissionIDs []int) (Role, error) {
	if id <= 0 {
		return Role{}, fmt.Errorf("%w: role id must be positive", ErrInvalidInput)
	}
	if err := validatePermissionIDs(permissionIDs); err != nil {
		return Role{}, err
	}
	entity, err := s.repository.SetRolePermissions(ctx, id, permissionIDs)
	if err != nil {
		return Role{}, fmt.Errorf("set RBAC role permissions: %w", err)
	}
	return toRole(entity), nil
}

func (s *Service) SetUserRoles(ctx context.Context, userID int, roleIDs []int) ([]Role, error) {
	if userID <= 0 {
		return nil, fmt.Errorf("%w: user id must be positive", ErrInvalidInput)
	}
	if err := validateIDs(roleIDs, "role"); err != nil {
		return nil, err
	}
	entities, err := s.repository.SetUserRoles(ctx, userID, roleIDs)
	if err != nil {
		return nil, fmt.Errorf("set roles for user %d: %w", userID, err)
	}
	result := make([]Role, 0, len(entities))
	for _, entity := range entities {
		result = append(result, toRole(entity))
	}
	return result, nil
}

func (s *Service) SetFeatureEnabled(ctx context.Context, id int, enabled bool) (Feature, error) {
	if id <= 0 {
		return Feature{}, fmt.Errorf("%w: feature id must be positive", ErrInvalidInput)
	}
	entity, err := s.repository.SetFeatureEnabled(ctx, id, enabled)
	if err != nil {
		return Feature{}, fmt.Errorf("set RBAC feature enabled state: %w", err)
	}
	return toFeature(entity), nil
}

func toFeature(entity *ent.Feature) Feature {
	result := Feature{
		ID:          entity.ID,
		Name:        entity.Name,
		Description: entity.Description,
		Enabled:     entity.Enabled,
	}
	if entity.Edges.Permissions != nil {
		result.Permissions = make([]Permission, 0, len(entity.Edges.Permissions))
		for _, permission := range entity.Edges.Permissions {
			result.Permissions = append(result.Permissions, Permission{
				ID:          permission.ID,
				Name:        permission.Name,
				Description: permission.Description,
			})
		}
	}
	return result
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

func toRole(entity *ent.Role) Role {
	result := Role{
		ID:          entity.ID,
		Name:        entity.Name,
		Description: entity.Description,
		Permissions: make([]Permission, 0, len(entity.Edges.Permissions)),
	}
	for _, permission := range entity.Edges.Permissions {
		result.Permissions = append(result.Permissions, Permission{
			ID:          permission.ID,
			Name:        permission.Name,
			Description: permission.Description,
		})
	}
	return result
}
