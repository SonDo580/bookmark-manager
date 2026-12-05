package cache

import (
	"context"
	"time"
)

//go:generate mockery --name=Cache --filename cache.go --output ../mocks --outpkg repository_mocks
type Cache interface {
	Set(ctx context.Context, group, key string, value []byte, ttl time.Duration) error
	Get(ctx context.Context, group, key string) ([]byte, error)
	DeleteGroup(ctx context.Context, group string) error
}
