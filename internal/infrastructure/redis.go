package infrastructure

import (
	redisPkg "github.com/SonDo580/bookmark-manager/pkg/redis"
	"github.com/redis/go-redis/v9"
)

func CreateRedisClient() (*redis.Client, error) {
	return redisPkg.NewClient("")
}
