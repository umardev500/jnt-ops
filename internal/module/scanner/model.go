package scanner

import "time"

type ScannerInput struct {
	AssetTag       string `json:"asset_tag"`
	Name           string `json:"name"`
	Model          string `json:"model"`
	SerialNumber   string `json:"serial_number"`
	AndroidID      string `json:"android_id"`
	Manufacturer   string `json:"manufacturer"`
	Brand          string `json:"brand"`
	Device         string `json:"device"`
	Product        string `json:"product"`
	AndroidVersion string `json:"android_version"`
	SDKInt         int    `json:"sdk_int"`
}

// ScannerPatchInput contains only the fields supplied for a partial update.
// Empty strings clear optional fields.
type ScannerPatchInput struct {
	AssetTag       *string `json:"asset_tag"`
	Name           *string `json:"name"`
	Model          *string `json:"model"`
	SerialNumber   *string `json:"serial_number"`
	AndroidID      *string `json:"android_id"`
	Manufacturer   *string `json:"manufacturer"`
	Brand          *string `json:"brand"`
	Device         *string `json:"device"`
	Product        *string `json:"product"`
	AndroidVersion *string `json:"android_version"`
	SDKInt         *int    `json:"sdk_int"`
}

type StatusInput struct {
	Status string `json:"status"`
}

type ListFilters struct {
	Status  string
	Deleted *bool
}

type HistoryFilters struct {
	UserID int
	Active *bool
}

type MaintenanceReportInput struct {
	Issue string `json:"issue"`
}

type MaintenanceUpdateInput struct {
	Status          *string `json:"status,omitempty"`
	Diagnosis       *string `json:"diagnosis,omitempty"`
	RepairNotes     *string `json:"repair_notes,omitempty"`
	ServiceProvider *string `json:"service_provider,omitempty"`
	CostCents       *int    `json:"cost_cents,omitempty"`
}

type MaintenanceFilters struct {
	Status string
}

type UserSummary struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	Username string `json:"username,omitempty"`
}

type Scanner struct {
	ID                int          `json:"id"`
	AssetTag          string       `json:"asset_tag"`
	Name              string       `json:"name"`
	Model             string       `json:"model"`
	SerialNumber      string       `json:"serial_number,omitempty"`
	AndroidID         *string      `json:"android_id"`
	Manufacturer      string       `json:"manufacturer"`
	Brand             string       `json:"brand"`
	Device            string       `json:"device"`
	Product           string       `json:"product"`
	AndroidVersion    string       `json:"android_version"`
	SDKInt            int          `json:"sdk_int"`
	Status            string       `json:"status"`
	DeletedAt         *time.Time   `json:"deleted_at,omitempty"`
	DeletedByID       *int         `json:"deleted_by_id,omitempty"`
	CurrentUser       *UserSummary `json:"current_user,omitempty"`
	CurrentCheckoutAt *time.Time   `json:"current_checkout_at,omitempty"`
	LastUsedBy        *UserSummary `json:"last_used_by,omitempty"`
}

type UsageTransaction struct {
	ID           int         `json:"id"`
	ScannerID    int         `json:"scanner_id"`
	AssetTag     string      `json:"asset_tag"`
	User         UserSummary `json:"user"`
	CheckedOutAt time.Time   `json:"checked_out_at"`
	ReturnedAt   *time.Time  `json:"returned_at,omitempty"`
}

type MaintenanceRecord struct {
	ID              int        `json:"id"`
	ScannerID       int        `json:"scanner_id"`
	AssetTag        string     `json:"asset_tag"`
	ScannerName     string     `json:"scanner_name"`
	ReportedByID    int        `json:"reported_by_id"`
	Issue           string     `json:"issue"`
	Status          string     `json:"status"`
	Diagnosis       string     `json:"diagnosis,omitempty"`
	RepairNotes     string     `json:"repair_notes,omitempty"`
	ServiceProvider string     `json:"service_provider,omitempty"`
	CostCents       *int       `json:"cost_cents,omitempty"`
	ReportedAt      time.Time  `json:"reported_at"`
	StartedAt       *time.Time `json:"started_at,omitempty"`
	CompletedAt     *time.Time `json:"completed_at,omitempty"`
}
