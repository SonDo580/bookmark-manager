package cache

import (
	"context"
	"errors"
	"time"

	"github.com/redis/go-redis/v9"
)

type redisDB struct {
	client *redis.Client
}

func NewRedisDB(client *redis.Client) Cache {
	return &redisDB{client: client}
}

func (rdb *redisDB) Set(ctx context.Context, group, key string, value []byte, ttl time.Duration) error {
	if group == "" {
		return rdb.client.Set(ctx, key, value, ttl).Err()
	}

	_, err := rdb.client.TxPipelined(ctx, func(p redis.Pipeliner) error {
		err := p.HSet(ctx, group, key, value).Err()
		if err != nil {
			return err
		}

		err = p.HExpire(ctx, group, ttl, key).Err()
		if err != nil {
			return err
		}

		return nil
	})

	return err
}

func (rdb *redisDB) Get(ctx context.Context, group, key string) ([]byte, error) {
	if group == "" {
		return rdb.client.Get(ctx, key).Bytes()
	}

	return rdb.client.HGet(ctx, group, key).Bytes()
}

var ErrDeleteEmptyGroup = errors.New("cannot delete empty cache group")

func (rdb *redisDB) DeleteGroup(ctx context.Context, group string) error {
	if group == "" {
		return ErrDeleteEmptyGroup
	}
	return rdb.client.Del(ctx, group).Err()
}
