package storage

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"food-probnik/internal/model"
)

func TestPostgresRestaurantStorage_Create(t *testing.T) {
	pool, cleanup := SetupTestDB(t)
	defer cleanup()

	storage := NewPostgresRestaurantStorage(pool)
	ctx := context.Background()

	// Создаём пользователя (владельца)
	var userID int64
	err := pool.QueryRow(ctx, "INSERT INTO users (email, password_hash) VALUES ($1, $2) RETURNING id",
		"owner@test.com", "hash123").Scan(&userID)
	require.NoError(t, err)

	restaurant := model.Restaurant{
		Name:    "Test Restaurant",
		Address: "123 Test St",
		UserID:  userID,
	}

	created, err := storage.Create(restaurant)
	require.NoError(t, err)

	assert.NotZero(t, created.ID)
	assert.Equal(t, restaurant.Name, created.Name)
	assert.Equal(t, restaurant.Address, created.Address)
	assert.Equal(t, restaurant.UserID, created.UserID)
}

func TestPostgresRestaurantStorage_GetByID(t *testing.T) {
	pool, cleanup := SetupTestDB(t)
	defer cleanup()

	storage := NewPostgresRestaurantStorage(pool)
	ctx := context.Background()

	// Создаём пользователя
	var userID int64
	err := pool.QueryRow(ctx, "INSERT INTO users (email, password_hash) VALUES ($1, $2) RETURNING id",
		"owner2@test.com", "hash123").Scan(&userID)
	require.NoError(t, err)

	// Создаём ресторан
	var restaurantID int64
	err = pool.QueryRow(ctx, "INSERT INTO restaurants (name, address, user_id) VALUES ($1, $2, $3) RETURNING id",
		"GetByID Test", "456 Test Ave", userID).Scan(&restaurantID)
	require.NoError(t, err)

	// Получаем через storage
	got, err := storage.GetByID(restaurantID)
	require.NoError(t, err)

	assert.Equal(t, restaurantID, got.ID)
	assert.Equal(t, "GetByID Test", got.Name)
	assert.Equal(t, userID, got.UserID)
}

func TestPostgresRestaurantStorage_Update(t *testing.T) {
	pool, cleanup := SetupTestDB(t)
	defer cleanup()

	storage := NewPostgresRestaurantStorage(pool)
	ctx := context.Background()

	// Создаём пользователя
	var userID int64
	err := pool.QueryRow(ctx, "INSERT INTO users (email, password_hash) VALUES ($1, $2) RETURNING id",
		"owner3@test.com", "hash123").Scan(&userID)
	require.NoError(t, err)

	// Создаём ресторан
	var restaurantID int64
	err = pool.QueryRow(ctx, "INSERT INTO restaurants (name, address, user_id) VALUES ($1, $2, $3) RETURNING id",
		"Old Name", "Old Address", userID).Scan(&restaurantID)
	require.NoError(t, err)

	// Обновляем
	updated := model.Restaurant{
		ID:      restaurantID,
		Name:    "New Name",
		Address: "New Address",
		UserID:  userID,
	}

	_, err = storage.Update(updated)
	require.NoError(t, err)

	// Проверяем
	got, err := storage.GetByID(restaurantID)
	require.NoError(t, err)
	assert.Equal(t, "New Name", got.Name)
	assert.Equal(t, "New Address", got.Address)
}

func TestPostgresRestaurantStorage_Delete(t *testing.T) {
	pool, cleanup := SetupTestDB(t)
	defer cleanup()

	storage := NewPostgresRestaurantStorage(pool)
	ctx := context.Background()

	// Создаём пользователя
	var userID int64
	err := pool.QueryRow(ctx, "INSERT INTO users (email, password_hash) VALUES ($1, $2) RETURNING id",
		"owner4@test.com", "hash123").Scan(&userID)
	require.NoError(t, err)

	// Создаём ресторан
	var restaurantID int64
	err = pool.QueryRow(ctx, "INSERT INTO restaurants (name, address, user_id) VALUES ($1, $2, $3) RETURNING id",
		"To Delete", "Delete Address", userID).Scan(&restaurantID)
	require.NoError(t, err)

	// Удаляем
	err = storage.Delete(restaurantID)
	require.NoError(t, err)

	// Проверяем, что удалён
	_, err = storage.GetByID(restaurantID)
	assert.Error(t, err)
}

func TestPostgresRestaurantStorage_GetAll_WithPagination(t *testing.T) {
	pool, cleanup := SetupTestDB(t)
	defer cleanup()

	storage := NewPostgresRestaurantStorage(pool)
	ctx := context.Background()

	// Создаём пользователя
	var userID int64
	err := pool.QueryRow(ctx, "INSERT INTO users (email, password_hash) VALUES ($1, $2) RETURNING id",
		"owner5@test.com", "hash123").Scan(&userID)
	require.NoError(t, err)

	// Создаём 15 ресторанов
	for i := 1; i <= 15; i++ {
		_, err := pool.Exec(ctx, "INSERT INTO restaurants (name, address, user_id) VALUES ($1, $2, $3)",
			"Restaurant "+string(rune('A'+i-1)), "Address "+string(rune('A'+i-1)), userID)
		require.NoError(t, err)
	}

	// Страница 1, лимит 10
	restaurants, total, err := storage.GetAll(10, 0, "", "", "id", "asc")
	require.NoError(t, err)

	assert.Equal(t, 15, total)
	assert.Len(t, restaurants, 10)
}