package overview

import "time"

type Overview struct {
	Users          UserCounts    `json:"users"`
	Scanners       ScannerCounts `json:"scanners"`
	Usage          UsageCounts   `json:"usage"`
	RecentActivity []Activity    `json:"recent_activity"`
}

type UserCounts struct {
	Total int `json:"total"`
}

type ScannerCounts struct {
	Total       int `json:"total"`
	Available   int `json:"available"`
	InUse       int `json:"in_use"`
	Maintenance int `json:"maintenance"`
	Broken      int `json:"broken"`
}

type UsageCounts struct {
	ActiveCheckouts int `json:"active_checkouts"`
	TotalRecords    int `json:"total_records"`
}

type Activity struct {
	ID           int        `json:"id"`
	ScannerID    int        `json:"scanner_id"`
	AssetTag     string     `json:"asset_tag"`
	UserID       int        `json:"user_id"`
	UserName     string     `json:"user_name"`
	Username     string     `json:"username"`
	CheckedOutAt time.Time  `json:"checked_out_at"`
	ReturnedAt   *time.Time `json:"returned_at,omitempty"`
}
