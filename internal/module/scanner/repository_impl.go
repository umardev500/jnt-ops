package scanner

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/umardev500/jnt-ops/internal/ent"
	"github.com/umardev500/jnt-ops/internal/ent/scanner"
	"github.com/umardev500/jnt-ops/internal/ent/scannermaintenance"
	"github.com/umardev500/jnt-ops/internal/ent/scannermaintenancestep"
	"github.com/umardev500/jnt-ops/internal/ent/scannertransaction"
	userent "github.com/umardev500/jnt-ops/internal/ent/user"
	"github.com/umardev500/jnt-ops/internal/platform/pagination"
)

var (
	ErrUnavailable           = errors.New("scanner is not available")
	ErrNotCheckedOut         = errors.New("scanner is not checked out")
	ErrCheckoutOwnerMismatch = errors.New("scanner is checked out by another user")
	ErrHasHistory            = errors.New("scanner has usage history and cannot be deleted")
	ErrActiveMaintenance     = errors.New("scanner has an active maintenance request")
	ErrMaintenanceTransition = errors.New("invalid scanner maintenance state transition")
)

type entRepository struct {
	client *ent.Client
}

func NewRepository(client *ent.Client) Repository {
	return &entRepository{client: client}
}

func (r *entRepository) List(ctx context.Context, page pagination.Params, filters ListFilters) ([]Scanner, error) {
	query := r.client.Scanner.Query().
		WithTransactions(func(query *ent.ScannerTransactionQuery) {
			query.WithUser().Order(scannertransaction.ByID(sql.OrderDesc())).Limit(2)
		}).
		WithMaintenanceRecords(func(query *ent.ScannerMaintenanceQuery) {
			query.WithReporter()
			query.WithSteps(func(stepQuery *ent.ScannerMaintenanceStepQuery) {
				stepQuery.WithActor().Order(scannermaintenancestep.ByID(sql.OrderAsc()))
			})
		})
	if page.Search != "" {
		query.Where(scanner.Or(
			scanner.AssetTagContainsFold(page.Search),
			scanner.NameContainsFold(page.Search),
			scanner.ModelContainsFold(page.Search),
			scanner.SerialNumberContainsFold(page.Search),
			scanner.AndroidIDContainsFold(page.Search),
			scanner.ManufacturerContainsFold(page.Search),
			scanner.BrandContainsFold(page.Search),
			scanner.DeviceContainsFold(page.Search),
			scanner.ProductContainsFold(page.Search),
			scanner.AndroidVersionContainsFold(page.Search),
		))
	}
	if filters.Status != "" {
		query.Where(scanner.StatusEQ(scanner.Status(filters.Status)))
	}
	if filters.Deleted != nil && *filters.Deleted {
		query.Where(scanner.DeletedAtNotNil())
	} else {
		query.Where(scanner.DeletedAtIsNil())
	}
	if page.BeforeID > 0 {
		query.Where(scanner.IDLT(page.BeforeID))
	}
	if page.AfterID > 0 {
		query.Where(scanner.IDGT(page.AfterID))
	}
	order := scanner.ByID(sql.OrderDesc())
	if page.Backward {
		order = scanner.ByID(sql.OrderAsc())
	}
	entities, err := query.Order(order).Limit(page.Limit + 1).All(ctx)
	if err != nil {
		return nil, err
	}
	items := make([]Scanner, 0, len(entities))
	for _, entity := range entities {
		items = append(items, scannerDTO(entity))
	}
	return items, nil
}

func (r *entRepository) Get(ctx context.Context, id int) (Scanner, error) {
	entity, err := r.scannerEntity(ctx, id)
	if err != nil {
		return Scanner{}, err
	}
	return scannerDTO(entity), nil
}

func (r *entRepository) scannerEntity(ctx context.Context, id int) (*ent.Scanner, error) {
	return r.client.Scanner.Query().
		Where(scanner.ID(id)).
		WithTransactions(func(query *ent.ScannerTransactionQuery) {
			query.WithUser().Order(scannertransaction.ByID(sql.OrderDesc())).Limit(2)
		}).
		WithMaintenanceRecords(func(query *ent.ScannerMaintenanceQuery) {
			query.WithReporter()
			query.WithSteps(func(stepQuery *ent.ScannerMaintenanceStepQuery) {
				stepQuery.WithActor().Order(scannermaintenancestep.ByID(sql.OrderAsc()))
			})
		}).
		Only(ctx)
}

