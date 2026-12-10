package seed

import (
	"context"
	"fmt"
	"time"

	"github.com/umardev500/jnt-ops/internal/ent"
	"github.com/umardev500/jnt-ops/internal/ent/scanner"
	"github.com/umardev500/jnt-ops/internal/ent/scannermaintenance"
	"github.com/umardev500/jnt-ops/internal/ent/scannertransaction"
	"github.com/umardev500/jnt-ops/internal/ent/user"
)

type scannerSeed struct {
	assetTag     string
	name         string
	model        string
	serialNumber string
	status       scanner.Status
	withHistory  bool
}

var developmentScanners = []scannerSeed{
	{
		assetTag:     "SCN-DEMO-001",
		name:         "Warehouse Scanner 1",
		model:        "Zebra TC22",
		serialNumber: "SN-SCN-DEMO-001",
		status:       scanner.StatusAvailable,
		withHistory:  true,
	},
	{
		assetTag:     "SCN-DEMO-002",
		name:         "Warehouse Scanner 2",
		model:        "Zebra TC22",
		serialNumber: "SN-SCN-DEMO-002",
		status:       scanner.StatusMaintenance,
	},
	{
		assetTag:     "SCN-DEMO-003",
		name:         "Packing Scanner 1",
		model:        "Honeywell CT45",
		serialNumber: "SN-SCN-DEMO-003",
		status:       scanner.StatusBroken,
	},
}

// SeedDevelopmentScanners creates sample scanner inventory and one completed
// checkout so the current status, previous user, and history views have data.
// Existing scanner records and usage history are preserved.
func SeedDevelopmentScanners(ctx context.Context, client *ent.Client) error {
	tx, err := client.Tx(ctx)
	if err != nil {
		return fmt.Errorf("begin development scanner seed transaction: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	developmentUser, err := tx.Client().User.Query().Where(user.Username(developmentUsername)).Only(ctx)
	if err != nil {
		return fmt.Errorf("find development user for scanner seed: %w", err)
	}

	for _, spec := range developmentScanners {
		device, err := ensureDevelopmentScanner(ctx, tx.Client(), spec)
		if err != nil {
			return err
		}
		if !spec.withHistory {
			if spec.status == scanner.StatusMaintenance {
				hasMaintenance, err := tx.Client().ScannerMaintenance.Query().Where(
					scannermaintenance.HasScannerWith(scanner.ID(device.ID)),
				).Exist(ctx)
				if err != nil {
					return fmt.Errorf("check scanner seed maintenance for %s: %w", spec.assetTag, err)
				}
				if !hasMaintenance {
					if _, err := tx.Client().ScannerMaintenance.Create().
						SetScanner(device).
						SetReportedByID(developmentUser.ID).
						SetIssue("Demo maintenance request: inspect the scanner before returning it to service").
						Save(ctx); err != nil {
						return fmt.Errorf("create scanner seed maintenance for %s: %w", spec.assetTag, err)
					}
				}
			}
			continue
		}
		hasHistory, err := tx.Client().ScannerTransaction.Query().
			Where(scannertransaction.HasScannerWith(scanner.ID(device.ID))).
			Exist(ctx)
		if err != nil {
			return fmt.Errorf("check scanner seed history for %s: %w", spec.assetTag, err)
		}
		if hasHistory {
			continue
		}

		checkedOutAt := time.Now().UTC().Add(-48 * time.Hour)
		returnedAt := checkedOutAt.Add(time.Hour)
		if _, err := tx.Client().ScannerTransaction.Create().
			SetScanner(device).
			SetUser(developmentUser).
			SetCheckedOutAt(checkedOutAt).
			SetReturnedAt(returnedAt).
			Save(ctx); err != nil {
			return fmt.Errorf("create scanner seed history for %s: %w", spec.assetTag, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit development scanner seed: %w", err)
	}
	return nil
}

func ensureDevelopmentScanner(ctx context.Context, client *ent.Client, spec scannerSeed) (*ent.Scanner, error) {
	device, err := client.Scanner.Query().Where(scanner.AssetTag(spec.assetTag)).Only(ctx)
	if err == nil {
		return device, nil
	}
	if !ent.IsNotFound(err) {
		return nil, fmt.Errorf("find development scanner %s: %w", spec.assetTag, err)
	}

	device, err = client.Scanner.Create().
		SetAssetTag(spec.assetTag).
		SetName(spec.name).
		SetModel(spec.model).
		SetSerialNumber(spec.serialNumber).
		SetStatus(spec.status).
		Save(ctx)
	if err != nil {
		return nil, fmt.Errorf("create development scanner %s: %w", spec.assetTag, err)
	}
	return device, nil
}
