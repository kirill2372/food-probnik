package storage

import (
	"context"
	"fmt"
	"os"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"
)

var testPool *pgxpool.Pool

// SetupTestDB подключается к тестовой БД
func SetupTestDB(t *testing.T) (*pgxpool.Pool, func()) {
	ctx := context.Background()

	if testPool == nil {
		// Подключаемся к тестовой БД
		connStr := os.Getenv("TEST_DB_URL")
		if connStr == "" {
			connStr = "postgres://postgres:postgres@localhost:5432/food_probnik_test?sslmode=disable"
		}

		pool, err := pgxpool.New(ctx, connStr)
		require.NoError(t, err, "Failed to connect to test database")

		testPool = pool
	}

	// Очищаем таблицы перед тестом
	cleanTables(t, testPool)

	// Возвращаем пул и функцию очистки
	cleanup := func() {
		// Ничего не делаем, сохраняем пул для следующих тестов
	}

	return testPool, cleanup
}

// cleanTables очищает все таблицы в тестовой БД
func cleanTables(t *testing.T, pool *pgxpool.Pool) {
	ctx := context.Background()

	// Отключаем проверки внешних ключей временно
	_, err := pool.Exec(ctx, "SET session_replication_role = replica")
	require.NoError(t, err)

	// Очищаем таблицы в правильном порядке
	tables := []string{"categories", "restaurants", "users"}
	for _, table := range tables {
		_, err := pool.Exec(ctx, fmt.Sprintf("TRUNCATE TABLE %s CASCADE", table))
		if err != nil {
			// Если таблицы нет — игнорируем
			t.Logf("Warning: could not truncate %s: %v", table, err)
		}
	}

	// Включаем проверки обратно
	_, err = pool.Exec(ctx, "SET session_replication_role = origin")
	require.NoError(t, err)
}

// createSchemaIfNotExists создаёт таблицы, если их нет
func createSchemaIfNotExists(t *testing.T, pool *pgxpool.Pool) {
	ctx := context.Background()

	queries := []string{
		`CREATE TABLE IF NOT EXISTS users (
			id SERIAL PRIMARY KEY,
			email TEXT UNIQUE NOT NULL,
			password_hash TEXT NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS restaurants (
			id SERIAL PRIMARY KEY,
			name TEXT NOT NULL,
			address TEXT NOT NULL,
			user_id INTEGER NOT NULL,
			FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
		)`,
		`CREATE TABLE IF NOT EXISTS categories (
			id SERIAL PRIMARY KEY,
			name TEXT NOT NULL,
			description TEXT,
			restaurant_id INTEGER NOT NULL,
			created_at TIMESTAMP DEFAULT NOW(),
			updated_at TIMESTAMP DEFAULT NOW(),
			FOREIGN KEY (restaurant_id) REFERENCES restaurants(id) ON DELETE CASCADE
		)`,
	}

	for _, query := range queries {
		_, err := pool.Exec(ctx, query)
		if err != nil {
			t.Logf("Warning: could not create table: %v", err)
		}
	}
}

// InitTestDB инициализирует тестовую БД (вызови в TestMain)
func InitTestDB() error {
	ctx := context.Background()
	connStr := "postgres://postgres:postgres@localhost:5432/food_probnik_test?sslmode=disable"
	
	pool, err := pgxpool.New(ctx, connStr)
	if err != nil {
		return err
	}
	defer pool.Close()

	// Создаём таблицы
	queries := []string{
		`CREATE TABLE IF NOT EXISTS users (
			id SERIAL PRIMARY KEY,
			email TEXT UNIQUE NOT NULL,
			password_hash TEXT NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS restaurants (
			id SERIAL PRIMARY KEY,
			name TEXT NOT NULL,
			address TEXT NOT NULL,
			user_id INTEGER NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS categories (
			id SERIAL PRIMARY KEY,
			name TEXT NOT NULL,
			description TEXT,
			restaurant_id INTEGER NOT NULL,
			created_at TIMESTAMP DEFAULT NOW(),
			updated_at TIMESTAMP DEFAULT NOW()
		)`,
	}

	for _, query := range queries {
		_, err := pool.Exec(ctx, query)
		if err != nil {
			return err
		}
	}

	return nil
}