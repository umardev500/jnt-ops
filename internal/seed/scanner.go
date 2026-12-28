package seed

import (
	"context"
	"fmt"
	"time"

	"github.com/umardev500/jnt-ops/internal/ent"
	"github.com/umardev500/jnt-ops/internal/ent/scanner"
	"github.com/umardev500/jnt-ops/internal/ent/scannermaintenance"
	"github.com/umardev500/jnt-ops/internal/ent/scannermaintenancestep"
	"github.com/umardev500/jnt-ops/internal/ent/scannertransaction"
	"github.com/umardev500/jnt-ops/internal/ent/user"
)

type scannerSeed struct {
	assetTag       string
	name           string
	model          string
	serialNumber   string
	androidID      string
	manufacturer   string
	brand          string
	device         string
	product        string
	androidVersion string
	sdkInt         int
	status         scanner.Status
	withHistory    bool
}

type scannerDeviceSpec struct {
	model, manufacturer, brand, device, product, androidVersion string
	sdkInt                                                      int
}

var (
	zebraTC22     = scannerDeviceSpec{"Zebra TC22", "Zebra Technologies", "Zebra", "TC22", "TC22", "13", 33}
	zebraTC27     = scannerDeviceSpec{"Zebra TC27", "Zebra Technologies", "Zebra", "TC27", "TC27", "13", 33}
	honeywellCT45 = scannerDeviceSpec{"Honeywell CT45", "Honeywell", "Honeywell", "CT45", "CT45", "12", 31}
)

func demoScanner(number int, name string, device scannerDeviceSpec, status scanner.Status, history bool) scannerSeed {
	return scannerSeed{
		assetTag: fmt.Sprintf("SCN-DEMO-%03d", number), name: name, model: device.model,
		serialNumber: fmt.Sprintf("SN-SCN-DEMO-%03d", number), androidID: fmt.Sprintf("%016x", number),
		manufacturer: device.manufacturer, brand: device.brand, device: device.device,
		product: device.product, androidVersion: device.androidVersion, sdkInt: device.sdkInt,
		status: status, withHistory: history,
	}
}

var developmentScanners = []scannerSeed{
	demoScanner(1, "Warehouse Scanner 1", zebraTC22, scanner.StatusAvailable, true),
	demoScanner(2, "Warehouse Scanner 2", zebraTC22, scanner.StatusMaintenance, false),
	demoScanner(3, "Packing Scanner 1", honeywellCT45, scanner.StatusBroken, false),
	demoScanner(4, "Warehouse Scanner 3", zebraTC27, scanner.StatusAvailable, true),
	demoScanner(5, "Receiving Scanner 1", honeywellCT45, scanner.StatusAvailable, false),
	demoScanner(6, "Receiving Scanner 2", zebraTC22, scanner.StatusAvailable, false),
	demoScanner(7, "Dispatch Scanner 1", zebraTC27, scanner.StatusAvailable, true),
	demoScanner(8, "Dispatch Scanner 2", honeywellCT45, scanner.StatusMaintenance, false),
	demoScanner(9, "Packing Scanner 2", zebraTC22, scanner.StatusAvailable, false),
	demoScanner(10, "Packing Scanner 3", zebraTC27, scanner.StatusAvailable, false),
	demoScanner(11, "Sorting Scanner 1", honeywellCT45, scanner.StatusAvailable, true),
	demoScanner(12, "Sorting Scanner 2", zebraTC22, scanner.StatusBroken, false),
	demoScanner(13, "Inventory Scanner 1", zebraTC27, scanner.StatusAvailable, false),
	demoScanner(14, "Inventory Scanner 2", honeywellCT45, scanner.StatusMaintenance, false),
	demoScanner(15, "Returns Scanner 1", zebraTC22, scanner.StatusAvailable, false),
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
					maintenance, err := tx.Client().ScannerMaintenance.Create().
						SetScanner(device).
						SetReportedByID(developmentUser.ID).
						SetIssue("Demo maintenance request: inspect the scanner before returning it to service").
						Save(ctx)
					if err != nil {
						return fmt.Errorf("create scanner seed maintenance for %s: %w", spec.assetTag, err)
					}
					if _, err := tx.Client().ScannerMaintenanceStep.Create().
						SetMaintenanceID(maintenance.ID).
						SetActorID(developmentUser.ID).
						SetStatus(scannermaintenancestep.StatusReported).
						Save(ctx); err != nil {
						return fmt.Errorf("create scanner seed maintenance step: %w", err)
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
		SetAndroidID(spec.androidID).
		SetManufacturer(spec.manufacturer).
		SetBrand(spec.brand).
		SetDevice(spec.device).
		SetProduct(spec.product).
		SetAndroidVersion(spec.androidVersion).
		SetSdkInt(spec.sdkInt).
		SetStatus(spec.status).
		Save(ctx)
	if err != nil {
		return nil, fmt.Errorf("create development scanner %s: %w", spec.assetTag, err)
	}
	return device, nil
}
