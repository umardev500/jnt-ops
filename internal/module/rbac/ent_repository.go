package rbac

import (
	"context"
	"fmt"

	"entgo.io/ent/dialect/sql"
	"github.com/umardev500/jnt-ops/internal/ent"
	"github.com/umardev500/jnt-ops/internal/ent/feature"
	"github.com/umardev500/jnt-ops/internal/ent/permission"
	"github.com/umardev500/jnt-ops/internal/ent/role"
	"github.com/umardev500/jnt-ops/internal/ent/user"
	"github.com/umardev500/jnt-ops/internal/platform/pagination"
)

type entRepository struct {
	client *ent.Client
}

func NewRepository(client *ent.Client) Repository {
	return &entRepository{client: client}
}

func (r *entRepository) ListFeatures(ctx context.Context, page pagination.Params, enabled *bool) ([]*ent.Feature, error) {
	query := r.client.Feature.Query().WithPermissions()
	if page.Search != "" {
		query.Where(feature.Or(
			feature.NameContainsFold(page.Search),
			feature.DescriptionContainsFold(page.Search),
		))
	}
	if enabled != nil {
		query.Where(feature.EnabledEQ(*enabled))
	}
	if page.BeforeID > 0 {
		query.Where(feature.IDLT(page.BeforeID))
	}
	if page.AfterID > 0 {
		query.Where(feature.IDGT(page.AfterID))
	}
	order := feature.ByID(sql.OrderDesc())
	if page.Backward {
		order = feature.ByID(sql.OrderAsc())
	}
	return query.Order(order).Limit(page.Limit + 1).All(ctx)
}

func (r *entRepository) ListRoles(ctx context.Context, page pagination.Params, includePermissions bool) ([]*ent.Role, error) {
	query := r.client.Role.Query()
	if includePermissions {
		query.WithPermissions()
	}
	if page.Search != "" {
		query.Where(role.Or(
			role.NameContainsFold(page.Search),
			role.DescriptionContainsFold(page.Search),
		))
	}
	if page.BeforeID > 0 {
		query.Where(role.IDLT(page.BeforeID))
	}
	if page.AfterID > 0 {
		query.Where(role.IDGT(page.AfterID))
	}
	order := role.ByID(sql.OrderDesc())
	if page.Backward {
		order = role.ByID(sql.OrderAsc())
	}
	return query.Order(order).Limit(page.Limit + 1).All(ctx)
}

func (r *entRepository) GetRole(ctx context.Context, id int) (*ent.Role, error) {
	return r.client.Role.Query().Where(role.ID(id)).WithPermissions().Only(ctx)
}

func (r *entRepository) CreateRole(ctx context.Context, name, description string) (*ent.Role, error) {
	entity, err := r.client.Role.Create().SetName(name).SetDescription(description).Save(ctx)
	if err != nil {
		return nil, fmt.Errorf("create role: %w", err)
	}
	return entity, nil
}

func (r *entRepository) UpdateRole(ctx context.Context, id int, name, description string) (*ent.Role, error) {
	entity, err := r.client.Role.UpdateOneID(id).
		SetName(name).
		SetDescription(description).
		Save(ctx)
	if err != nil {
		return nil, fmt.Errorf("update role %d: %w", id, err)
	}
	return r.GetRole(ctx, entity.ID)
}

func (r *entRepository) DeleteRole(ctx context.Context, id int) error {
	if err := r.client.Role.DeleteOneID(id).Exec(ctx); err != nil {
		return fmt.Errorf("delete role %d: %w", id, err)
	}
	return nil
}

