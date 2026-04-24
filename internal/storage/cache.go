package storage

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

type CacheStorage struct {
	client *redis.Client
}

func NewCacheStorage(client *redis.Client) *CacheStorage {
	return &CacheStorage{client: client}
}
// сохранить в redis
func (c *CacheStorage) Set(key string, value []byte, ttl time.Duration) error {
	return c.client.Set(context.Background(), key, value, ttl).Err()
}
// получить из redis
func (c *CacheStorage) Get(key string) ([]byte, error) {
	return c.client.Get(context.Background(), key).Bytes()
}

func (c *CacheStorage) Delete(key string) error {
	return c.client.Del(context.Background(), key).Err()
}