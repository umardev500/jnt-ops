package settings

import (
	"context"
	"fmt"
	"strconv"

	"entgo.io/ent/dialect/sql"
	"github.com/umardev500/jnt-ops/internal/ent"
	"github.com/umardev500/jnt-ops/internal/ent/systemsetting"
)

type repositoryImpl struct {
	client *ent.Client
}

func (r *repositoryImpl) List(ctx context.Context) ([]SettingRecord, error) {
	entities, err := r.client.SystemSetting.Query().
		WithUpdatedBy().
		Order(systemsetting.ByKey(sql.OrderAsc())).
		All(ctx)
	if err != nil {
		return nil, fmt.Errorf("list system settings: %w", err)
	}
	records := make([]SettingRecord, 0, len(entities))
	for _, entity := range entities {
		value, err := strconv.ParseBool(entity.Value)
		if err != nil {
			return nil, fmt.Errorf("parse system setting %q as boolean: %w", entity.Key, err)
		}
		record := SettingRecord{
			Key: entity.Key, Value: value, UpdatedAt: entity.UpdatedAt, UpdatedByID: entity.UpdatedByID,
		}
		if updatedBy, err := entity.Edges.UpdatedByOrErr(); err == nil {
			record.UpdatedBy = &SettingUserSummary{
				ID: updatedBy.ID, Name: updatedBy.Name, Username: updatedBy.Username,
			}
		}
		records = append(records, record)
	}
	return records, nil
}

func NewRepository(client *ent.Client) Repository {
	return &repositoryImpl{client: client}
}

func (r *repositoryImpl) GetBool(ctx context.Context, key string) (SettingRecord, error) {
	entity, err := r.client.SystemSetting.Query().Where(systemsetting.Key(key)).WithUpdatedBy().Only(ctx)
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
	return settingRecordFromEntity(entity, value), nil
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
	entity, err = r.client.SystemSetting.Query().Where(systemsetting.ID(entity.ID)).WithUpdatedBy().Only(ctx)
	if err != nil {
		return SettingRecord{}, fmt.Errorf("load updater for system setting %q: %w", key, err)
	}
	return settingRecordFromEntity(entity, value), nil
}

func settingRecordFromEntity(entity *ent.SystemSetting, value bool) SettingRecord {
	record := SettingRecord{
		Key: entity.Key, Value: value, UpdatedAt: entity.UpdatedAt, UpdatedByID: entity.UpdatedByID,
	}
	if updatedBy, err := entity.Edges.UpdatedByOrErr(); err == nil {
		record.UpdatedBy = &SettingUserSummary{ID: updatedBy.ID, Name: updatedBy.Name, Username: updatedBy.Username}
	}
	return record
}
