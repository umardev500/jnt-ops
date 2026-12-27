package auth

import (
	"context"
	"errors"
	"fmt"
	"sort"

	"entgo.io/ent/dialect/sql"
	"github.com/umardev500/jnt-ops/internal/ent"
	"github.com/umardev500/jnt-ops/internal/ent/feature"
	"github.com/umardev500/jnt-ops/internal/ent/permission"
	"github.com/umardev500/jnt-ops/internal/ent/role"
	"github.com/umardev500/jnt-ops/internal/ent/user"
)

var ErrUserNotFound = errors.New("user not found")

type entRepository struct {
	client *ent.Client
}

func NewRepository(client *ent.Client) Repository {
	return &entRepository{client: client}
}

func (r *entRepository) FindCredentialsByUsername(ctx context.Context, username string) (UserCredentials, error) {
	entity, err := r.client.User.Query().Where(user.Username(username), user.DeletedAtIsNil()).Only(ctx)
	if ent.IsNotFound(err) {
		return UserCredentials{}, ErrUserNotFound
	}
	if err != nil {
		return UserCredentials{}, fmt.Errorf("find user credentials by username: %w", err)
	}
	return UserCredentials{ID: entity.ID, Email: entity.Email, Username: username, PasswordHash: entity.PasswordHash}, nil
}

func (r *entRepository) FindCurrentUser(ctx context.Context, id int) (CurrentUserResponse, error) {
	entity, err := r.client.User.Query().
		Where(user.ID(id), user.DeletedAtIsNil()).
		WithRoles(func(roleQuery *ent.RoleQuery) {
			roleQuery.Where(role.DeletedAtIsNil()).Order(role.ByID(sql.OrderAsc())).
				WithPermissions(func(permissionQuery *ent.PermissionQuery) {
					permissionQuery.Order(permission.ByID(sql.OrderAsc())).
						WithFeature(func(featureQuery *ent.FeatureQuery) {
							featureQuery.Where(feature.Enabled(true))
						})
				})
		}).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return CurrentUserResponse{}, ErrUserNotFound
		}
		return CurrentUserResponse{}, fmt.Errorf("find current user %d: %w", id, err)
	}

	result := CurrentUserResponse{
		User: CurrentUser{
			ID:        entity.ID,
			Name:      entity.Name,
			Username:  entity.Username,
			Email:     entity.Email,
			AvatarURL: entity.AvatarURL,
			Bio:       entity.Bio,
			Phone:     entity.Phone,
			JobTitle:  entity.JobTitle,
		},
		Roles:       make([]RoleSummary, 0, len(entity.Edges.Roles)),
		Permissions: make([]string, 0),
	}
	permissionSet := make(map[string]struct{})
	for _, assignedRole := range entity.Edges.Roles {
		result.Roles = append(result.Roles, RoleSummary{ID: assignedRole.ID, Name: assignedRole.Name})
		for _, granted := range assignedRole.Edges.Permissions {
			activeFeature, err := granted.Edges.FeatureOrErr()
			if err != nil {
				continue
			}
			key := activeFeature.Name + "." + granted.Name
			permissionSet[key] = struct{}{}
		}
	}
	for key := range permissionSet {
		result.Permissions = append(result.Permissions, key)
	}
	sort.Strings(result.Permissions)
	return result, nil
}
