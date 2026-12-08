package user

import "github.com/umardev500/jnt-ops/internal/ent"

type Repository struct {
	client *ent.Client
}

func NewRepository(client *ent.Client) *Repository {
	return &Repository{
		client: client,
	}
}
