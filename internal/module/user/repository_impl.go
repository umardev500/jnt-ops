package user

import (
	"context"
	"fmt"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/umardev500/jnt-ops/internal/ent"
	"github.com/umardev500/jnt-ops/internal/ent/role"
	"github.com/umardev500/jnt-ops/internal/ent/user"
	"github.com/umardev500/jnt-ops/internal/platform/pagination"
)

type repositoryImpl struct {
	client *ent.Client
}

func NewRepository(client *ent.Client) Repository {
	return &repositoryImpl{client: client}
}

func (r *repositoryImpl) Hello(ctx context.Context) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	return "Hello, world!", nil
}

func (r *repositoryImpl) List(ctx context.Context, page pagination.Params, filters ListFilters) ([]User, error) {
	query := r.client.User.Query().WithRoles(func(roleQuery *ent.RoleQuery) {
		roleQuery.Where(role.DeletedAtIsNil())
	})
	if filters.Deleted != nil && *filters.Deleted {
		query.Where(user.DeletedAtNotNil())
	} else {
		query.Where(user.DeletedAtIsNil())
	}
	if page.Search != "" {
		query.Where(user.Or(
			user.NameContainsFold(page.Search),
			user.UsernameContainsFold(page.Search),
			user.EmailContainsFold(page.Search),
			user.BioContainsFold(page.Search),
			user.PhoneContainsFold(page.Search),
			user.JobTitleContainsFold(page.Search),
		))
	}
	if filters.RoleID > 0 {
		query.Where(user.HasRolesWith(role.ID(filters.RoleID), role.DeletedAtIsNil()))
	}
	if page.BeforeID > 0 {
		query.Where(user.IDLT(page.BeforeID))
	}
	if page.AfterID > 0 {
		query.Where(user.IDGT(page.AfterID))
	}
	order := user.ByID(sql.OrderDesc())
	if page.Backward {
		order = user.ByID(sql.OrderAsc())
	}
	entities, err := query.Order(order).Limit(page.Limit + 1).All(ctx)
	if err != nil {
		return nil, err
	}
	items := make([]User, 0, len(entities))
	for _, entity := range entities {
		items = append(items, userDTO(entity))
	}
	return items, nil
}

func (r *repositoryImpl) Get(ctx context.Context, id int) (User, error) {
	entity, err := r.userEntity(ctx, r.client, id)
	if err != nil {
		return User{}, err
	}
	return userDTO(entity), nil
}

func (r *repositoryImpl) userEntity(ctx context.Context, client *ent.Client, id int) (*ent.User, error) {
	return client.User.Query().
		Where(user.ID(id), user.DeletedAtIsNil()).
		WithRoles(func(roleQuery *ent.RoleQuery) {
			roleQuery.Where(role.DeletedAtIsNil())
		}).
		Only(ctx)
}

func (r *repositoryImpl) GetPasswordHash(ctx context.Context, id int) (string, error) {
	entity, err := r.client.User.Query().Where(user.ID(id), user.DeletedAtIsNil()).Only(ctx)
	if err != nil {
		return "", fmt.Errorf("get password hash for user %d: %w", id, err)
	}
	return entity.PasswordHash, nil
}

