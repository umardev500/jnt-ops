package scanner

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/umardev500/jnt-ops/internal/platform/pagination"
	"github.com/umardev500/jnt-ops/internal/platform/upload"
)

var ErrInvalidInput = errors.New("invalid scanner input")
var ErrPhotoRequired = errors.New("a scanner photo is required")

type PhotoPolicy interface {
	CheckoutPhotoRequired(context.Context) (bool, error)
	ReturnPhotoRequired(context.Context) (bool, error)
}

type PhotoStorage interface {
	Upload(context.Context, string, int, io.Reader, upload.Policy) (upload.File, error)
	Delete(string) error
}

type Service struct {
	repository  Repository
	photoPolicy PhotoPolicy
	photos      PhotoStorage
}

func NewService(repository Repository, photoPolicy PhotoPolicy, photos PhotoStorage) *Service {
	return &Service{repository: repository, photoPolicy: photoPolicy, photos: photos}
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
	items, err := s.repository.List(ctx, page, filters)
	if err != nil {
		return pagination.CursorPage[Scanner]{}, fmt.Errorf("list scanners: %w", err)
	}
	return pagination.BuildCursor(items, page, func(scanner Scanner) int { return scanner.ID }), nil
}

func (s *Service) ListMaintenance(ctx context.Context, page pagination.Params, scannerID int, filters MaintenanceFilters) (pagination.CursorPage[MaintenanceRecord], error) {
	if scannerID < 0 {
		return pagination.CursorPage[MaintenanceRecord]{}, fmt.Errorf("%w: scanner id cannot be negative", ErrInvalidInput)
	}
	filters.Status = MaintenanceStatus(strings.TrimSpace(string(filters.Status)))
	switch filters.Status {
	case "", MaintenanceReported, MaintenanceInProgress, MaintenanceCompleted:
	default:
		return pagination.CursorPage[MaintenanceRecord]{}, fmt.Errorf("%w: invalid maintenance status filter", ErrInvalidInput)
	}
	items, err := s.repository.ListMaintenance(ctx, page, scannerID, filters)
	if err != nil {
		return pagination.CursorPage[MaintenanceRecord]{}, fmt.Errorf("list scanner maintenance: %w", err)
	}
	return pagination.BuildCursor(items, page, func(item MaintenanceRecord) int { return item.ID }), nil
}

func (s *Service) ReportMaintenance(ctx context.Context, scannerID, reporterID int, input MaintenanceReportInput) (MaintenanceRecord, error) {
	input.Issue = strings.TrimSpace(input.Issue)
	if scannerID <= 0 || reporterID <= 0 || input.Issue == "" || len(input.Issue) > 2000 {
		return MaintenanceRecord{}, fmt.Errorf("%w: scanner, reporter, and an issue of at most 2000 characters are required", ErrInvalidInput)
	}
	item, err := s.repository.ReportMaintenance(ctx, scannerID, reporterID, input.Issue)
	if err != nil {
		return MaintenanceRecord{}, fmt.Errorf("report scanner %d maintenance: %w", scannerID, err)
	}
	return item, nil
}

