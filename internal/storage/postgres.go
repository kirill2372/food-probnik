package storage

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

func NewPostgresPool() (*pgxpool.Pool, error) {
	// ⚠️ Если пароль другой — измени его здесь
	dsn := "postgres://postgres:postgres@localhost:5432/food_probnik"

	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		return nil, err
	}

	// Проверяем подключение
	err = pool.Ping(context.Background())
	if err != nil {
		return nil, err
	}

	fmt.Println("✅ Connected to PostgreSQL")

	return pool, nil
}