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

func (r *entRepository) List(ctx context.Context, page pagination.Params, filters ListFilters) ([]*ent.Scanner, error) {
	query := r.client.Scanner.Query().
		WithTransactions(func(query *ent.ScannerTransactionQuery) {
			query.WithUser().Order(scannertransaction.ByID(sql.OrderDesc())).Limit(2)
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
	return query.Order(order).Limit(page.Limit + 1).All(ctx)
}

func (r *entRepository) Get(ctx context.Context, id int) (*ent.Scanner, error) {
	return r.client.Scanner.Query().
		Where(scanner.ID(id)).
		WithTransactions(func(query *ent.ScannerTransactionQuery) {
			query.WithUser().Order(scannertransaction.ByID(sql.OrderDesc())).Limit(2)
		}).
		Only(ctx)
}

func (r *entRepository) GetByAndroidID(ctx context.Context, androidID string) (*ent.Scanner, error) {
	return r.client.Scanner.Query().
		Where(scanner.AndroidIDEQ(androidID), scanner.DeletedAtIsNil()).
		WithTransactions(func(query *ent.ScannerTransactionQuery) {
			query.WithUser().Order(scannertransaction.ByID(sql.OrderDesc())).Limit(2)
		}).
		Only(ctx)
}

func (r *entRepository) Create(ctx context.Context, input ScannerInput) (*ent.Scanner, error) {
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
		return nil, fmt.Errorf("create scanner: %w", err)
	}
	return r.Get(ctx, entity.ID)
}

func (r *entRepository) Update(ctx context.Context, id int, input ScannerInput) (*ent.Scanner, error) {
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
		return nil, fmt.Errorf("update scanner %d: %w", id, err)
	}
	return r.Get(ctx, id)
}

func (r *entRepository) Patch(ctx context.Context, id int, input ScannerPatchInput) (*ent.Scanner, error) {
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
		return nil, fmt.Errorf("patch scanner %d: %w", id, err)
	}
	return r.Get(ctx, id)
}

