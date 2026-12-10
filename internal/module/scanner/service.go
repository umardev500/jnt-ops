package scanner

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/umardev500/jnt-ops/internal/ent"
	"github.com/umardev500/jnt-ops/internal/platform/pagination"
)

var ErrInvalidInput = errors.New("invalid scanner input")

type Service struct {
	repository Repository
}

func NewService(repository Repository) *Service {
	return &Service{repository: repository}
}

func (s *Service) List(ctx context.Context, page pagination.Params, filters ListFilters) (pagination.Page[Scanner], error) {
	filters.Status = strings.TrimSpace(filters.Status)
	switch filters.Status {
	case "", "available", "in_use", "maintenance", "broken":
	default:
		return pagination.Page[Scanner]{}, fmt.Errorf("%w: invalid scanner status filter", ErrInvalidInput)
	}
	entities, err := s.repository.List(ctx, page, filters)
	if err != nil {
		return pagination.Page[Scanner]{}, fmt.Errorf("list scanners: %w", err)
	}
	result := make([]Scanner, 0, len(entities))
	for _, entity := range entities {
		result = append(result, toScanner(entity))
	}
	return pagination.Build(result, page.Limit, func(scanner Scanner) int { return scanner.ID }), nil
}

func (s *Service) Get(ctx context.Context, id int) (Scanner, error) {
	if id <= 0 {
		return Scanner{}, fmt.Errorf("%w: scanner id must be positive", ErrInvalidInput)
	}
	entity, err := s.repository.Get(ctx, id)
	if err != nil {
		return Scanner{}, fmt.Errorf("get scanner %d: %w", id, err)
	}
	return toScanner(entity), nil
}

func (s *Service) Create(ctx context.Context, input ScannerInput) (Scanner, error) {
	if err := validateInput(&input); err != nil {
		return Scanner{}, err
	}
	entity, err := s.repository.Create(ctx, input)
	if err != nil {
		return Scanner{}, fmt.Errorf("create scanner: %w", err)
	}
	return toScanner(entity), nil
}

func (s *Service) Update(ctx context.Context, id int, input ScannerInput) (Scanner, error) {
	if id <= 0 {
		return Scanner{}, fmt.Errorf("%w: scanner id must be positive", ErrInvalidInput)
	}
	if err := validateInput(&input); err != nil {
		return Scanner{}, err
	}
	entity, err := s.repository.Update(ctx, id, input)
	if err != nil {
		return Scanner{}, fmt.Errorf("update scanner %d: %w", id, err)
	}
	return toScanner(entity), nil
}

func (s *Service) SetStatus(ctx context.Context, id int, status string) (Scanner, error) {
	if id <= 0 {
		return Scanner{}, fmt.Errorf("%w: scanner id must be positive", ErrInvalidInput)
	}
	status = strings.TrimSpace(status)
	switch status {
	case "available", "maintenance", "broken":
	default:
		return Scanner{}, fmt.Errorf("%w: status must be available, maintenance, or broken", ErrInvalidInput)
	}
	entity, err := s.repository.SetStatus(ctx, id, status)
	if err != nil {
		return Scanner{}, fmt.Errorf("set scanner %d status: %w", id, err)
	}
	return toScanner(entity), nil
}

func (s *Service) Delete(ctx context.Context, id int) error {
	if id <= 0 {
		return fmt.Errorf("%w: scanner id must be positive", ErrInvalidInput)
	}
	if err := s.repository.Delete(ctx, id); err != nil {
		return fmt.Errorf("delete scanner %d: %w", id, err)
	}
	return nil
}

func (s *Service) History(ctx context.Context, id int, page pagination.Params, filters HistoryFilters) (pagination.Page[UsageTransaction], error) {
	if id <= 0 {
		return pagination.Page[UsageTransaction]{}, fmt.Errorf("%w: scanner id must be positive", ErrInvalidInput)
	}
	if filters.UserID < 0 {
		return pagination.Page[UsageTransaction]{}, fmt.Errorf("%w: user id cannot be negative", ErrInvalidInput)
	}
	entities, err := s.repository.History(ctx, id, page, filters)
	if err != nil {
		return pagination.Page[UsageTransaction]{}, fmt.Errorf("get scanner %d history: %w", id, err)
	}
	result := make([]UsageTransaction, 0, len(entities))
	for _, entity := range entities {
		result = append(result, toUsageTransaction(entity))
	}
	return pagination.Build(result, page.Limit, func(transaction UsageTransaction) int { return transaction.ID }), nil
}

func (s *Service) Checkout(ctx context.Context, scannerID, userID int) (UsageTransaction, error) {
	if scannerID <= 0 || userID <= 0 {
		return UsageTransaction{}, fmt.Errorf("%w: scanner and user ids must be positive", ErrInvalidInput)
	}
	entity, err := s.repository.Checkout(ctx, scannerID, userID)
	if err != nil {
		return UsageTransaction{}, fmt.Errorf("checkout scanner %d: %w", scannerID, err)
	}
	return toUsageTransaction(entity), nil
}

func (s *Service) Return(ctx context.Context, scannerID, userID int) (UsageTransaction, error) {
	if scannerID <= 0 || userID <= 0 {
		return UsageTransaction{}, fmt.Errorf("%w: scanner and user ids must be positive", ErrInvalidInput)
	}
	entity, err := s.repository.Return(ctx, scannerID, userID)
	if err != nil {
		return UsageTransaction{}, fmt.Errorf("return scanner %d: %w", scannerID, err)
	}
	return toUsageTransaction(entity), nil
}

func validateInput(input *ScannerInput) error {
	input.AssetTag = strings.TrimSpace(input.AssetTag)
	input.Name = strings.TrimSpace(input.Name)
	input.Model = strings.TrimSpace(input.Model)
	input.SerialNumber = strings.TrimSpace(input.SerialNumber)
	if input.AssetTag == "" || input.Name == "" {
		return fmt.Errorf("%w: asset_tag and name are required", ErrInvalidInput)
	}
	return nil
}

func toScanner(entity *ent.Scanner) Scanner {
	result := Scanner{
		ID:          entity.ID,
		AssetTag:    entity.AssetTag,
		Name:        entity.Name,
		Model:       entity.Model,
		Status:      string(entity.Status),
		CurrentUser: nil,
		LastUsedBy:  nil,
	}
	if entity.SerialNumber != nil {
		result.SerialNumber = *entity.SerialNumber
	}
	for _, transaction := range entity.Edges.Transactions {
		user, err := transaction.Edges.UserOrErr()
		if err != nil {
			continue
		}
		summary := toUserSummary(user)
		if transaction.ReturnedAt == nil {
			result.CurrentUser = &summary
			checkedOutAt := transaction.CheckedOutAt
			result.CurrentCheckoutAt = &checkedOutAt
		} else if result.LastUsedBy == nil {
			result.LastUsedBy = &summary
		}
	}
	return result
}

func toUsageTransaction(entity *ent.ScannerTransaction) UsageTransaction {
	result := UsageTransaction{
		ID:           entity.ID,
		CheckedOutAt: entity.CheckedOutAt,
		ReturnedAt:   entity.ReturnedAt,
	}
	if user, err := entity.Edges.UserOrErr(); err == nil {
		result.User = toUserSummary(user)
	}
	if device, err := entity.Edges.ScannerOrErr(); err == nil {
		result.ScannerID = device.ID
		result.AssetTag = device.AssetTag
	}
	return result
}

func toUserSummary(user *ent.User) UserSummary {
	result := UserSummary{ID: user.ID, Name: user.Name}
	if user.Username != nil {
		result.Username = *user.Username
	}
	return result
}
