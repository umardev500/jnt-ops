package settings

import "time"

const SingleSessionPerUserKey = "auth.single_session_per_user"
const CheckoutPhotoRequiredKey = "scanners.checkout_photo_required"
const ReturnPhotoRequiredKey = "scanners.return_photo_required"

type SettingDefinition struct {
	Category            string
	CategoryLabel       string
	CategoryDescription string
	Key                 string
	Label               string
	Description         string
	DefaultValue        bool
}

func Catalog(singleSessionPerUserDefault bool) []SettingDefinition {
	return []SettingDefinition{
		{
			Category: "auth", CategoryLabel: "Authentication",
			CategoryDescription: "Control sign-in and account session behavior",
			Key:                 SingleSessionPerUserKey, Label: "One active session per user",
			Description:  "Signing in again ends the user's previous active session",
			DefaultValue: singleSessionPerUserDefault,
		},
		{
			Category: "scanners", CategoryLabel: "Scanners",
			CategoryDescription: "Control scanner checkout and return requirements",
			Key:                 CheckoutPhotoRequiredKey, Label: "Require a checkout photo",
			Description:  "Require a photo when a user checks out a scanner",
			DefaultValue: false,
		},
		{
			Category: "scanners", CategoryLabel: "Scanners",
			CategoryDescription: "Control scanner checkout and return requirements",
			Key:                 ReturnPhotoRequiredKey, Label: "Require a return photo",
			Description:  "Require a photo when a user returns a scanner",
			DefaultValue: false,
		},
	}
}

type SessionPolicy struct {
	SingleSessionPerUser bool                `json:"single_session_per_user"`
	UpdatedAt            *time.Time          `json:"updated_at,omitempty"`
	UpdatedByID          *int                `json:"updated_by_id,omitempty"`
	UpdatedBy            *SettingUserSummary `json:"updated_by,omitempty"`
}

type UpdateSessionPolicyInput struct {
	SingleSessionPerUser bool `json:"single_session_per_user"`
}

type UpdateBooleanSettingInput struct {
	Value *bool `json:"value"`
}

type SettingRecord struct {
	Key         string
	Value       bool
	UpdatedAt   time.Time
	UpdatedByID int
	UpdatedBy   *SettingUserSummary
}

type SettingUserSummary struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	Username string `json:"username"`
}

type Setting struct {
	Key         string              `json:"key"`
	Label       string              `json:"label"`
	Description string              `json:"description"`
	Type        string              `json:"type"`
	Value       bool                `json:"value"`
	UpdatedAt   *time.Time          `json:"updated_at,omitempty"`
	UpdatedByID *int                `json:"updated_by_id,omitempty"`
	UpdatedBy   *SettingUserSummary `json:"updated_by,omitempty"`
}

type SettingGroup struct {
	Category    string    `json:"category"`
	Label       string    `json:"label"`
	Description string    `json:"description"`
	Settings    []Setting `json:"settings"`
}

type SettingsList struct {
	Items []SettingGroup `json:"items"`
}