func (r *entRepository) SetStatus(ctx context.Context, id int, status string) (*ent.Scanner, error) {
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin scanner status transaction: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.Client().Scanner.Query().Where(scanner.ID(id), scanner.DeletedAtIsNil()).Only(ctx); err != nil {
		return nil, fmt.Errorf("find scanner %d: %w", id, err)
	}
	activeMaintenance, err := tx.Client().ScannerMaintenance.Query().Where(
		scannermaintenance.HasScannerWith(scanner.ID(id)),
		scannermaintenance.StatusIn(scannermaintenance.StatusReported, scannermaintenance.StatusInProgress),
	).Exist(ctx)
	if err != nil {
		return nil, fmt.Errorf("check active maintenance for scanner %d: %w", id, err)
	}
	if activeMaintenance && status != string(scanner.StatusMaintenance) {
		return nil, ErrActiveMaintenance
	}
	if _, err := tx.Client().Scanner.UpdateOneID(id).
		Where(scanner.StatusNEQ(scanner.StatusInUse)).
		SetStatus(scanner.Status(status)).
		Save(ctx); err != nil {
		if ent.IsNotFound(err) {
			return nil, ErrUnavailable
		}
		return nil, fmt.Errorf("set scanner %d status: %w", id, err)
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit scanner status transaction: %w", err)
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

func (r *entRepository) Restore(ctx context.Context, id int) (*ent.Scanner, error) {
	if _, err := r.client.Scanner.UpdateOneID(id).Where(scanner.DeletedAtNotNil()).
		ClearDeletedAt().
		ClearDeletedByID().
		Save(ctx); err != nil {
		return nil, fmt.Errorf("restore scanner %d: %w", id, err)
	}
	return r.Get(ctx, id)
}

func (r *entRepository) History(ctx context.Context, id int, page pagination.Params, filters HistoryFilters) ([]*ent.ScannerTransaction, error) {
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
	return query.
		WithUser().
		WithScanner().
		Order(order).
		Limit(page.Limit + 1).
		All(ctx)
}

func (r *entRepository) ListMaintenance(ctx context.Context, page pagination.Params, scannerID int, filters MaintenanceFilters) ([]*ent.ScannerMaintenance, error) {
	query := r.client.ScannerMaintenance.Query().WithScanner()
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
	return query.Order(order).Limit(page.Limit + 1).All(ctx)
}

func (r *entRepository) ReportMaintenance(ctx context.Context, scannerID, reporterID int, issue string) (*ent.ScannerMaintenance, error) {
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin scanner maintenance transaction: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	device, err := tx.Client().Scanner.Query().Where(scanner.ID(scannerID), scanner.DeletedAtIsNil()).Only(ctx)
	if err != nil {
		return nil, fmt.Errorf("find scanner %d: %w", scannerID, err)
	}
	if device.Status == scanner.StatusInUse {
		return nil, ErrUnavailable
	}
	active, err := tx.Client().ScannerMaintenance.Query().Where(
		scannermaintenance.HasScannerWith(scanner.ID(scannerID)),
		scannermaintenance.StatusIn(scannermaintenance.StatusReported, scannermaintenance.StatusInProgress),
	).Exist(ctx)
	if err != nil {
		return nil, fmt.Errorf("check active maintenance for scanner %d: %w", scannerID, err)
	}
	if active {
		return nil, ErrActiveMaintenance
	}
	if _, err := tx.Client().Scanner.UpdateOneID(scannerID).
		Where(scanner.DeletedAtIsNil()).
		Where(scanner.StatusNEQ(scanner.StatusInUse)).
		SetStatus(scanner.StatusMaintenance).
		Save(ctx); err != nil {
		return nil, ErrUnavailable
	}
	created, err := tx.Client().ScannerMaintenance.Create().
		SetScannerID(scannerID).
		SetReportedByID(reporterID).
		SetIssue(issue).
		Save(ctx)
	if err != nil {
		return nil, fmt.Errorf("create scanner maintenance request: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit scanner maintenance request: %w", err)
	}
	return r.client.ScannerMaintenance.Query().Where(scannermaintenance.ID(created.ID)).WithScanner().Only(ctx)
}

func (r *entRepository) UpdateMaintenance(ctx context.Context, scannerID, recordID int, input MaintenanceUpdateInput) (*ent.ScannerMaintenance, error) {
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin scanner maintenance update: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	record, err := tx.Client().ScannerMaintenance.Query().Where(
		scannermaintenance.ID(recordID),
		scannermaintenance.HasScannerWith(scanner.ID(scannerID)),
	).Only(ctx)
	if err != nil {
		return nil, fmt.Errorf("find scanner maintenance record %d: %w", recordID, err)
	}
	if record.Status == scannermaintenance.StatusCompleted {
		return nil, ErrMaintenanceTransition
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

	if input.Status != nil {
		target := scannermaintenance.Status(*input.Status)
		switch {
		case target == record.Status:
		case record.Status == scannermaintenance.StatusReported && target == scannermaintenance.StatusInProgress:
			update.SetStartedAt(time.Now().UTC())
		case record.Status == scannermaintenance.StatusInProgress && target == scannermaintenance.StatusCompleted:
			repairNotes := record.RepairNotes
			if input.RepairNotes != nil {
				repairNotes = *input.RepairNotes
			}
			if strings.TrimSpace(repairNotes) == "" {
				return nil, fmt.Errorf("%w: repair_notes are required to complete maintenance", ErrInvalidInput)
			}
			update.SetCompletedAt(time.Now().UTC())
		default:
			return nil, ErrMaintenanceTransition
		}
		update.SetStatus(target)
	}
	if _, err := update.Save(ctx); err != nil {
		if ent.IsNotFound(err) {
			return nil, ErrMaintenanceTransition
		}
		return nil, fmt.Errorf("update scanner maintenance record %d: %w", recordID, err)
	}

	if input.Status != nil && *input.Status == string(scannermaintenance.StatusCompleted) {
		if _, err := tx.Client().Scanner.UpdateOneID(scannerID).
			Where(scanner.StatusEQ(scanner.StatusMaintenance)).
			SetStatus(scanner.StatusAvailable).
			Save(ctx); err != nil {
			return nil, ErrMaintenanceTransition
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit scanner maintenance update: %w", err)
	}
	return r.client.ScannerMaintenance.Query().Where(scannermaintenance.ID(recordID)).WithScanner().Only(ctx)
}

func (r *entRepository) Checkout(ctx context.Context, scannerID, userID int) (*ent.ScannerTransaction, error) {
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin scanner checkout transaction: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	device, err := tx.Client().Scanner.Query().Where(scanner.ID(scannerID), scanner.DeletedAtIsNil()).Only(ctx)
	if err != nil {
		return nil, fmt.Errorf("find scanner %d: %w", scannerID, err)
	}
	if device.Status != scanner.StatusAvailable {
		return nil, ErrUnavailable
	}
	if _, err := tx.Client().Scanner.UpdateOneID(scannerID).
		Where(scanner.DeletedAtIsNil()).
		Where(scanner.StatusEQ(scanner.StatusAvailable)).
		SetStatus(scanner.StatusInUse).
		Save(ctx); err != nil {
		return nil, ErrUnavailable
	}
	checkout, err := tx.Client().ScannerTransaction.Create().
		SetScannerID(scannerID).
		SetUserID(userID).
		Save(ctx)
	if err != nil {
		return nil, fmt.Errorf("record scanner checkout: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit scanner checkout: %w", err)
	}
	return r.client.ScannerTransaction.Query().Where(scannertransaction.ID(checkout.ID)).WithUser().WithScanner().Only(ctx)
}

func (r *entRepository) Return(ctx context.Context, scannerID, userID int) (*ent.ScannerTransaction, error) {
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin scanner return transaction: %w", err)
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
		return nil, ErrNotCheckedOut
	}
	if err != nil {
		return nil, fmt.Errorf("find active checkout for scanner %d: %w", scannerID, err)
	}
	owner, err := active.Edges.UserOrErr()
	if err != nil {
		return nil, fmt.Errorf("load scanner checkout owner: %w", err)
	}
	if owner.ID != userID {
		return nil, ErrCheckoutOwnerMismatch
	}
	device, err := tx.Client().Scanner.Query().Where(scanner.ID(scannerID), scanner.DeletedAtIsNil()).Only(ctx)
	if err != nil {
		return nil, fmt.Errorf("find scanner %d: %w", scannerID, err)
	}
	returnedAt := time.Now().UTC()
	if _, err := active.Update().SetReturnedAt(returnedAt).Save(ctx); err != nil {
		return nil, fmt.Errorf("record scanner return: %w", err)
	}
	if _, err := tx.Client().Scanner.UpdateOneID(device.ID).Where(scanner.DeletedAtIsNil()).SetStatus(scanner.StatusAvailable).Save(ctx); err != nil {
		return nil, fmt.Errorf("mark scanner available: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit scanner return: %w", err)
	}
	return r.client.ScannerTransaction.Query().Where(scannertransaction.ID(active.ID)).WithUser().WithScanner().Only(ctx)
}

func optionalString(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}