func (s *Service) UpdateMaintenance(ctx context.Context, scannerID, recordID, actorID int, input MaintenanceUpdateInput) (MaintenanceRecord, error) {
	if scannerID <= 0 || recordID <= 0 || actorID <= 0 {
		return MaintenanceRecord{}, fmt.Errorf("%w: scanner and maintenance record ids must be positive", ErrInvalidInput)
	}
	if input.Status == nil && input.Diagnosis == nil && input.RepairNotes == nil && input.ServiceProvider == nil && input.CostCents == nil {
		return MaintenanceRecord{}, fmt.Errorf("%w: provide at least one maintenance field to update", ErrInvalidInput)
	}
	if input.Status != nil {
		status := MaintenanceStatus(strings.TrimSpace(string(*input.Status)))
		if status != MaintenanceInProgress && status != MaintenanceCompleted {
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
	item, err := s.repository.UpdateMaintenance(ctx, scannerID, recordID, actorID, input)
	if err != nil {
		return MaintenanceRecord{}, fmt.Errorf("update scanner maintenance record %d: %w", recordID, err)
	}
	return item, nil
}

func (s *Service) ListMaintenanceSteps(ctx context.Context, scannerID, maintenanceID int, page pagination.Params) (pagination.CursorPage[MaintenanceStep], error) {
	if scannerID <= 0 || maintenanceID <= 0 {
		return pagination.CursorPage[MaintenanceStep]{}, fmt.Errorf("%w: ids must be positive", ErrInvalidInput)
	}
	steps, err := s.repository.ListMaintenanceSteps(ctx, scannerID, maintenanceID, page)
	if err != nil {
		return pagination.CursorPage[MaintenanceStep]{}, fmt.Errorf("list maintenance steps: %w", err)
	}
	return pagination.BuildCursor(steps, page, func(step MaintenanceStep) int { return step.ID }), nil
}

func (s *Service) Get(ctx context.Context, id int) (Scanner, error) {
	if id <= 0 {
		return Scanner{}, fmt.Errorf("%w: scanner id must be positive", ErrInvalidInput)
	}
	item, err := s.repository.Get(ctx, id)
	if err != nil {
		return Scanner{}, fmt.Errorf("get scanner %d: %w", id, err)
	}
	return item, nil
}

func (s *Service) GetByAndroidID(ctx context.Context, androidID string) (Scanner, error) {
	androidID = strings.TrimSpace(androidID)
	if androidID == "" || len(androidID) > 128 {
		return Scanner{}, fmt.Errorf("%w: android_id is required and must be 128 characters or fewer", ErrInvalidInput)
	}
	item, err := s.repository.GetByAndroidID(ctx, androidID)
	if err != nil {
		return Scanner{}, fmt.Errorf("get scanner by Android ID: %w", err)
	}
	return item, nil
}

func (s *Service) Create(ctx context.Context, input ScannerInput) (Scanner, error) {
	if err := validateInput(&input); err != nil {
		return Scanner{}, err
	}
	item, err := s.repository.Create(ctx, input)
	if err != nil {
		return Scanner{}, fmt.Errorf("create scanner: %w", err)
	}
	return item, nil
}

func (s *Service) Update(ctx context.Context, id int, input ScannerInput) (Scanner, error) {
	if id <= 0 {
		return Scanner{}, fmt.Errorf("%w: scanner id must be positive", ErrInvalidInput)
	}
	if err := validateInput(&input); err != nil {
		return Scanner{}, err
	}
	item, err := s.repository.Update(ctx, id, input)
	if err != nil {
		return Scanner{}, fmt.Errorf("update scanner %d: %w", id, err)
	}
	return item, nil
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
	item, err := s.repository.Patch(ctx, id, input)
	if err != nil {
		return Scanner{}, fmt.Errorf("patch scanner %d: %w", id, err)
	}
	return item, nil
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
	item, err := s.repository.SetStatus(ctx, id, status)
	if err != nil {
		return Scanner{}, fmt.Errorf("set scanner %d status: %w", id, err)
	}
	return item, nil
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
	item, err := s.repository.Restore(ctx, id)
	if err != nil {
		return Scanner{}, fmt.Errorf("restore scanner %d: %w", id, err)
	}
	return item, nil
}

func (s *Service) History(ctx context.Context, id int, page pagination.Params, filters HistoryFilters) (pagination.CursorPage[UsageTransaction], error) {
	if id < 0 {
		return pagination.CursorPage[UsageTransaction]{}, fmt.Errorf("%w: scanner id cannot be negative", ErrInvalidInput)
	}
	if filters.UserID < 0 {
		return pagination.CursorPage[UsageTransaction]{}, fmt.Errorf("%w: user id cannot be negative", ErrInvalidInput)
	}
	items, err := s.repository.History(ctx, id, page, filters)
	if err != nil {
		return pagination.CursorPage[UsageTransaction]{}, fmt.Errorf("get scanner %d history: %w", id, err)
	}
	return pagination.BuildCursor(items, page, func(transaction UsageTransaction) int { return transaction.ID }), nil
}

func (s *Service) Checkout(ctx context.Context, scannerID, userID int, photo io.Reader) (UsageTransaction, error) {
	if scannerID <= 0 || userID <= 0 {
		return UsageTransaction{}, fmt.Errorf("%w: scanner and user ids must be positive", ErrInvalidInput)
	}
	required, err := s.photoPolicy.CheckoutPhotoRequired(ctx)
	if err != nil {
		return UsageTransaction{}, fmt.Errorf("load scanner checkout photo setting: %w", err)
	}
	if required && photo == nil {
		return UsageTransaction{}, fmt.Errorf("%w for checkout", ErrPhotoRequired)
	}
	var photoURL *string
	if photo != nil {
		file, err := s.photos.Upload(ctx, "scanner-checkout", scannerID, photo, scannerPhotoPolicy)
		if err != nil {
			return UsageTransaction{}, fmt.Errorf("upload scanner checkout photo: %w", err)
		}
		photoURL = &file.URL
	}
	item, err := s.repository.Checkout(ctx, scannerID, userID, photoURL)
	if err != nil {
		if photoURL != nil {
			_ = s.photos.Delete(*photoURL)
		}
		return UsageTransaction{}, fmt.Errorf("checkout scanner %d: %w", scannerID, err)
	}
	return item, nil
}

func (s *Service) Return(ctx context.Context, scannerID, userID int, photo io.Reader) (UsageTransaction, error) {
	if scannerID <= 0 || userID <= 0 {
		return UsageTransaction{}, fmt.Errorf("%w: scanner and user ids must be positive", ErrInvalidInput)
	}
	required, err := s.photoPolicy.ReturnPhotoRequired(ctx)
	if err != nil {
		return UsageTransaction{}, fmt.Errorf("load scanner return photo setting: %w", err)
	}
	if required && photo == nil {
		return UsageTransaction{}, fmt.Errorf("%w for return", ErrPhotoRequired)
	}
	var photoURL *string
	if photo != nil {
		file, err := s.photos.Upload(ctx, "scanner-return", scannerID, photo, scannerPhotoPolicy)
		if err != nil {
			return UsageTransaction{}, fmt.Errorf("upload scanner return photo: %w", err)
		}
		photoURL = &file.URL
	}
	item, err := s.repository.Return(ctx, scannerID, userID, photoURL)
	if err != nil {
		if photoURL != nil {
			_ = s.photos.Delete(*photoURL)
		}
		return UsageTransaction{}, fmt.Errorf("return scanner %d: %w", scannerID, err)
	}
	return item, nil
}

var scannerPhotoPolicy = upload.Policy{
	MaxSize:           5 << 20,
	AllowedMediaTypes: []string{"image/jpeg", "image/png", "image/webp"},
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