func (r *entRepository) GetByAndroidID(ctx context.Context, androidID string) (Scanner, error) {
	entity, err := r.client.Scanner.Query().
		Where(scanner.AndroidIDEQ(androidID), scanner.DeletedAtIsNil()).
		WithTransactions(func(query *ent.ScannerTransactionQuery) {
			query.WithUser().Order(scannertransaction.ByID(sql.OrderDesc())).Limit(2)
		}).
		WithMaintenanceRecords(func(query *ent.ScannerMaintenanceQuery) {
			query.WithReporter()
			query.WithSteps(func(stepQuery *ent.ScannerMaintenanceStepQuery) {
				stepQuery.WithActor().Order(scannermaintenancestep.ByID(sql.OrderAsc()))
			})
		}).
		Only(ctx)
	if err != nil {
		return Scanner{}, err
	}
	return scannerDTO(entity), nil
}

func (r *entRepository) Create(ctx context.Context, input ScannerInput) (Scanner, error) {
	create := r.client.Scanner.Create().SetAssetTag(input.AssetTag).SetName(input.Name)
	if input.Model != "" {
		create.SetModel(input.Model)
	}
	if input.SerialNumber != "" {
		create.SetSerialNumber(input.SerialNumber)
	}
	create.SetNillableAndroidID(optionalString(input.AndroidID))
	create.SetManufacturer(input.Manufacturer).
		SetBrand(input.Brand).
		SetDevice(input.Device).
		SetProduct(input.Product).
		SetAndroidVersion(input.AndroidVersion).
		SetSdkInt(input.SDKInt)
	entity, err := create.Save(ctx)
	if err != nil {
		return Scanner{}, fmt.Errorf("create scanner: %w", err)
	}
	return r.Get(ctx, entity.ID)
}

func (r *entRepository) Update(ctx context.Context, id int, input ScannerInput) (Scanner, error) {
	update := r.client.Scanner.UpdateOneID(id).Where(scanner.DeletedAtIsNil()).SetAssetTag(input.AssetTag).SetName(input.Name)
	if input.Model == "" {
		update.ClearModel()
	} else {
		update.SetModel(input.Model)
	}
	if input.SerialNumber == "" {
		update.ClearSerialNumber()
	} else {
		update.SetSerialNumber(input.SerialNumber)
	}
	update.SetNillableAndroidID(optionalString(input.AndroidID)).
		SetManufacturer(input.Manufacturer).
		SetBrand(input.Brand).
		SetDevice(input.Device).
		SetProduct(input.Product).
		SetAndroidVersion(input.AndroidVersion).
		SetSdkInt(input.SDKInt)
	if _, err := update.Save(ctx); err != nil {
		return Scanner{}, fmt.Errorf("update scanner %d: %w", id, err)
	}
	return r.Get(ctx, id)
}

func (r *entRepository) Patch(ctx context.Context, id int, input ScannerPatchInput) (Scanner, error) {
	update := r.client.Scanner.UpdateOneID(id).Where(scanner.DeletedAtIsNil())
	if input.AssetTag != nil {
		update.SetAssetTag(*input.AssetTag)
	}
	if input.Name != nil {
		update.SetName(*input.Name)
	}
	if input.Model != nil {
		if *input.Model == "" {
			update.ClearModel()
		} else {
			update.SetModel(*input.Model)
		}
	}
	if input.SerialNumber != nil {
		if *input.SerialNumber == "" {
			update.ClearSerialNumber()
		} else {
			update.SetSerialNumber(*input.SerialNumber)
		}
	}
	if input.AndroidID != nil {
		if *input.AndroidID == "" {
			update.ClearAndroidID()
		} else {
			update.SetAndroidID(*input.AndroidID)
		}
	}
	if input.Manufacturer != nil {
		update.SetManufacturer(*input.Manufacturer)
	}
	if input.Brand != nil {
		update.SetBrand(*input.Brand)
	}
	if input.Device != nil {
		update.SetDevice(*input.Device)
	}
	if input.Product != nil {
		update.SetProduct(*input.Product)
	}
	if input.AndroidVersion != nil {
		update.SetAndroidVersion(*input.AndroidVersion)
	}
	if input.SDKInt != nil {
		update.SetSdkInt(*input.SDKInt)
	}
	if _, err := update.Save(ctx); err != nil {
		return Scanner{}, fmt.Errorf("patch scanner %d: %w", id, err)
	}
	return r.Get(ctx, id)
}

