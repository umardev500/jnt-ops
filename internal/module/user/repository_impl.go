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

func (r *repositoryImpl) List(ctx context.Context, page pagination.Params, filters ListFilters) ([]*ent.User, error) {
	query := r.client.User.Query().WithRoles()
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
		query.Where(user.HasRolesWith(role.ID(filters.RoleID)))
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
	return query.Order(order).Limit(page.Limit + 1).All(ctx)
}

func (r *repositoryImpl) Get(ctx context.Context, id int) (*ent.User, error) {
	return r.client.User.Query().Where(user.ID(id), user.DeletedAtIsNil()).WithRoles().Only(ctx)
}

func (r *repositoryImpl) Create(ctx context.Context, name, username, email string, age *int, bio, phone, jobTitle, passwordHash string, roleIDs []int) (*ent.User, error) {
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin user creation transaction: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	roleCount, err := tx.Client().Role.Query().Where(role.IDIn(roleIDs...)).Count(ctx)
	if err != nil {
		return nil, fmt.Errorf("validate assigned roles: %w", err)
	}
	if roleCount != len(roleIDs) {
		return nil, fmt.Errorf("%w: one or more role ids do not exist", ErrInvalidInput)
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
		return nil, fmt.Errorf("create user: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit user creation: %w", err)
	}
	return r.Get(ctx, entity.ID)
}

func (r *repositoryImpl) Update(ctx context.Context, id int, name, username, email string, age *int, bio, phone, jobTitle string, passwordHash *string) (*ent.User, error) {
	update := r.client.User.UpdateOneID(id).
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
		return nil, fmt.Errorf("update user %d: %w", id, err)
	}
	return r.Get(ctx, entity.ID)
}

func (r *repositoryImpl) Patch(ctx context.Context, id int, input PatchInput) (*ent.User, error) {
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin user patch transaction: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	update := tx.Client().User.UpdateOneID(id)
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
		update.AddRoleIDs(input.AddRoleIDs...)
	}
	if len(input.RemoveRoleIDs) > 0 {
		update.RemoveRoleIDs(input.RemoveRoleIDs...)
	}
	if _, err := update.Save(ctx); err != nil {
		return nil, fmt.Errorf("patch user %d: %w", id, err)
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit user patch: %w", err)
	}
	return r.Get(ctx, id)
}

func (r *repositoryImpl) SetPasswordHash(ctx context.Context, id int, passwordHash string) error {
	if _, err := r.client.User.UpdateOneID(id).SetPasswordHash(passwordHash).Save(ctx); err != nil {
		return fmt.Errorf("change password for user %d: %w", id, err)
	}
	return nil
}

func (r *repositoryImpl) UpdateProfile(ctx context.Context, id int, input ProfileInput) (*ent.User, error) {
	entity, err := r.client.User.UpdateOneID(id).
		SetName(input.Name).
		SetBio(input.Bio).
		SetPhone(input.Phone).
		SetJobTitle(input.JobTitle).
		Save(ctx)
	if err != nil {
		return nil, fmt.Errorf("update profile for user %d: %w", id, err)
	}
	return r.Get(ctx, entity.ID)
}

func (r *repositoryImpl) SetAvatar(ctx context.Context, id int, avatarURL string) (*ent.User, error) {
	entity, err := r.client.User.UpdateOneID(id).SetAvatarURL(avatarURL).Save(ctx)
	if err != nil {
		return nil, fmt.Errorf("update avatar for user %d: %w", id, err)
	}
	return r.Get(ctx, entity.ID)
}

func (r *repositoryImpl) Delete(ctx context.Context, id int) error {
	return r.SoftDelete(ctx, id, id)
}

func (r *repositoryImpl) SoftDelete(ctx context.Context, id, actorID int) error {
	_, err := r.client.User.UpdateOneID(id).Where(user.DeletedAtIsNil()).SetDeletedAt(time.Now().UTC()).SetDeletedByID(actorID).Save(ctx)
	if err != nil {
		return fmt.Errorf("soft delete user %d: %w", id, err)
	}
	return nil
}

func (r *repositoryImpl) HardDelete(ctx context.Context, id int) error {
	if err := r.client.User.DeleteOneID(id).Exec(ctx); err != nil {
		return fmt.Errorf("hard delete user %d: %w", id, err)
	}
	return nil
}

func (r *repositoryImpl) Restore(ctx context.Context, id int) (*ent.User, error) {
	if _, err := r.client.User.UpdateOneID(id).Where(user.DeletedAtNotNil()).ClearDeletedAt().ClearDeletedByID().Save(ctx); err != nil {
		return nil, fmt.Errorf("restore user %d: %w", id, err)
	}
	return r.Get(ctx, id)
}
