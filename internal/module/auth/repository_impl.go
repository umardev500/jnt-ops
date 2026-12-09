package auth

import (
	"context"
	"errors"
	"fmt"

	"github.com/umardev500/jnt-ops/internal/ent"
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
	entity, err := r.client.User.Query().Where(user.Username(username)).Only(ctx)
	if ent.IsNotFound(err) {
		return UserCredentials{}, ErrUserNotFound
	}
	if err != nil {
		return UserCredentials{}, fmt.Errorf("find user credentials by username: %w", err)
	}
	return UserCredentials{ID: entity.ID, Email: entity.Email, Username: username, PasswordHash: entity.PasswordHash}, nil
}