func (r *entRepository) SetStatus(ctx context.Context, id int, status string) (Scanner, error) {
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return Scanner{}, fmt.Errorf("begin scanner status transaction: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.Client().Scanner.Query().Where(scanner.ID(id), scanner.DeletedAtIsNil()).Only(ctx); err != nil {
		return Scanner{}, fmt.Errorf("find scanner %d: %w", id, err)
	}
	activeMaintenance, err := tx.Client().ScannerMaintenance.Query().Where(
		scannermaintenance.HasScannerWith(scanner.ID(id)),
		scannermaintenance.StatusIn(scannermaintenance.StatusReported, scannermaintenance.StatusInProgress),
	).Exist(ctx)
	if err != nil {
		return Scanner{}, fmt.Errorf("check active maintenance for scanner %d: %w", id, err)
	}
	if activeMaintenance && status != string(scanner.StatusMaintenance) {
		return Scanner{}, ErrActiveMaintenance
	}
	if _, err := tx.Client().Scanner.UpdateOneID(id).
		Where(scanner.StatusNEQ(scanner.StatusInUse)).
		SetStatus(scanner.Status(status)).
		Save(ctx); err != nil {
		if ent.IsNotFound(err) {
			return Scanner{}, ErrUnavailable
		}
		return Scanner{}, fmt.Errorf("set scanner %d status: %w", id, err)
	}
	if err := tx.Commit(); err != nil {
		return Scanner{}, fmt.Errorf("commit scanner status transaction: %w", err)
	}
	return r.Get(ctx, id)
}