func (r *repositoryImpl) Create(ctx context.Context, name, username, email string, age *int, bio, phone, jobTitle, passwordHash string, roleIDs []int) (User, error) {
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return User{}, fmt.Errorf("begin user creation transaction: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	roleCount, err := tx.Client().Role.Query().Where(role.IDIn(roleIDs...), role.DeletedAtIsNil()).Count(ctx)
	if err != nil {
		return User{}, fmt.Errorf("validate assigned roles: %w", err)
	}
	if roleCount != len(roleIDs) {
		return User{}, fmt.Errorf("%w: one or more role ids do not exist", ErrInvalidInput)
	}
	create := tx.Client().User.Create().
		SetName(name).
		SetUsername(username).
		SetEmail(email).
		SetBio(bio).
		SetPhone(phone).
		SetJobTitle(jobTitle).
		SetPasswordHash(passwordHash).
		AddRoleIDs(roleIDs...)
	if age != nil {
		create.SetAge(*age)
	}
	entity, err := create.Save(ctx)
	if err != nil {
		return User{}, fmt.Errorf("create user: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return User{}, fmt.Errorf("commit user creation: %w", err)
	}
	return r.Get(ctx, entity.ID)
}

func (r *repositoryImpl) Update(ctx context.Context, id int, name, username, email string, age *int, bio, phone, jobTitle string, passwordHash *string) (User, error) {
	update := r.client.User.UpdateOneID(id).Where(user.DeletedAtIsNil()).
		SetName(name).
		SetUsername(username).
		SetEmail(email).
		SetBio(bio).
		SetPhone(phone).
		SetJobTitle(jobTitle)
	if age != nil {
		update.SetAge(*age)
	}
	if passwordHash != nil {
		update.SetPasswordHash(*passwordHash)
	}
	entity, err := update.Save(ctx)
	if err != nil {
		return User{}, fmt.Errorf("update user %d: %w", id, err)
	}
	return r.Get(ctx, entity.ID)
}

func (r *repositoryImpl) Patch(ctx context.Context, id int, input PatchInput) (User, error) {
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return User{}, fmt.Errorf("begin user patch transaction: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	update := tx.Client().User.UpdateOneID(id).Where(user.DeletedAtIsNil())
	if input.Name != nil {
		update.SetName(*input.Name)
	}
	if input.Username != nil {
		update.SetUsername(*input.Username)
	}
	if input.Email != nil {
		update.SetEmail(*input.Email)
	}
	if input.Phone != nil {
		update.SetPhone(*input.Phone)
	}
	if input.JobTitle != nil {
		update.SetJobTitle(*input.JobTitle)
	}
	if input.Bio != nil {
		update.SetBio(*input.Bio)
	}
	if input.Age != nil {
		update.SetAge(*input.Age)
	}
	if len(input.AddRoleIDs) > 0 {
		roleCount, err := tx.Client().Role.Query().
			Where(role.IDIn(input.AddRoleIDs...), role.DeletedAtIsNil()).
			Count(ctx)
		if err != nil {
			_ = tx.Rollback()
			return User{}, fmt.Errorf("validate added role ids: %w", err)
		}
		if roleCount != len(input.AddRoleIDs) {
			_ = tx.Rollback()
			return User{}, fmt.Errorf("%w: one or more added role ids do not exist", ErrInvalidInput)
		}
		update.AddRoleIDs(input.AddRoleIDs...)
	}
	if len(input.RemoveRoleIDs) > 0 {
		update.RemoveRoleIDs(input.RemoveRoleIDs...)
	}
	if _, err := update.Save(ctx); err != nil {
		return User{}, fmt.Errorf("patch user %d: %w", id, err)
	}
	if err := tx.Commit(); err != nil {
		return User{}, fmt.Errorf("commit user patch: %w", err)
	}
	return r.Get(ctx, id)
}

func (r *repositoryImpl) SetPasswordHash(ctx context.Context, id int, passwordHash string) error {
	if _, err := r.client.User.UpdateOneID(id).Where(user.DeletedAtIsNil()).SetPasswordHash(passwordHash).Save(ctx); err != nil {
		return fmt.Errorf("change password for user %d: %w", id, err)
	}
	return nil
}

func (r *repositoryImpl) UpdateProfile(ctx context.Context, id int, input ProfileInput) (User, error) {
	entity, err := r.client.User.UpdateOneID(id).Where(user.DeletedAtIsNil()).
		SetName(input.Name).
		SetBio(input.Bio).
		SetPhone(input.Phone).
		SetJobTitle(input.JobTitle).
		Save(ctx)
	if err != nil {
		return User{}, fmt.Errorf("update profile for user %d: %w", id, err)
	}
	return r.Get(ctx, entity.ID)
}

func (r *repositoryImpl) SetAvatar(ctx context.Context, id int, avatarURL string) (User, error) {
	entity, err := r.client.User.UpdateOneID(id).Where(user.DeletedAtIsNil()).SetAvatarURL(avatarURL).Save(ctx)
	if err != nil {
		return User{}, fmt.Errorf("update avatar for user %d: %w", id, err)
	}
	return r.Get(ctx, entity.ID)
}

func (r *repositoryImpl) SoftDelete(ctx context.Context, id, actorID int) error {
	_, err := r.client.User.UpdateOneID(id).Where(user.DeletedAtIsNil()).SetDeletedAt(time.Now().UTC()).SetDeletedByID(actorID).Save(ctx)
	if err != nil {
		return fmt.Errorf("soft delete user %d: %w", id, err)
	}
	return nil
}

func (r *repositoryImpl) HardDelete(ctx context.Context, id int) error {
	if err := r.client.User.DeleteOneID(id).Where(user.DeletedAtNotNil()).Exec(ctx); err != nil {
		return fmt.Errorf("hard delete user %d: %w", id, err)
	}
	return nil
}

func (r *repositoryImpl) Restore(ctx context.Context, id int) (User, error) {
	if _, err := r.client.User.UpdateOneID(id).Where(user.DeletedAtNotNil()).ClearDeletedAt().ClearDeletedByID().Save(ctx); err != nil {
		return User{}, fmt.Errorf("restore user %d: %w", id, err)
	}
	return r.Get(ctx, id)
}

func userDTO(entity *ent.User) User {
	result := User{
		ID:          entity.ID,
		Name:        entity.Name,
		Username:    entity.Username,
		Email:       entity.Email,
		Age:         entity.Age,
		Bio:         entity.Bio,
		AvatarURL:   entity.AvatarURL,
		Phone:       entity.Phone,
		JobTitle:    entity.JobTitle,
		Roles:       make([]Role, 0, len(entity.Edges.Roles)),
		DeletedAt:   entity.DeletedAt,
		DeletedByID: entity.DeletedByID,
	}
	for _, assignedRole := range entity.Edges.Roles {
		result.Roles = append(result.Roles, Role{
			ID:          assignedRole.ID,
			Name:        assignedRole.Name,
			Description: assignedRole.Description,
		})
	}
	return result
}
