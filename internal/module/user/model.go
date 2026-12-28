package user

import "time"

type UserInput struct {
	Name     string `json:"name" validate:"omitempty,max=100"`
	Username string `json:"username" validate:"required,min=3,max=50"`
	Email    string `json:"email" validate:"required,email,max=254"`
	Age      *int   `json:"age,omitempty" validate:"omitempty,gt=0"`
	Bio      string `json:"bio" validate:"max=500"`
	Phone    string `json:"phone" validate:"required,max=50"`
	JobTitle string `json:"job_title" validate:"max=100"`
	Password string `json:"password,omitempty" validate:"omitempty,min=8,max=72"`
	RoleIDs  []int  `json:"role_ids" validate:"required,min=1,dive,gt=0"`
}

type CreatedUser struct {
	User
	TemporaryPassword string `json:"temporary_password"`
}

type UserCSVRow struct {
	RowNumber int
	Name      string
	Username  string
	Email     string
	Phone     string
	RoleNames string
	Age       string
	Bio       string
	JobTitle  string
}

type UserImportRecord struct {
	RowNumber    int
	Name         string
	Username     string
	Email        string
	Phone        string
	RoleNames    []string
	Age          *int
	Bio          string
	JobTitle     string
	PasswordHash string
}

type SkippedUserImport struct {
	RowNumber int      `json:"row_number"`
	Username  string   `json:"username"`
	Email     string   `json:"email"`
	Reasons   []string `json:"reasons"`
}

type UserImportBatch struct {
	Users   []User
	Skipped []SkippedUserImport
}

type UserImportSummary struct {
	TotalRows    int `json:"total_rows"`
	CreatedCount int `json:"created_count"`
	SkippedCount int `json:"skipped_count"`
}

type UserImportResult struct {
	Items   []CreatedUser       `json:"items"`
	Skipped []SkippedUserImport `json:"skipped"`
	Summary UserImportSummary   `json:"summary"`
}

type ChangePasswordInput struct {
	CurrentPassword string `json:"current_password" validate:"required,min=8,max=72"`
	NewPassword     string `json:"new_password" validate:"required,min=8,max=72"`
}

type PatchInput struct {
	Name          *string `json:"name"`
	Username      *string `json:"username"`
	Email         *string `json:"email"`
	Phone         *string `json:"phone"`
	JobTitle      *string `json:"job_title"`
	Bio           *string `json:"bio"`
	Age           *int    `json:"age"`
	AddRoleIDs    []int   `json:"add_role_ids"`
	RemoveRoleIDs []int   `json:"remove_role_ids"`
}

type ProfileInput struct {
	Name     string `json:"name"`
	Bio      string `json:"bio"`
	Phone    string `json:"phone"`
	JobTitle string `json:"job_title"`
}

type ListFilters struct {
	RoleID  int
	Deleted *bool
}

type Role struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
}

type User struct {
	ID          int        `json:"id"`
	Name        string     `json:"name"`
	Username    string     `json:"username"`
	Email       string     `json:"email"`
	Age         *int       `json:"age,omitempty"`
	Bio         string     `json:"bio"`
	AvatarURL   *string    `json:"avatar_url,omitempty"`
	Phone       string     `json:"phone"`
	JobTitle    string     `json:"job_title"`
	Roles       []Role     `json:"roles"`
	DeletedAt   *time.Time `json:"deleted_at,omitempty"`
	DeletedByID *int       `json:"deleted_by_id,omitempty"`
}