func (r *entRepository) SoftDelete(ctx context.Context, id, actorID int) error {
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return fmt.Errorf("begin scanner soft delete: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	entity, err := tx.Client().Scanner.Query().Where(scanner.ID(id), scanner.DeletedAtIsNil()).Only(ctx)
	if err != nil {
		return fmt.Errorf("find active scanner %d: %w", id, err)
	}
	if entity.Status == scanner.StatusInUse {
		return ErrUnavailable
	}
	activeCheckout, err := tx.Client().ScannerTransaction.Query().Where(
		scannertransaction.ReturnedAtIsNil(),
		scannertransaction.HasScannerWith(scanner.ID(id)),
	).Exist(ctx)
	if err != nil {
		return fmt.Errorf("check active checkout for scanner %d: %w", id, err)
	}
	if activeCheckout {
		return ErrUnavailable
	}
	activeMaintenance, err := tx.Client().ScannerMaintenance.Query().Where(
		scannermaintenance.HasScannerWith(scanner.ID(id)),
		scannermaintenance.StatusIn(scannermaintenance.StatusReported, scannermaintenance.StatusInProgress),
	).Exist(ctx)
	if err != nil {
		return fmt.Errorf("check active maintenance for scanner %d: %w", id, err)
	}
	if activeMaintenance {
		return ErrActiveMaintenance
	}
	if _, err := tx.Client().Scanner.UpdateOneID(id).Where(scanner.DeletedAtIsNil()).
		SetDeletedAt(time.Now().UTC()).
		SetDeletedByID(actorID).
		Save(ctx); err != nil {
		return fmt.Errorf("soft delete scanner %d: %w", id, err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit scanner soft delete: %w", err)
	}
	return nil
}

func (r *entRepository) HardDelete(ctx context.Context, id int) error {
	entity, err := r.client.Scanner.Query().Where(scanner.ID(id)).Only(ctx)
	if err != nil {
		return fmt.Errorf("find scanner %d: %w", id, err)
	}
	if entity.Status == scanner.StatusInUse {
		return ErrUnavailable
	}
	hasHistory, err := r.client.ScannerTransaction.Query().Where(scannertransaction.HasScannerWith(scanner.ID(id))).Exist(ctx)
	if err != nil {
		return fmt.Errorf("check scanner %d history: %w", id, err)
	}
	if hasHistory {
		return ErrHasHistory
	}
	hasMaintenance, err := r.client.ScannerMaintenance.Query().Where(scannermaintenance.HasScannerWith(scanner.ID(id))).Exist(ctx)
	if err != nil {
		return fmt.Errorf("check scanner %d maintenance history: %w", id, err)
	}
	if hasMaintenance {
		return ErrHasHistory
	}
	if err := r.client.Scanner.DeleteOneID(id).Exec(ctx); err != nil {
		return fmt.Errorf("hard delete scanner %d: %w", id, err)
	}
	return nil
}

func (r *entRepository) Restore(ctx context.Context, id int) (Scanner, error) {
	if _, err := r.client.Scanner.UpdateOneID(id).Where(scanner.DeletedAtNotNil()).
		ClearDeletedAt().
		ClearDeletedByID().
		Save(ctx); err != nil {
		return Scanner{}, fmt.Errorf("restore scanner %d: %w", id, err)
	}
	return r.Get(ctx, id)
}

func (r *entRepository) History(ctx context.Context, id int, page pagination.Params, filters HistoryFilters) ([]UsageTransaction, error) {
	query := r.client.ScannerTransaction.Query()
	if id > 0 {
		if _, err := r.client.Scanner.Query().Where(scanner.ID(id)).Only(ctx); err != nil {
			return nil, fmt.Errorf("find scanner %d: %w", id, err)
		}
		query.Where(scannertransaction.HasScannerWith(scanner.ID(id)))
	}
	if page.Search != "" {
		query.Where(scannertransaction.Or(
			scannertransaction.HasUserWith(userent.Or(
				userent.NameContainsFold(page.Search),
				userent.UsernameContainsFold(page.Search),
			)),
			scannertransaction.HasScannerWith(scanner.Or(
				scanner.AssetTagContainsFold(page.Search),
				scanner.NameContainsFold(page.Search),
				scanner.ModelContainsFold(page.Search),
				scanner.SerialNumberContainsFold(page.Search),
			)),
		))
	}
	if filters.UserID > 0 {
		query.Where(scannertransaction.HasUserWith(userent.ID(filters.UserID)))
	}
	if filters.Active != nil {
		if *filters.Active {
			query.Where(scannertransaction.ReturnedAtIsNil())
		} else {
			query.Where(scannertransaction.ReturnedAtNotNil())
		}
	}
	if page.BeforeID > 0 {
		query.Where(scannertransaction.IDLT(page.BeforeID))
	}
	if page.AfterID > 0 {
		query.Where(scannertransaction.IDGT(page.AfterID))
	}
	order := scannertransaction.ByID(sql.OrderDesc())
	if page.Backward {
		order = scannertransaction.ByID(sql.OrderAsc())
	}
	entities, err := query.
		WithUser().
		WithScanner().
		Order(order).
		Limit(page.Limit + 1).
		All(ctx)
	if err != nil {
		return nil, err
	}
	items := make([]UsageTransaction, 0, len(entities))
	for _, entity := range entities {
		items = append(items, transactionDTO(entity))
	}
	return items, nil
}

func (r *entRepository) ListMaintenance(ctx context.Context, page pagination.Params, scannerID int, filters MaintenanceFilters) ([]MaintenanceRecord, error) {
	query := r.client.ScannerMaintenance.Query().
		WithScanner().
		WithReporter().
		WithSteps(func(stepQuery *ent.ScannerMaintenanceStepQuery) {
			stepQuery.WithActor().Order(scannermaintenancestep.ByID(sql.OrderAsc()))
		})
	if scannerID > 0 {
		if _, err := r.client.Scanner.Query().Where(scanner.ID(scannerID)).Only(ctx); err != nil {
			return nil, fmt.Errorf("find scanner %d for maintenance history: %w", scannerID, err)
		}
		query.Where(scannermaintenance.HasScannerWith(scanner.ID(scannerID)))
	}
	if page.Search != "" {
		query.Where(scannermaintenance.Or(
			scannermaintenance.IssueContainsFold(page.Search),
			scannermaintenance.DiagnosisContainsFold(page.Search),
			scannermaintenance.RepairNotesContainsFold(page.Search),
			scannermaintenance.ServiceProviderContainsFold(page.Search),
		))
	}
	if filters.Status != "" {
		query.Where(scannermaintenance.StatusEQ(scannermaintenance.Status(filters.Status)))
	}
	if filters.Active != nil {
		if *filters.Active {
			query.Where(scannermaintenance.StatusNEQ(scannermaintenance.StatusCompleted))
		} else {
			query.Where(scannermaintenance.StatusEQ(scannermaintenance.StatusCompleted))
		}
	}
	if page.BeforeID > 0 {
		query.Where(scannermaintenance.IDLT(page.BeforeID))
	}
	if page.AfterID > 0 {
		query.Where(scannermaintenance.IDGT(page.AfterID))
	}
	order := scannermaintenance.ByID(sql.OrderDesc())
	if page.Backward {
		order = scannermaintenance.ByID(sql.OrderAsc())
	}
	entities, err := query.Order(order).Limit(page.Limit + 1).All(ctx)
	if err != nil {
		return nil, err
	}
	items := make([]MaintenanceRecord, 0, len(entities))
	for _, entity := range entities {
		items = append(items, maintenanceDTO(entity))
	}
	return items, nil
}

func (r *entRepository) ReportMaintenance(ctx context.Context, scannerID, reporterID int, issue string) (MaintenanceRecord, error) {
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return MaintenanceRecord{}, fmt.Errorf("begin scanner maintenance transaction: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	device, err := tx.Client().Scanner.Query().Where(scanner.ID(scannerID), scanner.DeletedAtIsNil()).Only(ctx)
	if err != nil {
		return MaintenanceRecord{}, fmt.Errorf("find scanner %d: %w", scannerID, err)
	}
	if device.Status == scanner.StatusInUse {
		return MaintenanceRecord{}, ErrUnavailable
	}
	active, err := tx.Client().ScannerMaintenance.Query().Where(
		scannermaintenance.HasScannerWith(scanner.ID(scannerID)),
		scannermaintenance.StatusIn(scannermaintenance.StatusReported, scannermaintenance.StatusInProgress),
	).Exist(ctx)
	if err != nil {
		return MaintenanceRecord{}, fmt.Errorf("check active maintenance for scanner %d: %w", scannerID, err)
	}
	if active {
		return MaintenanceRecord{}, ErrActiveMaintenance
	}
	if _, err := tx.Client().Scanner.UpdateOneID(scannerID).
		Where(scanner.DeletedAtIsNil()).
		Where(scanner.StatusNEQ(scanner.StatusInUse)).
		SetStatus(scanner.StatusMaintenance).
		Save(ctx); err != nil {
		return MaintenanceRecord{}, ErrUnavailable
	}
	created, err := tx.Client().ScannerMaintenance.Create().
		SetScannerID(scannerID).
		SetReportedByID(reporterID).
		SetIssue(issue).
		Save(ctx)
	if err != nil {
		return MaintenanceRecord{}, fmt.Errorf("create scanner maintenance request: %w", err)
	}
	if _, err := tx.Client().ScannerMaintenanceStep.Create().
		SetMaintenanceID(created.ID).
		SetActorID(reporterID).
		SetStatus(scannermaintenancestep.StatusReported).
		Save(ctx); err != nil {
		return MaintenanceRecord{}, fmt.Errorf("record reported step: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return MaintenanceRecord{}, fmt.Errorf("commit scanner maintenance request: %w", err)
	}
	entity, err := r.client.ScannerMaintenance.Query().Where(scannermaintenance.ID(created.ID)).
		WithScanner().WithReporter().WithSteps(func(query *ent.ScannerMaintenanceStepQuery) {
		query.WithActor().Order(scannermaintenancestep.ByID(sql.OrderAsc()))
	}).Only(ctx)
	if err != nil {
		return MaintenanceRecord{}, err
	}
	return maintenanceDTO(entity), nil
}

func (r *entRepository) UpdateMaintenance(ctx context.Context, scannerID, recordID, actorID int, input MaintenanceUpdateInput) (MaintenanceRecord, error) {
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return MaintenanceRecord{}, fmt.Errorf("begin scanner maintenance update: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	record, err := tx.Client().ScannerMaintenance.Query().Where(
		scannermaintenance.ID(recordID),
		scannermaintenance.HasScannerWith(scanner.ID(scannerID)),
	).Only(ctx)
	if err != nil {
		return MaintenanceRecord{}, fmt.Errorf("find scanner maintenance record %d: %w", recordID, err)
	}
	if record.Status == scannermaintenance.StatusCompleted {
		return MaintenanceRecord{}, ErrMaintenanceTransition
	}

	update := tx.Client().ScannerMaintenance.UpdateOneID(recordID).
		Where(scannermaintenance.StatusEQ(record.Status))
	if input.Diagnosis != nil {
		update.SetDiagnosis(*input.Diagnosis)
	}
	if input.RepairNotes != nil {
		update.SetRepairNotes(*input.RepairNotes)
	}
	if input.ServiceProvider != nil {
		update.SetServiceProvider(*input.ServiceProvider)
	}
	if input.CostCents != nil {
		update.SetCostCents(*input.CostCents)
	}

	statusChanged := false
	if input.Status != nil {
		target := scannermaintenance.Status(*input.Status)
		switch {
		case target == record.Status:
		case record.Status == scannermaintenance.StatusReported && target == scannermaintenance.StatusInProgress:
			statusChanged = true
			update.SetStartedAt(time.Now().UTC())
		case record.Status == scannermaintenance.StatusInProgress && target == scannermaintenance.StatusCompleted:
			statusChanged = true
			repairNotes := record.RepairNotes
			if input.RepairNotes != nil {
				repairNotes = *input.RepairNotes
			}
			if strings.TrimSpace(repairNotes) == "" {
				return MaintenanceRecord{}, fmt.Errorf("%w: repair_notes are required to complete maintenance", ErrInvalidInput)
			}
			update.SetCompletedAt(time.Now().UTC())
		default:
			return MaintenanceRecord{}, ErrMaintenanceTransition
		}
		update.SetStatus(target)
	}
	if _, err := update.Save(ctx); err != nil {
		if ent.IsNotFound(err) {
			return MaintenanceRecord{}, ErrMaintenanceTransition
		}
		return MaintenanceRecord{}, fmt.Errorf("update scanner maintenance record %d: %w", recordID, err)
	}

	if input.Status != nil && *input.Status == MaintenanceCompleted {
		if _, err := tx.Client().Scanner.UpdateOneID(scannerID).
			Where(scanner.StatusEQ(scanner.StatusMaintenance)).
			SetStatus(scanner.StatusAvailable).
			Save(ctx); err != nil {
			return MaintenanceRecord{}, ErrMaintenanceTransition
		}
	}
	if statusChanged {
		step := tx.Client().ScannerMaintenanceStep.Create().
			SetMaintenanceID(recordID).
			SetActorID(actorID).
			SetStatus(scannermaintenancestep.Status(*input.Status)).
			SetDiagnosis(record.Diagnosis).
			SetRepairNotes(record.RepairNotes).
			SetServiceProvider(record.ServiceProvider).
			SetNillableCostCents(record.CostCents)
		if input.Diagnosis != nil {
			step.SetDiagnosis(*input.Diagnosis)
		}
		if input.RepairNotes != nil {
			step.SetRepairNotes(*input.RepairNotes)
		}
		if input.ServiceProvider != nil {
			step.SetServiceProvider(*input.ServiceProvider)
		}
		if input.CostCents != nil {
			step.SetCostCents(*input.CostCents)
		}
		if _, err := step.Save(ctx); err != nil {
			return MaintenanceRecord{}, fmt.Errorf("record maintenance step: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return MaintenanceRecord{}, fmt.Errorf("commit scanner maintenance update: %w", err)
	}
	entity, err := r.client.ScannerMaintenance.Query().Where(scannermaintenance.ID(recordID)).
		WithScanner().WithReporter().WithSteps(func(query *ent.ScannerMaintenanceStepQuery) {
		query.WithActor().Order(scannermaintenancestep.ByID(sql.OrderAsc()))
	}).Only(ctx)
	if err != nil {
		return MaintenanceRecord{}, err
	}
	return maintenanceDTO(entity), nil
}

func (r *entRepository) ListMaintenanceSteps(ctx context.Context, scannerID, maintenanceID int, page pagination.Params) ([]MaintenanceStep, error) {
	if _, err := r.client.ScannerMaintenance.Query().Where(
		scannermaintenance.ID(maintenanceID),
		scannermaintenance.HasScannerWith(scanner.ID(scannerID)),
	).Only(ctx); err != nil {
		return nil, fmt.Errorf("find maintenance %d: %w", maintenanceID, err)
	}
	query := r.client.ScannerMaintenanceStep.Query().Where(
		scannermaintenancestep.HasMaintenanceWith(scannermaintenance.ID(maintenanceID)),
	).WithActor()
	if page.BeforeID > 0 {
		query.Where(scannermaintenancestep.IDLT(page.BeforeID))
	}
	if page.AfterID > 0 {
		query.Where(scannermaintenancestep.IDGT(page.AfterID))
	}
	order := scannermaintenancestep.ByID(sql.OrderDesc())
	if page.Backward {
		order = scannermaintenancestep.ByID(sql.OrderAsc())
	}
	entities, err := query.Order(order).Limit(page.Limit + 1).All(ctx)
	if err != nil {
		return nil, fmt.Errorf("query maintenance steps: %w", err)
	}
	steps := make([]MaintenanceStep, 0, len(entities))
	for _, entity := range entities {
		steps = append(steps, maintenanceStepDTO(entity, maintenanceID))
	}
	return steps, nil
}

func (r *entRepository) Checkout(ctx context.Context, scannerID, userID int, photoURL *string) (UsageTransaction, error) {
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return UsageTransaction{}, fmt.Errorf("begin scanner checkout transaction: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	device, err := tx.Client().Scanner.Query().Where(scanner.ID(scannerID), scanner.DeletedAtIsNil()).Only(ctx)
	if err != nil {
		return UsageTransaction{}, fmt.Errorf("find scanner %d: %w", scannerID, err)
	}
	if device.Status != scanner.StatusAvailable {
		return UsageTransaction{}, ErrUnavailable
	}
	if _, err := tx.Client().Scanner.UpdateOneID(scannerID).
		Where(scanner.DeletedAtIsNil()).
		Where(scanner.StatusEQ(scanner.StatusAvailable)).
		SetStatus(scanner.StatusInUse).
		Save(ctx); err != nil {
		return UsageTransaction{}, ErrUnavailable
	}
	create := tx.Client().ScannerTransaction.Create().
		SetScannerID(scannerID).
		SetUserID(userID)
	if photoURL != nil {
		create.SetCheckoutPhotoURL(*photoURL)
	}
	checkout, err := create.Save(ctx)
	if err != nil {
		return UsageTransaction{}, fmt.Errorf("record scanner checkout: %w", err)
	}
	entity, err := tx.Client().ScannerTransaction.Query().Where(scannertransaction.ID(checkout.ID)).WithUser().WithScanner().Only(ctx)
	if err != nil {
		return UsageTransaction{}, fmt.Errorf("load scanner checkout: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return UsageTransaction{}, fmt.Errorf("commit scanner checkout: %w", err)
	}
	return transactionDTO(entity), nil
}

func (r *entRepository) Return(ctx context.Context, scannerID, userID int, photoURL *string) (UsageTransaction, error) {
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return UsageTransaction{}, fmt.Errorf("begin scanner return transaction: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	active, err := tx.Client().ScannerTransaction.Query().
		Where(
			scannertransaction.ReturnedAtIsNil(),
			scannertransaction.HasScannerWith(scanner.ID(scannerID), scanner.DeletedAtIsNil()),
		).
		WithUser().
		WithScanner().
		Only(ctx)
	if ent.IsNotFound(err) {
		return UsageTransaction{}, ErrNotCheckedOut
	}
	if err != nil {
		return UsageTransaction{}, fmt.Errorf("find active checkout for scanner %d: %w", scannerID, err)
	}
	owner, err := active.Edges.UserOrErr()
	if err != nil {
		return UsageTransaction{}, fmt.Errorf("load scanner checkout owner: %w", err)
	}
	if owner.ID != userID {
		return UsageTransaction{}, ErrCheckoutOwnerMismatch
	}
	device, err := tx.Client().Scanner.Query().Where(scanner.ID(scannerID), scanner.DeletedAtIsNil()).Only(ctx)
	if err != nil {
		return UsageTransaction{}, fmt.Errorf("find scanner %d: %w", scannerID, err)
	}
	returnedAt := time.Now().UTC()
	update := active.Update().SetReturnedAt(returnedAt)
	if photoURL != nil {
		update.SetReturnPhotoURL(*photoURL)
	}
	if _, err := update.Save(ctx); err != nil {
		return UsageTransaction{}, fmt.Errorf("record scanner return: %w", err)
	}
	if _, err := tx.Client().Scanner.UpdateOneID(device.ID).Where(scanner.DeletedAtIsNil()).SetStatus(scanner.StatusAvailable).Save(ctx); err != nil {
		return UsageTransaction{}, fmt.Errorf("mark scanner available: %w", err)
	}
	entity, err := tx.Client().ScannerTransaction.Query().Where(scannertransaction.ID(active.ID)).WithUser().WithScanner().Only(ctx)
	if err != nil {
		return UsageTransaction{}, fmt.Errorf("load returned scanner transaction: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return UsageTransaction{}, fmt.Errorf("commit scanner return: %w", err)
	}
	return transactionDTO(entity), nil
}

func scannerDTO(entity *ent.Scanner) Scanner {
	result := Scanner{
		ID:             entity.ID,
		AssetTag:       entity.AssetTag,
		Name:           entity.Name,
		Model:          entity.Model,
		AndroidID:      entity.AndroidID,
		Manufacturer:   entity.Manufacturer,
		Brand:          entity.Brand,
		Device:         entity.Device,
		Product:        entity.Product,
		AndroidVersion: entity.AndroidVersion,
		SDKInt:         entity.SdkInt,
		Status:         string(entity.Status),
		DeletedAt:      entity.DeletedAt,
		DeletedByID:    entity.DeletedByID,
		Maintenance:    make([][]MaintenanceStep, 0, len(entity.Edges.MaintenanceRecords)),
	}
	if entity.SerialNumber != nil {
		result.SerialNumber = *entity.SerialNumber
	}
	for _, transaction := range entity.Edges.Transactions {
		user, err := transaction.Edges.UserOrErr()
		if err != nil {
			continue
		}
		summary := userSummaryDTO(user)
		if transaction.ReturnedAt == nil {
			result.CurrentUser = &summary
			checkedOutAt := transaction.CheckedOutAt
			result.CurrentCheckoutAt = &checkedOutAt
		} else if result.LastUsedBy == nil {
			result.LastUsedBy = &summary
		}
	}
	for _, maintenance := range entity.Edges.MaintenanceRecords {
		record := maintenanceDTO(maintenance)
		result.Maintenance = append(result.Maintenance, record.Maintenance)
	}
	return result
}

func transactionDTO(entity *ent.ScannerTransaction) UsageTransaction {
	result := UsageTransaction{
		ID:               entity.ID,
		CheckedOutAt:     entity.CheckedOutAt,
		ReturnedAt:       entity.ReturnedAt,
		CheckoutPhotoURL: entity.CheckoutPhotoURL,
		ReturnPhotoURL:   entity.ReturnPhotoURL,
	}
	if user, err := entity.Edges.UserOrErr(); err == nil {
		result.User = userSummaryDTO(user)
	}
	if device, err := entity.Edges.ScannerOrErr(); err == nil {
		result.ScannerID = device.ID
		result.AssetTag = device.AssetTag
	}
	return result
}

func maintenanceDTO(entity *ent.ScannerMaintenance) MaintenanceRecord {
	result := MaintenanceRecord{
		ID:              entity.ID,
		ReportedByID:    entity.ReportedByID,
		Issue:           entity.Issue,
		Status:          MaintenanceStatus(entity.Status),
		Diagnosis:       entity.Diagnosis,
		RepairNotes:     entity.RepairNotes,
		ServiceProvider: entity.ServiceProvider,
		CostCents:       entity.CostCents,
		ReportedAt:      entity.ReportedAt,
		StartedAt:       entity.StartedAt,
		CompletedAt:     entity.CompletedAt,
		Maintenance:     make([]MaintenanceStep, 0, len(entity.Edges.Steps)),
	}
	for _, step := range entity.Edges.Steps {
		result.Maintenance = append(result.Maintenance, maintenanceStepDTO(step, entity.ID))
	}
	if reporter, err := entity.Edges.ReporterOrErr(); err == nil {
		result.ReportedBy = userSummaryDTO(reporter)
	}
	if device, err := entity.Edges.ScannerOrErr(); err == nil {
		result.ScannerID = device.ID
		result.AssetTag = device.AssetTag
		result.ScannerName = device.Name
	}
	return result
}

func maintenanceStepDTO(entity *ent.ScannerMaintenanceStep, maintenanceID int) MaintenanceStep {
	result := MaintenanceStep{
		ID: entity.ID, MaintenanceID: maintenanceID, Status: MaintenanceStatus(entity.Status),
		ActorID: entity.ActorID, CreatedAt: entity.CreatedAt, Diagnosis: entity.Diagnosis,
		RepairNotes: entity.RepairNotes, ServiceProvider: entity.ServiceProvider, CostCents: entity.CostCents,
	}
	if actor, err := entity.Edges.ActorOrErr(); err == nil {
		result.Actor = userSummaryDTO(actor)
	}
	return result
}

func userSummaryDTO(entity *ent.User) UserSummary {
	return UserSummary{ID: entity.ID, Name: entity.Name, Username: entity.Username}
}

func optionalString(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}
