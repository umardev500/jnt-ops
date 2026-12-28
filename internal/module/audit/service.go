package audit

import (
	"context"
	"errors"
	"fmt"

	"github.com/umardev500/jnt-ops/internal/platform/pagination"
)

type Service struct {
	repository Repository
}

func NewService(repository Repository) *Service {
	return &Service{repository: repository}
}

func (s *Service) Record(ctx context.Context, event Event) error {
	if event.ActorID <= 0 || event.Action == "" || event.Resource == "" || event.Method == "" || event.Path == "" || event.StatusCode <= 0 {
		return errors.New("audit event is incomplete")
	}
	if err := s.repository.Record(ctx, event); err != nil {
		return fmt.Errorf("record audit event: %w", err)
	}
	return nil
}

func (s *Service) List(ctx context.Context, page pagination.Params, filters Filters) (pagination.CursorPage[Event], error) {
	items, err := s.repository.List(ctx, page, filters)
	if err != nil {
		return pagination.CursorPage[Event]{}, fmt.Errorf("list audit events: %w", err)
	}
	return pagination.BuildCursor(items, page, func(event Event) int { return event.ID }), nil
}
