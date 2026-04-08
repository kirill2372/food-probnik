package storage

import (
	"context"
	"log"

	"github.com/redis/go-redis/v9"
)

// RedisClient - обертка над redis
type RedisClient struct {
	Client *redis.Client
}

// NewRedisClient - создание клиента
func NewRedisClient(addr string) *RedisClient {
	log.Printf("🟡 Connecting to Redis at %s", addr)

	rdb := redis.NewClient(&redis.Options{
		Addr: addr, // например localhost:6379
	})

	return &RedisClient{Client: rdb}
}

// Ping - проверка соединения (можно дернуть в main)
func (r *RedisClient) Ping(ctx context.Context) error {
	return r.Client.Ping(ctx).Err()
}

func (r *RedisClient) Close() error {
	return r.Client.Close()
}