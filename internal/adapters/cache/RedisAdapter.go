package cache

import (
	"github.com/redis/go-redis/v9"
)

type RedisAdapter struct {
	client *redis.Client
}

func NewRedisAdapter() *RedisAdapter {
	client := redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
	})

	return &RedisAdapter{
		client: client,
	}
}