func (r *entRepository) SetRolePermissions(ctx context.Context, id int, permissionIDs []int) (*ent.Role, error) {
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin role permission transaction: %w", err)
	}

	if _, err := tx.Client().Role.Query().Where(role.ID(id)).Only(ctx); err != nil {
		_ = tx.Rollback()
		return nil, fmt.Errorf("find role %d: %w", id, err)
	}

	permissions, err := r.permissionsByID(ctx, tx.Client(), permissionIDs)
	if err != nil {
		_ = tx.Rollback()
		return nil, err
	}
	if _, err := tx.Client().Role.UpdateOneID(id).
		ClearPermissions().
		AddPermissions(permissions...).
		Save(ctx); err != nil {
		_ = tx.Rollback()
		return nil, fmt.Errorf("replace permissions for role %d: %w", id, err)
	}

	entity, err := tx.Client().Role.Query().
		Where(role.ID(id)).
		WithPermissions().
		Only(ctx)
	if err != nil {
		_ = tx.Rollback()
		return nil, fmt.Errorf("load role %d with permissions: %w", id, err)
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit role permission transaction: %w", err)
	}
	return entity, nil
}

func (r *entRepository) SetFeatureEnabled(ctx context.Context, id int, enabled bool) (*ent.Feature, error) {
	entity, err := r.client.Feature.UpdateOneID(id).SetEnabled(enabled).Save(ctx)
	if err != nil {
		return nil, fmt.Errorf("set feature %d enabled state: %w", id, err)
	}
	return r.client.Feature.Query().
		Where(feature.ID(entity.ID)).
		WithPermissions().
		Only(ctx)
}

func (r *entRepository) SetUserRoles(ctx context.Context, id int, roleIDs []int) ([]*ent.Role, error) {
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin user role transaction: %w", err)
	}

	if _, err := tx.Client().User.Query().Where(user.ID(id)).Only(ctx); err != nil {
		_ = tx.Rollback()
		return nil, fmt.Errorf("find user %d: %w", id, err)
	}

	roles, err := r.rolesByID(ctx, tx.Client(), roleIDs)
	if err != nil {
		_ = tx.Rollback()
		return nil, err
	}
	if _, err := tx.Client().User.UpdateOneID(id).
		ClearRoles().
		AddRoles(roles...).
		Save(ctx); err != nil {
		_ = tx.Rollback()
		return nil, fmt.Errorf("replace roles for user %d: %w", id, err)
	}

	assigned, err := tx.Client().User.Query().
		Where(user.ID(id)).
		QueryRoles().
		WithPermissions().
		All(ctx)
	if err != nil {
		_ = tx.Rollback()
		return nil, fmt.Errorf("load roles for user %d: %w", id, err)
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit user role transaction: %w", err)
	}
	return assigned, nil
}

func (r *entRepository) HasPermission(ctx context.Context, userID int, featureName, permissionName string) (bool, error) {
	return r.client.User.Query().
		Where(user.ID(userID)).
		QueryRoles().
		QueryPermissions().
		Where(
			permission.Name(permissionName),
			permission.HasFeatureWith(
				feature.Name(featureName),
				feature.Enabled(true),
			),
		).
		Exist(ctx)
}

func (r *entRepository) permissionsByID(ctx context.Context, client *ent.Client, ids []int) ([]*ent.Permission, error) {
	if len(ids) == 0 {
		return []*ent.Permission{}, nil
	}

	entities, err := client.Permission.Query().Where(permission.IDIn(ids...)).All(ctx)
	if err != nil {
		return nil, fmt.Errorf("find permissions: %w", err)
	}
	if len(entities) != len(ids) {
		return nil, ErrPermissionNotFound
	}
	return entities, nil
}

func (r *entRepository) rolesByID(ctx context.Context, client *ent.Client, ids []int) ([]*ent.Role, error) {
	if len(ids) == 0 {
		return []*ent.Role{}, nil
	}

	entities, err := client.Role.Query().Where(role.IDIn(ids...)).All(ctx)
	if err != nil {
		return nil, fmt.Errorf("find roles: %w", err)
	}
	if len(entities) != len(ids) {
		return nil, ErrRoleNotFound
	}
	return entities, nil
}
