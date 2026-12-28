package settings

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/umardev500/jnt-ops/internal/config"
)

const (
	redisSettingsPrefix = "jnt-ops:settings:"
	settingsCacheTTL    = 5 * time.Minute
)

type redisCache struct {
	client *redis.Client
}

func NewRedisCache(cfg *config.Config) (Cache, error) {
	client := redis.NewClient(&redis.Options{
		Addr: cfg.Redis.Address, Password: cfg.Redis.Password, DB: cfg.Redis.DB,
	})
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := client.Ping(ctx).Err(); err != nil {
		_ = client.Close()
		return nil, fmt.Errorf("connect to Redis settings cache: %w", err)
	}
	return &redisCache{client: client}, nil
}

func (c *redisCache) GetBool(ctx context.Context, key string) (bool, bool, error) {
	value, err := c.client.Get(ctx, redisSettingsPrefix+key).Result()
	if err == redis.Nil {
		return false, false, nil
	}
	if err != nil {
		return false, false, fmt.Errorf("read cached setting %q: %w", key, err)
	}
	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return false, false, fmt.Errorf("parse cached setting %q: %w", key, err)
	}
	return parsed, true, nil
}

func (c *redisCache) SetBool(ctx context.Context, key string, value bool) error {
	if strings.TrimSpace(key) == "" {
		return fmt.Errorf("setting key is required")
	}
	if err := c.client.Set(ctx, redisSettingsPrefix+key, strconv.FormatBool(value), settingsCacheTTL).Err(); err != nil {
		return fmt.Errorf("cache setting %q: %w", key, err)
	}
	return nil
}

func (c *redisCache) Delete(ctx context.Context, key string) error {
	if err := c.client.Del(ctx, redisSettingsPrefix+key).Err(); err != nil {
		return fmt.Errorf("delete cached setting %q: %w", key, err)
	}
	return nil
}

func (c *redisCache) Close() error { return c.client.Close() }
