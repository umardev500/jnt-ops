package auth

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/umardev500/jnt-ops/internal/config"
)

const sessionRedisPrefix = "jnt-ops:auth:session:"
const sessionUserRedisPrefix = "jnt-ops:auth:user-sessions:"

var registerSessionScript = redis.NewScript(`
local user_key = KEYS[1]
local session_prefix = ARGV[1]
local new_session_id = ARGV[2]
local user_id = ARGV[3]
local now = tonumber(ARGV[4])
local expires_at = tonumber(ARGV[5])
local ttl_seconds = tonumber(ARGV[6])
local enforce_single = ARGV[7] == "1"
redis.call("ZREMRANGEBYSCORE", user_key, "-inf", now)
local replaced = {}
if enforce_single then
  local current = redis.call("ZRANGE", user_key, 0, -1)
  for _, old_session_id in ipairs(current) do
    if old_session_id ~= new_session_id then
      table.insert(replaced, old_session_id)
      redis.call("DEL", session_prefix .. old_session_id)
    end
  end
  redis.call("DEL", user_key)
end
redis.call("ZADD", user_key, expires_at, new_session_id)
redis.call("EXPIRE", user_key, ttl_seconds)
redis.call("SET", session_prefix .. new_session_id, user_id, "EX", ttl_seconds)
return replaced
`)

var revokeSessionScript = redis.NewScript(`
redis.call("DEL", KEYS[1])
redis.call("ZREM", KEYS[2], ARGV[1])
return 1
`)

type SessionStore interface {
	Enabled() bool
	Register(context.Context, int, string, time.Duration, bool) ([]string, error)
	IsActive(context.Context, int, string) (bool, error)
	Revoke(context.Context, int, string) error
	Close() error
}

type redisSessionStore struct {
	client *redis.Client
}

func NewSessionStore(cfg *config.Config) (SessionStore, error) {
	client := redis.NewClient(&redis.Options{
		Addr: cfg.Redis.Address, Password: cfg.Redis.Password, DB: cfg.Redis.DB,
	})
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := client.Ping(ctx).Err(); err != nil {
		_ = client.Close()
		return nil, fmt.Errorf("connect to Redis session store: %w", err)
	}
	return &redisSessionStore{client: client}, nil
}

func (s *redisSessionStore) Enabled() bool { return true }

func (s *redisSessionStore) Register(ctx context.Context, userID int, sessionID string, ttl time.Duration, singleSession bool) ([]string, error) {
	if userID <= 0 || sessionID == "" || ttl <= 0 {
		return nil, fmt.Errorf("user id, session id, and positive session TTL are required")
	}
	ttlSeconds := int64((ttl + time.Second - 1) / time.Second)
	if ttlSeconds < 1 {
		ttlSeconds = 1
	}
	enforceSingle := "0"
	if singleSession {
		enforceSingle = "1"
	}
	result, err := registerSessionScript.Run(ctx, s.client, []string{sessionUserRedisPrefix + strconv.Itoa(userID)},
		sessionRedisPrefix, sessionID, strconv.Itoa(userID), time.Now().Unix(), time.Now().Add(ttl).Unix(), ttlSeconds, enforceSingle,
	).Result()
	if err != nil {
		return nil, fmt.Errorf("register Redis session: %w", err)
	}
	values, ok := result.([]interface{})
	if !ok {
		return nil, fmt.Errorf("unexpected Redis session registration result %T", result)
	}
	replaced := make([]string, 0, len(values))
	for _, value := range values {
		switch item := value.(type) {
		case string:
			replaced = append(replaced, item)
		case []byte:
			replaced = append(replaced, string(item))
		default:
			return nil, fmt.Errorf("unexpected replaced session id type %T", value)
		}
	}
	return replaced, nil
}

func (s *redisSessionStore) IsActive(ctx context.Context, userID int, sessionID string) (bool, error) {
	value, err := s.client.Get(ctx, sessionRedisPrefix+sessionID).Result()
	if err == redis.Nil {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("read Redis login session: %w", err)
	}
	return value == strconv.Itoa(userID), nil
}

func (s *redisSessionStore) Revoke(ctx context.Context, userID int, sessionID string) error {
	if err := revokeSessionScript.Run(ctx, s.client,
		[]string{sessionRedisPrefix + sessionID, sessionUserRedisPrefix + strconv.Itoa(userID)}, sessionID,
	).Err(); err != nil {
		return fmt.Errorf("revoke Redis login session: %w", err)
	}
	return nil
}

func (s *redisSessionStore) Close() error { return s.client.Close() }
