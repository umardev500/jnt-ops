package scanner

import "time"

type ScannerInput struct {
	AssetTag     string `json:"asset_tag"`
	Name         string `json:"name"`
	Model        string `json:"model"`
	SerialNumber string `json:"serial_number"`
}

type StatusInput struct {
	Status string `json:"status"`
}

type ListFilters struct {
	Status string
}

type HistoryFilters struct {
	UserID int
	Active *bool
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
	Model             string       `json:"model,omitempty"`
	SerialNumber      string       `json:"serial_number,omitempty"`
	Status            string       `json:"status"`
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
