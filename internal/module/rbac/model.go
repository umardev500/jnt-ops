package rbac

import "time"

type RoleInput struct {
	Name        string `json:"name" validate:"required,min=2,max=80"`
	Description string `json:"description" validate:"max=500"`
}

type Permission struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
}

type PermissionCatalog struct {
	Permissions []string `json:"permissions"`
}

type Feature struct {
	ID          int          `json:"id"`
	Name        string       `json:"name"`
	Description string       `json:"description,omitempty"`
	Enabled     bool         `json:"enabled"`
	Permissions []Permission `json:"permissions,omitempty"`
}

type Role struct {
	ID          int          `json:"id"`
	Name        string       `json:"name"`
	Description string       `json:"description,omitempty"`
	Permissions []Permission `json:"permissions"`
	DeletedAt   *time.Time   `json:"deleted_at,omitempty"`
	DeletedByID *int         `json:"deleted_by_id,omitempty"`
}
