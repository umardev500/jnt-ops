package settings

import "context"

type Repository interface {
	GetBool(context.Context, string) (SettingRecord, error)
	List(context.Context) ([]SettingRecord, error)
	SetBool(context.Context, string, bool, int) (SettingRecord, error)
}

type Cache interface {
	GetBool(context.Context, string) (bool, bool, error)
	SetBool(context.Context, string, bool) error
	Delete(context.Context, string) error
	Close() error
}
