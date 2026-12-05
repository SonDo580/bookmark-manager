package cache

import (
	"context"
	"time"
)

type Cache interface {
	Set(ctx context.Context, group, key string, value []byte, ttl time.Duration) error
	Get(ctx context.Context, group, key string) ([]byte, error)
	DeleteGroup(ctx context.Context, group string) error
}
