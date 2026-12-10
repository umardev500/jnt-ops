package scanner

import (
	"context"
	"errors"
	"fmt"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/umardev500/jnt-ops/internal/ent"
	"github.com/umardev500/jnt-ops/internal/ent/scanner"
	"github.com/umardev500/jnt-ops/internal/ent/scannertransaction"
	userent "github.com/umardev500/jnt-ops/internal/ent/user"
	"github.com/umardev500/jnt-ops/internal/platform/pagination"
)

var (
	ErrUnavailable           = errors.New("scanner is not available")
	ErrNotCheckedOut         = errors.New("scanner is not checked out")
	ErrCheckoutOwnerMismatch = errors.New("scanner is checked out by another user")
	ErrHasHistory            = errors.New("scanner has usage history and cannot be deleted")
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
		))
	}
	if filters.Status != "" {
		query.Where(scanner.StatusEQ(scanner.Status(filters.Status)))
	}
	if page.BeforeID > 0 {
		query.Where(scanner.IDLT(page.BeforeID))
	}
	return query.Order(scanner.ByID(sql.OrderDesc())).Limit(page.Limit + 1).All(ctx)
}

func (r *entRepository) Get(ctx context.Context, id int) (*ent.Scanner, error) {
	return r.client.Scanner.Query().
		Where(scanner.ID(id)).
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
	entity, err := create.Save(ctx)
	if err != nil {
		return nil, fmt.Errorf("create scanner: %w", err)
	}
	return r.Get(ctx, entity.ID)
}

func (r *entRepository) Update(ctx context.Context, id int, input ScannerInput) (*ent.Scanner, error) {
	update := r.client.Scanner.UpdateOneID(id).SetAssetTag(input.AssetTag).SetName(input.Name)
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
	if _, err := update.Save(ctx); err != nil {
		return nil, fmt.Errorf("update scanner %d: %w", id, err)
	}
	return r.Get(ctx, id)
}

func (r *entRepository) SetStatus(ctx context.Context, id int, status string) (*ent.Scanner, error) {
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin scanner status transaction: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.Client().Scanner.Query().Where(scanner.ID(id)).Only(ctx); err != nil {
		return nil, fmt.Errorf("find scanner %d: %w", id, err)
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

func (r *entRepository) Delete(ctx context.Context, id int) error {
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
	if err := r.client.Scanner.DeleteOneID(id).Exec(ctx); err != nil {
		return fmt.Errorf("delete scanner %d: %w", id, err)
	}
	return nil
}

func (r *entRepository) History(ctx context.Context, id int, page pagination.Params, filters HistoryFilters) ([]*ent.ScannerTransaction, error) {
	if _, err := r.client.Scanner.Query().Where(scanner.ID(id)).Only(ctx); err != nil {
		return nil, fmt.Errorf("find scanner %d: %w", id, err)
	}
	query := r.client.ScannerTransaction.Query().Where(scannertransaction.HasScannerWith(scanner.ID(id)))
	if page.Search != "" {
		query.Where(scannertransaction.HasUserWith(userent.Or(
			userent.NameContainsFold(page.Search),
			userent.UsernameContainsFold(page.Search),
		)))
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
	return query.
		WithUser().
		WithScanner().
		Order(scannertransaction.ByID(sql.OrderDesc())).
		Limit(page.Limit + 1).
		All(ctx)
}

func (r *entRepository) Checkout(ctx context.Context, scannerID, userID int) (*ent.ScannerTransaction, error) {
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin scanner checkout transaction: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	device, err := tx.Client().Scanner.Query().Where(scanner.ID(scannerID)).Only(ctx)
	if err != nil {
		return nil, fmt.Errorf("find scanner %d: %w", scannerID, err)
	}
	if device.Status != scanner.StatusAvailable {
		return nil, ErrUnavailable
	}
	if _, err := tx.Client().Scanner.UpdateOneID(scannerID).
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
			scannertransaction.HasScannerWith(scanner.ID(scannerID)),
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
	device, err := tx.Client().Scanner.Query().Where(scanner.ID(scannerID)).Only(ctx)
	if err != nil {
		return nil, fmt.Errorf("find scanner %d: %w", scannerID, err)
	}
	returnedAt := time.Now().UTC()
	if _, err := active.Update().SetReturnedAt(returnedAt).Save(ctx); err != nil {
		return nil, fmt.Errorf("record scanner return: %w", err)
	}
	if _, err := tx.Client().Scanner.UpdateOneID(device.ID).SetStatus(scanner.StatusAvailable).Save(ctx); err != nil {
		return nil, fmt.Errorf("mark scanner available: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit scanner return: %w", err)
	}
	return r.client.ScannerTransaction.Query().Where(scannertransaction.ID(active.ID)).WithUser().WithScanner().Only(ctx)
}
