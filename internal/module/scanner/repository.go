package scanner

import (
	"context"

	"github.com/umardev500/jnt-ops/internal/ent"
)

type Repository interface {
	List(context.Context) ([]*ent.Scanner, error)
	Get(context.Context, int) (*ent.Scanner, error)
	Create(context.Context, ScannerInput) (*ent.Scanner, error)
	Update(context.Context, int, ScannerInput) (*ent.Scanner, error)
	SetStatus(context.Context, int, string) (*ent.Scanner, error)
	Delete(context.Context, int) error
	History(context.Context, int) ([]*ent.ScannerTransaction, error)
	Checkout(context.Context, int, int) (*ent.ScannerTransaction, error)
	Return(context.Context, int, int) (*ent.ScannerTransaction, error)
}
