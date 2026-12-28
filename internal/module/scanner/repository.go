package scanner

import (
	"context"

	"github.com/umardev500/jnt-ops/internal/platform/pagination"
)

type Repository interface {
	List(context.Context, pagination.Params, ListFilters) ([]Scanner, error)
	Get(context.Context, int) (Scanner, error)
	GetByAndroidID(context.Context, string) (Scanner, error)
	Create(context.Context, ScannerInput) (Scanner, error)
	Update(context.Context, int, ScannerInput) (Scanner, error)
	Patch(context.Context, int, ScannerPatchInput) (Scanner, error)
	SetStatus(context.Context, int, string) (Scanner, error)
	SoftDelete(context.Context, int, int) error
	HardDelete(context.Context, int) error
	Restore(context.Context, int) (Scanner, error)
	History(context.Context, int, pagination.Params, HistoryFilters) ([]UsageTransaction, error)
	Checkout(context.Context, int, int, *string) (UsageTransaction, error)
	Return(context.Context, int, int, *string) (UsageTransaction, error)
	ListMaintenance(context.Context, pagination.Params, int, MaintenanceFilters) ([]MaintenanceRecord, error)
	ReportMaintenance(context.Context, int, int, string) (MaintenanceRecord, error)
	UpdateMaintenance(context.Context, int, int, int, MaintenanceUpdateInput) (MaintenanceRecord, error)
	ListMaintenanceSteps(context.Context, int, int, pagination.Params) ([]MaintenanceStep, error)
}
