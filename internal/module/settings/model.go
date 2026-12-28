package settings

import "time"

const singleSessionSettingKey = "auth.single_session_per_user"

type SessionPolicy struct {
	SingleSessionPerUser bool       `json:"single_session_per_user"`
	UpdatedAt            *time.Time `json:"updated_at,omitempty"`
	UpdatedByID          *int       `json:"updated_by_id,omitempty"`
}

type UpdateSessionPolicyInput struct {
	SingleSessionPerUser bool `json:"single_session_per_user"`
}

type SettingRecord struct {
	Key         string
	Value       bool
	UpdatedAt   time.Time
	UpdatedByID int
}
