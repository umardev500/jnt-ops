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

func (s *Service) List(ctx context.Context, page pagination.Params, filters ListFilters) (pagination.CursorPage[Scanner], error) {
	filters.Status = strings.TrimSpace(filters.Status)
	if filters.Deleted == nil {
		active := false
		filters.Deleted = &active
	}
	switch filters.Status {
	case "", "available", "in_use", "maintenance", "broken":
	default:
		return pagination.CursorPage[Scanner]{}, fmt.Errorf("%w: invalid scanner status filter", ErrInvalidInput)
	}
	entities, err := s.repository.List(ctx, page, filters)
	if err != nil {
		return pagination.CursorPage[Scanner]{}, fmt.Errorf("list scanners: %w", err)
	}
	result := make([]Scanner, 0, len(entities))
	for _, entity := range entities {
		result = append(result, toScanner(entity))
	}
	return pagination.BuildCursor(result, page, func(scanner Scanner) int { return scanner.ID }), nil
}

func (s *Service) ListMaintenance(ctx context.Context, page pagination.Params, scannerID int, filters MaintenanceFilters) (pagination.CursorPage[MaintenanceRecord], error) {
	if scannerID < 0 {
		return pagination.CursorPage[MaintenanceRecord]{}, fmt.Errorf("%w: scanner id cannot be negative", ErrInvalidInput)
	}
	filters.Status = strings.TrimSpace(filters.Status)
	switch filters.Status {
	case "", "reported", "in_progress", "completed":
	default:
		return pagination.CursorPage[MaintenanceRecord]{}, fmt.Errorf("%w: invalid maintenance status filter", ErrInvalidInput)
	}
	entities, err := s.repository.ListMaintenance(ctx, page, scannerID, filters)
	if err != nil {
		return pagination.CursorPage[MaintenanceRecord]{}, fmt.Errorf("list scanner maintenance: %w", err)
	}
	items := make([]MaintenanceRecord, 0, len(entities))
	for _, entity := range entities {
		items = append(items, toMaintenanceRecord(entity))
	}
	return pagination.BuildCursor(items, page, func(item MaintenanceRecord) int { return item.ID }), nil
}

func (s *Service) ReportMaintenance(ctx context.Context, scannerID, reporterID int, input MaintenanceReportInput) (MaintenanceRecord, error) {
	input.Issue = strings.TrimSpace(input.Issue)
	if scannerID <= 0 || reporterID <= 0 || input.Issue == "" || len(input.Issue) > 2000 {
		return MaintenanceRecord{}, fmt.Errorf("%w: scanner, reporter, and an issue of at most 2000 characters are required", ErrInvalidInput)
	}
	entity, err := s.repository.ReportMaintenance(ctx, scannerID, reporterID, input.Issue)
	if err != nil {
		return MaintenanceRecord{}, fmt.Errorf("report scanner %d maintenance: %w", scannerID, err)
	}
	return toMaintenanceRecord(entity), nil
}

