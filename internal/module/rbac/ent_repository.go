package rbac

import (
	"context"
	"fmt"
	"sort"
	"time"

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

func (r *entRepository) ListPermissionKeys(ctx context.Context) ([]string, error) {
	entities, err := r.client.Permission.Query().WithFeature().All(ctx)
	if err != nil {
		return nil, fmt.Errorf("query permission catalog: %w", err)
	}

	keys := make([]string, 0, len(entities))
	for _, entity := range entities {
		feature, err := entity.Edges.FeatureOrErr()
		if err != nil {
			return nil, fmt.Errorf("load feature for permission %d: %w", entity.ID, err)
		}
		keys = append(keys, feature.Name+"."+entity.Name)
	}
	sort.Strings(keys)
	return keys, nil
}

func (r *entRepository) ListFeatures(ctx context.Context, page pagination.Params, enabled *bool) ([]Feature, error) {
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
	entities, err := query.Order(order).Limit(page.Limit + 1).All(ctx)
	if err != nil {
		return nil, err
	}
	items := make([]Feature, 0, len(entities))
	for _, entity := range entities {
		items = append(items, featureDTO(entity))
	}
	return items, nil
}

func (r *entRepository) ListRoles(ctx context.Context, page pagination.Params, includePermissions, deleted bool) ([]Role, error) {
	query := r.client.Role.Query()
	if deleted {
		query.Where(role.DeletedAtNotNil())
	} else {
		query.Where(role.DeletedAtIsNil())
	}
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
	entities, err := query.Order(order).Limit(page.Limit + 1).All(ctx)
	if err != nil {
		return nil, err
	}
	items := make([]Role, 0, len(entities))
	for _, entity := range entities {
		items = append(items, roleDTO(entity))
	}
	return items, nil
}

func (r *entRepository) GetRole(ctx context.Context, id int) (Role, error) {
	entity, err := r.getRoleEntity(ctx, r.client, id)
	if err != nil {
		return Role{}, err
	}
	return roleDTO(entity), nil
}

func (r *entRepository) getRoleEntity(ctx context.Context, client *ent.Client, id int) (*ent.Role, error) {
	return client.Role.Query().Where(role.ID(id), role.DeletedAtIsNil()).WithPermissions().Only(ctx)
}

func (r *entRepository) CreateRole(ctx context.Context, name, description string) (Role, error) {
	entity, err := r.client.Role.Create().SetName(name).SetDescription(description).Save(ctx)
	if err != nil {
		return Role{}, fmt.Errorf("create role: %w", err)
	}
	return roleDTO(entity), nil
}

func (r *entRepository) UpdateRole(ctx context.Context, id int, name, description string) (Role, error) {
	entity, err := r.client.Role.UpdateOneID(id).
		Where(role.DeletedAtIsNil()).
		SetName(name).
		SetDescription(description).
		Save(ctx)
	if err != nil {
		return Role{}, fmt.Errorf("update role %d: %w", id, err)
	}
	return r.GetRole(ctx, entity.ID)
}

func (r *entRepository) SoftDeleteRole(ctx context.Context, id, actorID int) error {
	if _, err := r.client.Role.UpdateOneID(id).
		Where(role.DeletedAtIsNil()).
		SetDeletedAt(time.Now().UTC()).
		SetDeletedByID(actorID).
		Save(ctx); err != nil {
		return fmt.Errorf("soft delete role %d: %w", id, err)
	}
	return nil
}

func (r *entRepository) HardDeleteRole(ctx context.Context, id int) error {
	if err := r.client.Role.DeleteOneID(id).Where(role.DeletedAtNotNil()).Exec(ctx); err != nil {
		return fmt.Errorf("hard delete role %d: %w", id, err)
	}
	return nil
}

func (r *entRepository) RestoreRole(ctx context.Context, id int) (Role, error) {
	if _, err := r.client.Role.UpdateOneID(id).
		Where(role.DeletedAtNotNil()).
		ClearDeletedAt().
		ClearDeletedByID().
		Save(ctx); err != nil {
		return Role{}, fmt.Errorf("restore role %d: %w", id, err)
	}
	return r.GetRole(ctx, id)
}

func (r *entRepository) SetRolePermissions(ctx context.Context, id int, permissionIDs []int) (Role, error) {
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return Role{}, fmt.Errorf("begin role permission transaction: %w", err)
	}

	if _, err := tx.Client().Role.Query().Where(role.ID(id), role.DeletedAtIsNil()).Only(ctx); err != nil {
		_ = tx.Rollback()
		return Role{}, fmt.Errorf("find role %d: %w", id, err)
	}

	permissions, err := r.permissionsByID(ctx, tx.Client(), permissionIDs)
	if err != nil {
		_ = tx.Rollback()
		return Role{}, err
	}
	if _, err := tx.Client().Role.UpdateOneID(id).
		ClearPermissions().
		AddPermissions(permissions...).
		Save(ctx); err != nil {
		_ = tx.Rollback()
		return Role{}, fmt.Errorf("replace permissions for role %d: %w", id, err)
	}

	entity, err := tx.Client().Role.Query().
		Where(role.ID(id), role.DeletedAtIsNil()).
		WithPermissions().
		Only(ctx)
	if err != nil {
		_ = tx.Rollback()
		return Role{}, fmt.Errorf("load role %d with permissions: %w", id, err)
	}
	if err := tx.Commit(); err != nil {
		return Role{}, fmt.Errorf("commit role permission transaction: %w", err)
	}
	return roleDTO(entity), nil
}

