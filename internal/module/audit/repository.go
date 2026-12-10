package audit

import (
	"context"

	"github.com/umardev500/jnt-ops/internal/ent"
	"github.com/umardev500/jnt-ops/internal/platform/pagination"
)

type Repository interface {
	Record(context.Context, Event) error
	List(context.Context, pagination.Params, Filters) ([]*ent.AuditEvent, error)
}
