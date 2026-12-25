package scanner

import (
	"context"

	"github.com/umardev500/jnt-ops/internal/ent"
	"github.com/umardev500/jnt-ops/internal/platform/pagination"
)

type Repository interface {
	List(context.Context, pagination.Params, ListFilters) ([]*ent.Scanner, error)
	Get(context.Context, int) (*ent.Scanner, error)
	GetByAndroidID(context.Context, string) (*ent.Scanner, error)
	Create(context.Context, ScannerInput) (*ent.Scanner, error)
	Update(context.Context, int, ScannerInput) (*ent.Scanner, error)
	Patch(context.Context, int, ScannerPatchInput) (*ent.Scanner, error)
	SetStatus(context.Context, int, string) (*ent.Scanner, error)
	SoftDelete(context.Context, int, int) error
	HardDelete(context.Context, int) error
	Restore(context.Context, int) (*ent.Scanner, error)
	History(context.Context, int, pagination.Params, HistoryFilters) ([]*ent.ScannerTransaction, error)
	Checkout(context.Context, int, int) (*ent.ScannerTransaction, error)
	Return(context.Context, int, int) (*ent.ScannerTransaction, error)
	ListMaintenance(context.Context, pagination.Params, int, MaintenanceFilters) ([]*ent.ScannerMaintenance, error)
	ReportMaintenance(context.Context, int, int, string) (*ent.ScannerMaintenance, error)
	UpdateMaintenance(context.Context, int, int, MaintenanceUpdateInput) (*ent.ScannerMaintenance, error)
}