func (r *entRepository) SetFeatureEnabled(ctx context.Context, id int, enabled bool) (Feature, error) {
	entity, err := r.client.Feature.UpdateOneID(id).SetEnabled(enabled).Save(ctx)
	if err != nil {
		return Feature{}, fmt.Errorf("set feature %d enabled state: %w", id, err)
	}
	entity, err = r.client.Feature.Query().
		Where(feature.ID(entity.ID)).
		WithPermissions().
		Only(ctx)
	if err != nil {
		return Feature{}, err
	}
	return featureDTO(entity), nil
}

func (r *entRepository) SetUserRoles(ctx context.Context, id int, roleIDs []int) ([]Role, error) {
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
		QueryRoles().Where(role.DeletedAtIsNil()).
		WithPermissions().
		All(ctx)
	if err != nil {
		_ = tx.Rollback()
		return nil, fmt.Errorf("load roles for user %d: %w", id, err)
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit user role transaction: %w", err)
	}
	result := make([]Role, 0, len(assigned))
	for _, entity := range assigned {
		result = append(result, roleDTO(entity))
	}
	return result, nil
}

func featureDTO(entity *ent.Feature) Feature {
	result := Feature{
		ID:          entity.ID,
		Name:        entity.Name,
		Description: entity.Description,
		Enabled:     entity.Enabled,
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

func roleDTO(entity *ent.Role) Role {
	result := Role{
		ID:          entity.ID,
		Name:        entity.Name,
		Description: entity.Description,
		Permissions: make([]Permission, 0, len(entity.Edges.Permissions)),
		DeletedAt:   entity.DeletedAt,
		DeletedByID: entity.DeletedByID,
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

func (r *entRepository) HasPermission(ctx context.Context, userID int, featureName, permissionName string) (bool, error) {
	return r.client.User.Query().
		Where(user.ID(userID), user.DeletedAtIsNil()).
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

	entities, err := client.Role.Query().Where(role.IDIn(ids...), role.DeletedAtIsNil()).All(ctx)
	if err != nil {
		return nil, fmt.Errorf("find roles: %w", err)
	}
	if len(entities) != len(ids) {
		return nil, ErrRoleNotFound
	}
	return entities, nil
}
