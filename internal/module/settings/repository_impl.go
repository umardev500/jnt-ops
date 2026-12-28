package settings

import (
	"context"
	"fmt"
	"strconv"

	"github.com/umardev500/jnt-ops/internal/ent"
	"github.com/umardev500/jnt-ops/internal/ent/systemsetting"
)

type repositoryImpl struct {
	client *ent.Client
}

func NewRepository(client *ent.Client) Repository {
	return &repositoryImpl{client: client}
}

func (r *repositoryImpl) GetBool(ctx context.Context, key string) (SettingRecord, error) {
	entity, err := r.client.SystemSetting.Query().Where(systemsetting.Key(key)).Only(ctx)
	if ent.IsNotFound(err) {
		return SettingRecord{}, ErrSettingNotFound
	}
	if err != nil {
		return SettingRecord{}, fmt.Errorf("query system setting %q: %w", key, err)
	}
	value, err := strconv.ParseBool(entity.Value)
	if err != nil {
		return SettingRecord{}, fmt.Errorf("parse system setting %q as boolean: %w", key, err)
	}
	return SettingRecord{Key: entity.Key, Value: value, UpdatedAt: entity.UpdatedAt, UpdatedByID: entity.UpdatedByID}, nil
}

func (r *repositoryImpl) SetBool(ctx context.Context, key string, value bool, actorID int) (SettingRecord, error) {
	entity, err := r.client.SystemSetting.Query().Where(systemsetting.Key(key)).Only(ctx)
	if err == nil {
		entity, err = r.client.SystemSetting.UpdateOneID(entity.ID).
			SetValue(strconv.FormatBool(value)).SetUpdatedByID(actorID).Save(ctx)
	} else if ent.IsNotFound(err) {
		entity, err = r.client.SystemSetting.Create().
			SetKey(key).SetValue(strconv.FormatBool(value)).SetUpdatedByID(actorID).Save(ctx)
		if ent.IsConstraintError(err) {
			entity, err = r.client.SystemSetting.Query().Where(systemsetting.Key(key)).Only(ctx)
			if err == nil {
				entity, err = r.client.SystemSetting.UpdateOneID(entity.ID).
					SetValue(strconv.FormatBool(value)).SetUpdatedByID(actorID).Save(ctx)
			}
		}
	}
	if err != nil {
		return SettingRecord{}, fmt.Errorf("persist system setting %q: %w", key, err)
	}
	return SettingRecord{Key: entity.Key, Value: value, UpdatedAt: entity.UpdatedAt, UpdatedByID: entity.UpdatedByID}, nil
}
