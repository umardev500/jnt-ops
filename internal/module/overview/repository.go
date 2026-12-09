package overview

import "context"

type Repository interface {
	Get(ctx context.Context) (Overview, error)
}
