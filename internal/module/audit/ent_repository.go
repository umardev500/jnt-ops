package audit

import (
	"context"
	"fmt"

	"entgo.io/ent/dialect/sql"
	"github.com/umardev500/jnt-ops/internal/ent"
	"github.com/umardev500/jnt-ops/internal/ent/auditevent"
	"github.com/umardev500/jnt-ops/internal/platform/pagination"
)

type entRepository struct {
	client *ent.Client
}

func NewRepository(client *ent.Client) Repository {
	return &entRepository{client: client}
}

func (r *entRepository) Record(ctx context.Context, event Event) error {
	create := r.client.AuditEvent.Create().
		SetActorID(event.ActorID).
		SetAction(event.Action).
		SetResource(event.Resource).
		SetMethod(event.Method).
		SetPath(event.Path).
		SetStatusCode(event.StatusCode)
	if event.ResourceID != nil {
		create.SetResourceID(*event.ResourceID)
	}
	if event.IPAddress != nil {
		create.SetIPAddress(*event.IPAddress)
	}
	if event.UserAgent != nil {
		create.SetUserAgent(*event.UserAgent)
	}
	if _, err := create.Save(ctx); err != nil {
		return fmt.Errorf("create audit event: %w", err)
	}
	return nil
}

func (r *entRepository) List(ctx context.Context, page pagination.Params, filters Filters) ([]Event, error) {
	query := r.client.AuditEvent.Query()
	if page.Search != "" {
		query.Where(auditevent.Or(
			auditevent.ActionContainsFold(page.Search),
			auditevent.ResourceContainsFold(page.Search),
			auditevent.PathContainsFold(page.Search),
		))
	}
	if filters.ActorID > 0 {
		query.Where(auditevent.ActorIDEQ(filters.ActorID))
	}
	if filters.StatusCode > 0 {
		query.Where(auditevent.StatusCodeEQ(filters.StatusCode))
	}
	if filters.Resource != "" {
		query.Where(auditevent.ResourceEQ(filters.Resource))
	}
	if filters.Action != "" {
		query.Where(auditevent.ActionEQ(filters.Action))
	}
	if page.BeforeID > 0 {
		query.Where(auditevent.IDLT(page.BeforeID))
	}
	if page.AfterID > 0 {
		query.Where(auditevent.IDGT(page.AfterID))
	}
	order := auditevent.ByID(sql.OrderDesc())
	if page.Backward {
		order = auditevent.ByID(sql.OrderAsc())
	}
	entities, err := query.Order(order).Limit(page.Limit + 1).All(ctx)
	if err != nil {
		return nil, err
	}
	items := make([]Event, 0, len(entities))
	for _, entity := range entities {
		items = append(items, Event{
			ID:         entity.ID,
			ActorID:    entity.ActorID,
			Action:     entity.Action,
			Resource:   entity.Resource,
			ResourceID: entity.ResourceID,
			Method:     entity.Method,
			Path:       entity.Path,
			StatusCode: entity.StatusCode,
			IPAddress:  entity.IPAddress,
			UserAgent:  entity.UserAgent,
			CreatedAt:  entity.CreatedAt,
		})
	}
	return items, nil
}
