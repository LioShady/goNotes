package inmem

import (
	"context"
	"fmt"
	"goNotes/services/jwt-auth/internal/domain"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

type AuthSessionStore struct {
	cache        *Cache
	prefix       string
	rotateScript *redis.Script
}

func NewAuthSessionStore(cache *Cache, prefix string) *AuthSessionStore {
	if prefix == "" {
		prefix = "auth"
	}

	return &AuthSessionStore{
		cache:        cache,
		prefix:       prefix,
		rotateScript: redis.NewScript(rotateRefreshScript),
	}
}

func (s *AuthSessionStore) CreateSession(ctx context.Context, session *domain.AuthSession, refreshDigest string) error {
	now := time.Now().UTC()

	if session.CreatedAt.IsZero() {
		session.CreatedAt = now
	}

	ttl := session.ExpiresAt.Sub(now)
	if ttl <= 0 {
		return domain.ErrSessionExpired
	}

	key := s.refreshKey(refreshDigest)

	err := s.cache.redis.HSet(ctx, key, map[string]interface{}{
		"session_id":  string(session.ID),
		"user_id":     strconv.Itoa(int(session.UserID)),
		"status":      string(domain.SessionActive),
		"created_at":  session.CreatedAt.Unix(),
		"expires_at":  session.ExpiresAt.Unix(),
		"rotated_at":  int64(0),
		"revoked_at":  int64(0),
		"replaced_by": "",
	}).Err()
	if err != nil {
		return fmt.Errorf("create refresh token record: %w", err)
	}

	if err := s.cache.redis.Expire(ctx, key, ttl).Err(); err != nil {
		return fmt.Errorf("expire refresh token record: %w", err)
	}

	return nil
}

func (s *AuthSessionStore) GetByRefreshDigest(ctx context.Context, refreshDigest string) (domain.AuthSession, error) {
	values, err := s.cache.redis.HGetAll(ctx, s.refreshKey(refreshDigest)).Result()
	if err != nil {
		return domain.AuthSession{}, fmt.Errorf("get refresh token record: %w", err)
	}
	if len(values) == 0 {
		return domain.AuthSession{}, domain.ErrSessionNotFound
	}

	return parseRefreshRecord(values)
}

func (s *AuthSessionStore) RotateRefresh(
	ctx context.Context,
	oldDigest string,
	newDigest string,
	now time.Time,
	refreshExp time.Time,
) (domain.AuthSession, domain.RotateResult, error) {
	if now.IsZero() {
		now = time.Now().UTC()
	}

	ttl := refreshExp.Sub(now)
	if ttl <= 0 {
		return domain.AuthSession{}, domain.RotateExpired, nil
	}

	keys := []string{
		s.refreshKey(oldDigest),
		s.refreshKey(newDigest),
	}

	result, err := s.rotateScript.Run(ctx, s.cache.redis, keys,
		oldDigest,
		newDigest,
		now.Unix(),
		refreshExp.Unix(),
		int64(ttl/time.Millisecond),
	).Text()
	if err != nil {
		return domain.AuthSession{}, "", fmt.Errorf("rotate refresh token: %w", err)
	}

	rotateResult := domain.RotateResult(result)
	if rotateResult != domain.RotateOK {
		return domain.AuthSession{}, rotateResult, nil
	}

	session, err := s.GetByRefreshDigest(ctx, newDigest)
	if err != nil {
		return domain.AuthSession{}, "", err
	}

	return session, domain.RotateOK, nil
}

func (s *AuthSessionStore) RevokeRefresh(ctx context.Context, refreshDigest string) error {
	key := s.refreshKey(refreshDigest)

	values, err := s.cache.redis.HGetAll(ctx, key).Result()
	if err != nil {
		return fmt.Errorf("get refresh token record for revoke: %w", err)
	}
	if len(values) == 0 {
		return nil
	}

	now := time.Now().UTC()
	expiresAt, err := parseUnix(values["expires_at"])
	if err != nil {
		return fmt.Errorf("parse refresh expires_at for revoke: %w", err)
	}

	ttl := time.Until(expiresAt)
	if ttl <= 0 {
		ttl = time.Hour
	}

	err = s.cache.redis.HSet(ctx, key, map[string]interface{}{
		"status":     string(domain.SessionRevoked),
		"revoked_at": now.Unix(),
	}).Err()
	if err != nil {
		return fmt.Errorf("revoke refresh token: %w", err)
	}

	if err := s.cache.redis.Expire(ctx, key, ttl).Err(); err != nil {
		return fmt.Errorf("expire revoked refresh token: %w", err)
	}

	return nil
}

func (s *AuthSessionStore) refreshKey(refreshDigest string) string {
	return fmt.Sprintf("%s:refresh:%s", s.prefix, refreshDigest)
}

func parseRefreshRecord(values map[string]string) (domain.AuthSession, error) {
	createdAt, err := parseUnix(values["created_at"])
	if err != nil {
		return domain.AuthSession{}, fmt.Errorf("parse refresh created_at: %w", err)
	}

	expiresAt, err := parseUnix(values["expires_at"])
	if err != nil {
		return domain.AuthSession{}, fmt.Errorf("parse refresh expires_at: %w", err)
	}

	revokedAt, err := parseOptionalUnix(values["revoked_at"])
	if err != nil {
		return domain.AuthSession{}, fmt.Errorf("parse refresh revoked_at: %w", err)
	}

	userID, err := strconv.Atoi(values["user_id"])
	if err != nil {
		return domain.AuthSession{}, fmt.Errorf("parse refresh user_id: %w", err)
	}

	return domain.AuthSession{
		ID:        domain.SessionID(values["session_id"]),
		UserID:    domain.UserID(userID),
		Status:    domain.SessionStatus(values["status"]),
		CreatedAt: createdAt,
		ExpiresAt: expiresAt,
		RevokedAt: revokedAt,
	}, nil
}

func parseUnix(value string) (time.Time, error) {
	unix, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return time.Time{}, err
	}
	return time.Unix(unix, 0).UTC(), nil
}

