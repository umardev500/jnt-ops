package overview

import (
	"context"
	"fmt"

	"entgo.io/ent/dialect/sql"
	"github.com/umardev500/jnt-ops/internal/ent"
	"github.com/umardev500/jnt-ops/internal/ent/scanner"
	"github.com/umardev500/jnt-ops/internal/ent/scannertransaction"
)

type repositoryImpl struct {
	client *ent.Client
}

func NewRepository(client *ent.Client) Repository {
	return &repositoryImpl{client: client}
}

func (r *repositoryImpl) Get(ctx context.Context) (Overview, error) {
	var result Overview
	var err error

	if result.Users.Total, err = r.client.User.Query().Count(ctx); err != nil {
		return Overview{}, fmt.Errorf("count users: %w", err)
	}
	if result.Scanners.Total, err = r.client.Scanner.Query().Count(ctx); err != nil {
		return Overview{}, fmt.Errorf("count scanners: %w", err)
	}
	if result.Scanners.Available, err = r.client.Scanner.Query().Where(scanner.StatusEQ(scanner.StatusAvailable)).Count(ctx); err != nil {
		return Overview{}, fmt.Errorf("count available scanners: %w", err)
	}
	if result.Scanners.InUse, err = r.client.Scanner.Query().Where(scanner.StatusEQ(scanner.StatusInUse)).Count(ctx); err != nil {
		return Overview{}, fmt.Errorf("count scanners in use: %w", err)
	}
	if result.Scanners.Maintenance, err = r.client.Scanner.Query().Where(scanner.StatusEQ(scanner.StatusMaintenance)).Count(ctx); err != nil {
		return Overview{}, fmt.Errorf("count scanners under maintenance: %w", err)
	}
	if result.Scanners.Broken, err = r.client.Scanner.Query().Where(scanner.StatusEQ(scanner.StatusBroken)).Count(ctx); err != nil {
		return Overview{}, fmt.Errorf("count broken scanners: %w", err)
	}
	if result.Usage.TotalRecords, err = r.client.ScannerTransaction.Query().Count(ctx); err != nil {
		return Overview{}, fmt.Errorf("count scanner usage records: %w", err)
	}
	if result.Usage.ActiveCheckouts, err = r.client.ScannerTransaction.Query().Where(scannertransaction.ReturnedAtIsNil()).Count(ctx); err != nil {
		return Overview{}, fmt.Errorf("count active scanner checkouts: %w", err)
	}

	transactions, err := r.client.ScannerTransaction.Query().
		WithScanner().
		WithUser().
		Order(scannertransaction.ByID(sql.OrderDesc())).
		Limit(5).
		All(ctx)
	if err != nil {
		return Overview{}, fmt.Errorf("load recent scanner activity: %w", err)
	}
	result.RecentActivity = make([]Activity, 0, len(transactions))
	for _, transaction := range transactions {
		device, err := transaction.Edges.ScannerOrErr()
		if err != nil {
			return Overview{}, fmt.Errorf("load scanner for transaction %d: %w", transaction.ID, err)
		}
		user, err := transaction.Edges.UserOrErr()
		if err != nil {
			return Overview{}, fmt.Errorf("load user for transaction %d: %w", transaction.ID, err)
		}
		username := ""
		if user.Username != nil {
			username = *user.Username
		}
		result.RecentActivity = append(result.RecentActivity, Activity{
			ID:           transaction.ID,
			ScannerID:    device.ID,
			AssetTag:     device.AssetTag,
			UserID:       user.ID,
			UserName:     user.Name,
			Username:     username,
			CheckedOutAt: transaction.CheckedOutAt,
			ReturnedAt:   transaction.ReturnedAt,
		})
	}

	return result, nil
}