func (s *Service) UpdateMaintenance(ctx context.Context, scannerID, recordID int, input MaintenanceUpdateInput) (MaintenanceRecord, error) {
	if scannerID <= 0 || recordID <= 0 {
		return MaintenanceRecord{}, fmt.Errorf("%w: scanner and maintenance record ids must be positive", ErrInvalidInput)
	}
	if input.Status == nil && input.Diagnosis == nil && input.RepairNotes == nil && input.ServiceProvider == nil && input.CostCents == nil {
		return MaintenanceRecord{}, fmt.Errorf("%w: provide at least one maintenance field to update", ErrInvalidInput)
	}
	if input.Status != nil {
		status := strings.TrimSpace(*input.Status)
		if status != "in_progress" && status != "completed" {
			return MaintenanceRecord{}, fmt.Errorf("%w: status must be in_progress or completed", ErrInvalidInput)
		}
		input.Status = &status
	}
	if input.Diagnosis != nil {
		value := strings.TrimSpace(*input.Diagnosis)
		if len(value) > 2000 {
			return MaintenanceRecord{}, fmt.Errorf("%w: diagnosis must be 2000 characters or fewer", ErrInvalidInput)
		}
		input.Diagnosis = &value
	}
	if input.RepairNotes != nil {
		value := strings.TrimSpace(*input.RepairNotes)
		if len(value) > 4000 {
			return MaintenanceRecord{}, fmt.Errorf("%w: repair notes must be 4000 characters or fewer", ErrInvalidInput)
		}
		input.RepairNotes = &value
	}
	if input.ServiceProvider != nil {
		value := strings.TrimSpace(*input.ServiceProvider)
		if len(value) > 200 {
			return MaintenanceRecord{}, fmt.Errorf("%w: service provider must be 200 characters or fewer", ErrInvalidInput)
		}
		input.ServiceProvider = &value
	}
	if input.CostCents != nil && *input.CostCents < 0 {
		return MaintenanceRecord{}, fmt.Errorf("%w: cost_cents cannot be negative", ErrInvalidInput)
	}
	entity, err := s.repository.UpdateMaintenance(ctx, scannerID, recordID, input)
	if err != nil {
		return MaintenanceRecord{}, fmt.Errorf("update scanner maintenance record %d: %w", recordID, err)
	}
	return toMaintenanceRecord(entity), nil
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

func (s *Service) GetByAndroidID(ctx context.Context, androidID string) (Scanner, error) {
	androidID = strings.TrimSpace(androidID)
	if androidID == "" || len(androidID) > 128 {
		return Scanner{}, fmt.Errorf("%w: android_id is required and must be 128 characters or fewer", ErrInvalidInput)
	}
	entity, err := s.repository.GetByAndroidID(ctx, androidID)
	if err != nil {
		return Scanner{}, fmt.Errorf("get scanner by Android ID: %w", err)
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

func (s *Service) Patch(ctx context.Context, id int, input ScannerPatchInput) (Scanner, error) {
	if id <= 0 {
		return Scanner{}, fmt.Errorf("%w: scanner id must be positive", ErrInvalidInput)
	}
	if input == (ScannerPatchInput{}) {
		return Scanner{}, fmt.Errorf("%w: provide at least one scanner field", ErrInvalidInput)
	}
	for _, field := range []*string{input.AssetTag, input.Name, input.Model, input.SerialNumber, input.AndroidID, input.Manufacturer, input.Brand, input.Device, input.Product, input.AndroidVersion} {
		if field != nil {
			*field = strings.TrimSpace(*field)
		}
	}
	if input.AssetTag != nil && *input.AssetTag == "" || input.Name != nil && *input.Name == "" {
		return Scanner{}, fmt.Errorf("%w: asset_tag and name cannot be empty", ErrInvalidInput)
	}
	if input.SDKInt != nil && *input.SDKInt < 0 {
		return Scanner{}, fmt.Errorf("%w: sdk_int cannot be negative", ErrInvalidInput)
	}
	for _, limit := range []struct {
		value *string
		max   int
	}{
		{input.AndroidID, 128}, {input.Model, 100}, {input.Manufacturer, 100},
		{input.Brand, 100}, {input.Device, 100}, {input.Product, 100}, {input.AndroidVersion, 50},
	} {
		if limit.value != nil && len(*limit.value) > limit.max {
			return Scanner{}, fmt.Errorf("%w: device information field is too long", ErrInvalidInput)
		}
	}
	entity, err := s.repository.Patch(ctx, id, input)
	if err != nil {
		return Scanner{}, fmt.Errorf("patch scanner %d: %w", id, err)
	}
	return toScanner(entity), nil
}

func (s *Service) SetStatus(ctx context.Context, id int, status string) (Scanner, error) {
	if id <= 0 {
		return Scanner{}, fmt.Errorf("%w: scanner id must be positive", ErrInvalidInput)
	}
	status = strings.TrimSpace(status)
	switch status {
	case "available", "broken":
	default:
		return Scanner{}, fmt.Errorf("%w: status must be available or broken; report a maintenance request to set maintenance", ErrInvalidInput)
	}
	entity, err := s.repository.SetStatus(ctx, id, status)
	if err != nil {
		return Scanner{}, fmt.Errorf("set scanner %d status: %w", id, err)
	}
	return toScanner(entity), nil
}

func (s *Service) SoftDelete(ctx context.Context, id, actorID int) error {
	if id <= 0 || actorID <= 0 {
		return fmt.Errorf("%w: scanner and actor ids must be positive", ErrInvalidInput)
	}
	if err := s.repository.SoftDelete(ctx, id, actorID); err != nil {
		return fmt.Errorf("soft delete scanner %d: %w", id, err)
	}
	return nil
}

func (s *Service) HardDelete(ctx context.Context, id int) error {
	if id <= 0 {
		return fmt.Errorf("%w: scanner id must be positive", ErrInvalidInput)
	}
	if err := s.repository.HardDelete(ctx, id); err != nil {
		return fmt.Errorf("hard delete scanner %d: %w", id, err)
	}
	return nil
}

func (s *Service) Restore(ctx context.Context, id int) (Scanner, error) {
	if id <= 0 {
		return Scanner{}, fmt.Errorf("%w: scanner id must be positive", ErrInvalidInput)
	}
	entity, err := s.repository.Restore(ctx, id)
	if err != nil {
		return Scanner{}, fmt.Errorf("restore scanner %d: %w", id, err)
	}
	return toScanner(entity), nil
}

func (s *Service) History(ctx context.Context, id int, page pagination.Params, filters HistoryFilters) (pagination.CursorPage[UsageTransaction], error) {
	if id < 0 {
		return pagination.CursorPage[UsageTransaction]{}, fmt.Errorf("%w: scanner id cannot be negative", ErrInvalidInput)
	}
	if filters.UserID < 0 {
		return pagination.CursorPage[UsageTransaction]{}, fmt.Errorf("%w: user id cannot be negative", ErrInvalidInput)
	}
	entities, err := s.repository.History(ctx, id, page, filters)
	if err != nil {
		return pagination.CursorPage[UsageTransaction]{}, fmt.Errorf("get scanner %d history: %w", id, err)
	}
	result := make([]UsageTransaction, 0, len(entities))
	for _, entity := range entities {
		result = append(result, toUsageTransaction(entity))
	}
	return pagination.BuildCursor(result, page, func(transaction UsageTransaction) int { return transaction.ID }), nil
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
	input.AndroidID = strings.TrimSpace(input.AndroidID)
	input.Manufacturer = strings.TrimSpace(input.Manufacturer)
	input.Brand = strings.TrimSpace(input.Brand)
	input.Device = strings.TrimSpace(input.Device)
	input.Product = strings.TrimSpace(input.Product)
	input.AndroidVersion = strings.TrimSpace(input.AndroidVersion)
	if input.AssetTag == "" || input.Name == "" {
		return fmt.Errorf("%w: asset_tag and name are required", ErrInvalidInput)
	}
	if input.SDKInt < 0 {
		return fmt.Errorf("%w: sdk_int cannot be negative", ErrInvalidInput)
	}
	if len(input.AndroidID) > 128 || len(input.Manufacturer) > 100 || len(input.Brand) > 100 || len(input.Model) > 100 || len(input.Device) > 100 || len(input.Product) > 100 || len(input.AndroidVersion) > 50 {
		return fmt.Errorf("%w: device information field is too long", ErrInvalidInput)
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
	result.AndroidID = entity.AndroidID
	result.Manufacturer = entity.Manufacturer
	result.Brand = entity.Brand
	result.Device = entity.Device
	result.Product = entity.Product
	result.AndroidVersion = entity.AndroidVersion
	result.SDKInt = entity.SdkInt
	result.DeletedAt = entity.DeletedAt
	result.DeletedByID = entity.DeletedByID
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

func toMaintenanceRecord(entity *ent.ScannerMaintenance) MaintenanceRecord {
	result := MaintenanceRecord{
		ID:              entity.ID,
		ReportedByID:    entity.ReportedByID,
		Issue:           entity.Issue,
		Status:          string(entity.Status),
		Diagnosis:       entity.Diagnosis,
		RepairNotes:     entity.RepairNotes,
		ServiceProvider: entity.ServiceProvider,
		CostCents:       entity.CostCents,
		ReportedAt:      entity.ReportedAt,
		StartedAt:       entity.StartedAt,
		CompletedAt:     entity.CompletedAt,
	}
	if scanner, err := entity.Edges.ScannerOrErr(); err == nil {
		result.ScannerID = scanner.ID
		result.AssetTag = scanner.AssetTag
		result.ScannerName = scanner.Name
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
