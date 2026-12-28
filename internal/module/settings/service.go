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
	record, err := s.repository.GetBool(ctx, singleSessionSettingKey)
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
	}, nil
}

func (s *Service) UpdateSessionPolicy(ctx context.Context, input UpdateSessionPolicyInput, actorID int) (SessionPolicy, error) {
	if actorID <= 0 {
		return SessionPolicy{}, fmt.Errorf("setting actor id must be positive")
	}
	record, err := s.repository.SetBool(ctx, singleSessionSettingKey, input.SingleSessionPerUser, actorID)
	if err != nil {
		return SessionPolicy{}, fmt.Errorf("save login session policy: %w", err)
	}
	if err := s.cache.SetBool(ctx, singleSessionSettingKey, record.Value); err != nil {
		_ = s.cache.Delete(ctx, singleSessionSettingKey)
		return SessionPolicy{}, fmt.Errorf("cache login session policy: %w", err)
	}
	return SessionPolicy{
		SingleSessionPerUser: record.Value,
		UpdatedAt:            &record.UpdatedAt,
		UpdatedByID:          &record.UpdatedByID,
	}, nil
}

// SingleSessionPerUser implements the auth module's runtime session policy.
func (s *Service) SingleSessionPerUser(ctx context.Context) (bool, error) {
	value, found, err := s.cache.GetBool(ctx, singleSessionSettingKey)
	if err == nil && found {
		return value, nil
	}
	record, dbErr := s.repository.GetBool(ctx, singleSessionSettingKey)
	if errors.Is(dbErr, ErrSettingNotFound) {
		value = s.defaultSingleSessionPerUser
	} else if dbErr != nil {
		return false, fmt.Errorf("load login session policy: %w", dbErr)
	} else {
		value = record.Value
	}
	_ = s.cache.SetBool(ctx, singleSessionSettingKey, value)
	return value, nil
}

func (s *Service) Close() error { return s.cache.Close() }

var _ interface {
	SingleSessionPerUser(context.Context) (bool, error)
} = (*Service)(nil)
