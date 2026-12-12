package ratelimit

import (
	"context"
	"errors"
	"time"

	"github.com/redis/go-redis/v9"
)

var fixedWindowScript = redis.NewScript(`
local key = KEYS[1]
local limit = tonumber(ARGV[1])
local window_ms = tonumber(ARGV[2])

local current = tonumber(redis.call("GET", key) or "0")
if current >= limit then
	return {0, 0, redis.call("PTTL", key)}
end

current = redis.call("INCR", key)
if current == 1 then
	redis.call("PEXPIRE", key, window_ms)
end

return {1, limit - current, 0}
`)

type FixedWindowLimiter struct {
	rdb *redis.Client
}

func NewFixedWindowLimiter(rdb *redis.Client) RateLimiter {
	return &FixedWindowLimiter{rdb: rdb}
}

var (
	errInvalidInput        = errors.New("limit and window must be positive")
	errInvalidScriptResult = errors.New("unexpected script result")
)

func (l *FixedWindowLimiter) Allow(ctx context.Context, key string, limit int, window time.Duration) (Decision, error) {
	if limit <= 0 || window <= 0 {
		return Decision{}, errInvalidInput
	}

	res, err := fixedWindowScript.Run(ctx, l.rdb, []string{formatKey(key)}, limit, window.Milliseconds()).Slice()
	if err != nil {
		return Decision{}, err
	}

	return parseLuaResult(res)
}

func formatKey(key string) string {
	return "rate_limit:fixed_window:" + key
}

func parseLuaResult(res []any) (Decision, error) {
	if len(res) != 3 {
		return Decision{}, errInvalidScriptResult
	}

	allowedInt, ok := res[0].(int64)
	if !ok {
		return Decision{}, errInvalidScriptResult
	}

	remainingInt, ok := res[1].(int64)
	if !ok {
		return Decision{}, errInvalidScriptResult
	}

	retryMs, ok := res[2].(int64)
	if !ok {
		return Decision{}, errInvalidScriptResult
	}

	var retryAfter time.Duration
	if retryMs > 0 {
		retryAfter = time.Duration(retryMs) * time.Millisecond
	}

	return Decision{
		Allowed:    allowedInt == 1,
		Remaining:  int(remainingInt),
		RetryAfter: retryAfter,
	}, nil
}
