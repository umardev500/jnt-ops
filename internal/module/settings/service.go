package settings

import (
	"context"
	"errors"
	"fmt"
)

var ErrSettingNotFound = errors.New("system setting not found")

type Service struct {
	repository                  Repository
	cache                       Cache
	defaultSingleSessionPerUser bool
}

func NewService(repository Repository, cache Cache, defaultSingleSessionPerUser bool) *Service {
	return &Service{
		repository:                  repository,
		cache:                       cache,
		defaultSingleSessionPerUser: defaultSingleSessionPerUser,
	}
}

func (s *Service) GetSessionPolicy(ctx context.Context) (SessionPolicy, error) {
	record, err := s.repository.GetBool(ctx, SingleSessionPerUserKey)
	if errors.Is(err, ErrSettingNotFound) {
		return SessionPolicy{SingleSessionPerUser: s.defaultSingleSessionPerUser}, nil
	}
	if err != nil {
		return SessionPolicy{}, fmt.Errorf("get login session policy: %w", err)
	}
	return SessionPolicy{
		SingleSessionPerUser: record.Value,
		UpdatedAt:            &record.UpdatedAt,
		UpdatedByID:          &record.UpdatedByID,
		UpdatedBy:            record.UpdatedBy,
	}, nil
}

func (s *Service) UpdateSessionPolicy(ctx context.Context, input UpdateSessionPolicyInput, actorID int) (SessionPolicy, error) {
	setting, err := s.UpdateBoolean(ctx, SingleSessionPerUserKey, input.SingleSessionPerUser, actorID)
	if err != nil {
		return SessionPolicy{}, err
	}
	return SessionPolicy{
		SingleSessionPerUser: setting.Value,
		UpdatedAt:            setting.UpdatedAt,
		UpdatedByID:          setting.UpdatedByID,
		UpdatedBy:            setting.UpdatedBy,
	}, nil
}

func (s *Service) UpdateBoolean(ctx context.Context, key string, value bool, actorID int) (Setting, error) {
	if actorID <= 0 {
		return Setting{}, fmt.Errorf("setting actor id must be positive")
	}
	definition, ok := s.definition(key)
	if !ok {
		return Setting{}, ErrSettingNotFound
	}
	record, err := s.repository.SetBool(ctx, key, value, actorID)
	if err != nil {
		return Setting{}, fmt.Errorf("save setting %q: %w", key, err)
	}
	if err := s.cache.SetBool(ctx, key, value); err != nil {
		_ = s.cache.Delete(ctx, key)
		return Setting{}, fmt.Errorf("cache setting %q: %w", key, err)
	}
	return settingFromRecord(definition, record), nil
}

func (s *Service) List(ctx context.Context) (SettingsList, error) {
	records, err := s.repository.List(ctx)
	if err != nil {
		return SettingsList{}, fmt.Errorf("list settings: %w", err)
	}
	byKey := make(map[string]SettingRecord, len(records))
	for _, record := range records {
		byKey[record.Key] = record
	}

	groups := make([]SettingGroup, 0, 2)
	groupIndexes := make(map[string]int)
	for _, definition := range Catalog(s.defaultSingleSessionPerUser) {
		groupIndex, ok := groupIndexes[definition.Category]
		if !ok {
			groupIndex = len(groups)
			groupIndexes[definition.Category] = groupIndex
			groups = append(groups, SettingGroup{
				Category: definition.Category, Label: definition.CategoryLabel,
				Description: definition.CategoryDescription, Settings: make([]Setting, 0),
			})
		}
		setting := Setting{Key: definition.Key, Label: definition.Label, Description: definition.Description, Type: "boolean", Value: definition.DefaultValue}
		if record, ok := byKey[definition.Key]; ok {
			setting = settingFromRecord(definition, record)
		}
		groups[groupIndex].Settings = append(groups[groupIndex].Settings, setting)
	}
	return SettingsList{Items: groups}, nil
}

func (s *Service) definition(key string) (SettingDefinition, bool) {
	for _, definition := range Catalog(s.defaultSingleSessionPerUser) {
		if definition.Key == key {
			return definition, true
		}
	}
	return SettingDefinition{}, false
}

func settingFromRecord(definition SettingDefinition, record SettingRecord) Setting {
	return Setting{
		Key: definition.Key, Label: definition.Label, Description: definition.Description,
		Type: "boolean", Value: record.Value, UpdatedAt: &record.UpdatedAt,
		UpdatedByID: &record.UpdatedByID, UpdatedBy: record.UpdatedBy,
	}
}

// SingleSessionPerUser implements the auth module's runtime session policy.
func (s *Service) SingleSessionPerUser(ctx context.Context) (bool, error) {
	return s.booleanSetting(ctx, SingleSessionPerUserKey, s.defaultSingleSessionPerUser)
}

func (s *Service) CheckoutPhotoRequired(ctx context.Context) (bool, error) {
	return s.booleanSetting(ctx, CheckoutPhotoRequiredKey, false)
}

func (s *Service) ReturnPhotoRequired(ctx context.Context) (bool, error) {
	return s.booleanSetting(ctx, ReturnPhotoRequiredKey, false)
}

func (s *Service) booleanSetting(ctx context.Context, key string, defaultValue bool) (bool, error) {
	value, found, err := s.cache.GetBool(ctx, key)
	if err == nil && found {
		return value, nil
	}
	record, dbErr := s.repository.GetBool(ctx, key)
	if errors.Is(dbErr, ErrSettingNotFound) {
		value = defaultValue
	} else if dbErr != nil {
		return false, fmt.Errorf("load setting %q: %w", key, dbErr)
	} else {
		value = record.Value
	}
	_ = s.cache.SetBool(ctx, key, value)
	return value, nil
}

func (s *Service) Close() error { return s.cache.Close() }

var _ interface {
	SingleSessionPerUser(context.Context) (bool, error)
} = (*Service)(nil)