func parseOptionalUnix(value string) (*time.Time, error) {
	if value == "" || value == "0" {
		return nil, nil
	}

	unix, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return nil, err
	}

	t := time.Unix(unix, 0).UTC()
	return &t, nil
}

const rotateRefreshScript = `
local old_key = KEYS[1]
local new_key = KEYS[2]

local old_digest = ARGV[1]
local new_digest = ARGV[2]
local now_unix = tonumber(ARGV[3])
local refresh_exp_unix = tonumber(ARGV[4])
local refresh_ttl_ms = tonumber(ARGV[5])

local status = redis.call("HGET", old_key, "status")
if not status then
	return "not_found"
end

if status == "rotated" then
	return "reused"
end

if status ~= "active" then
	return status
end

local expires_at = tonumber(redis.call("HGET", old_key, "expires_at") or "0")
if expires_at <= now_unix then
	redis.call("HSET", old_key, "status", "expired")
	redis.call("DEL", old_key)
	return "expired"
end

if redis.call("EXISTS", new_key) == 1 then
	return "invalid"
end

local session_id = redis.call("HGET", old_key, "session_id")
local user_id = redis.call("HGET", old_key, "user_id")
local created_at = redis.call("HGET", old_key, "created_at")

if not session_id or not user_id then
	return "invalid"
end

local old_ttl_ms = math.max((expires_at - now_unix) * 1000, 1000)

redis.call(
	"HSET",
	old_key,
	"status", "rotated",
	"rotated_at", now_unix,
	"replaced_by", new_digest
)
redis.call("PEXPIRE", old_key, old_ttl_ms)

redis.call(
	"HSET",
	new_key,
	"session_id", session_id,
	"user_id", user_id,
	"status", "active",
	"created_at", created_at,
	"expires_at", refresh_exp_unix,
	"rotated_at", 0,
	"revoked_at", 0,
	"replaced_by", "",
	"previous", old_digest
)
redis.call("PEXPIRE", new_key, refresh_ttl_ms)

return "ok"
`
