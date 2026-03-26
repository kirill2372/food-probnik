package storage

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"

	"food-probnik/internal/model"
)

// CartStorage - работа с корзиной в Redis
type CartStorage struct {
	redis *RedisClient
}

// NewCartStorage - конструктор
func NewCartStorage(redis *RedisClient) *CartStorage {
	return &CartStorage{redis: redis}
}

// getKey - формирование ключа Redis
func (s *CartStorage) getKey(userID int) string {
	return fmt.Sprintf("cart:%d", userID)
}

// SaveCart - сохраняем корзину в Redis
func (s *CartStorage) SaveCart(ctx context.Context, cart model.Cart) error {
	key := s.getKey(cart.UserID)

	// сериализуем в JSON
	data, err := json.Marshal(cart)
	if err != nil {
		return err
	}

	// сохраняем с TTL 24 часа
	return s.redis.Client.Set(ctx, key, data, 24*time.Hour).Err()
}

// GetCart - получаем корзину
func (s *CartStorage) GetCart(ctx context.Context, userID int) (*model.Cart, error) {
	key := s.getKey(userID)

	val, err := s.redis.Client.Get(ctx, key).Result()

	// если ключа нет — это нормально (корзина пустая)
	if errors.Is(err, redis.Nil) {
		return &model.Cart{
			UserID: userID,
			Items:  []model.CartItem{},
		}, nil
	}

	if err != nil {
		return nil, err
	}

	var cart model.Cart

	// десериализация JSON
	if err := json.Unmarshal([]byte(val), &cart); err != nil {
		return nil, err
	}

	return &cart, nil
}

// ClearCart - удаляем корзину
func (s *CartStorage) ClearCart(ctx context.Context, userID int) error {
	key := s.getKey(userID)
	return s.redis.Client.Del(ctx, key).Err()
}