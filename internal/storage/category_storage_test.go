package storage

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"food-probnik/internal/model"
)

func TestPostgresCategoryStorage_Create(t *testing.T) {
	pool, cleanup := SetupTestDB(t)
	defer cleanup()

	categoryStorage := NewPostgresCategoryStorage(pool)
	restaurantStorage := NewPostgresRestaurantStorage(pool)
	ctx := context.Background()

	// Создаём пользователя
	var userID int64
	err := pool.QueryRow(ctx, "INSERT INTO users (email, password_hash) VALUES ($1, $2) RETURNING id",
		"owner@test.com", "hash123").Scan(&userID)
	require.NoError(t, err)

	// Создаём ресторан
	restaurant := model.Restaurant{
		Name:    "Restaurant for Categories",
		Address: "Address",
		UserID:  userID,
	}
	createdRestaurant, err := restaurantStorage.Create(restaurant)
	require.NoError(t, err)

	// Создаём категорию
	category := model.Category{
		RestaurantID: createdRestaurant.ID,
		Name:         "Test Category",
	}

	created, err := categoryStorage.Create(category)
	require.NoError(t, err)

	assert.NotZero(t, created.ID)
	assert.Equal(t, category.Name, created.Name)
	assert.Equal(t, category.RestaurantID, created.RestaurantID)
}

func TestPostgresCategoryStorage_GetByRestaurant(t *testing.T) {
	pool, cleanup := SetupTestDB(t)
	defer cleanup()

	categoryStorage := NewPostgresCategoryStorage(pool)
	restaurantStorage := NewPostgresRestaurantStorage(pool)
	ctx := context.Background()

	// Создаём пользователя
	var userID int64
	err := pool.QueryRow(ctx, "INSERT INTO users (email, password_hash) VALUES ($1, $2) RETURNING id",
		"owner2@test.com", "hash123").Scan(&userID)
	require.NoError(t, err)

	// Создаём ресторан
	restaurant := model.Restaurant{
		Name:    "Restaurant with Categories",
		Address: "Address",
		UserID:  userID,
	}
	createdRestaurant, err := restaurantStorage.Create(restaurant)
	require.NoError(t, err)

	// Создаём 3 категории
	for i := 1; i <= 3; i++ {
		_, err := pool.Exec(ctx, "INSERT INTO categories (restaurant_id, name) VALUES ($1, $2)",
			createdRestaurant.ID, "Category "+string(rune('A'+i-1)))
		require.NoError(t, err)
	}

	// Получаем категории
	categories, err := categoryStorage.GetByRestaurant(createdRestaurant.ID)
	require.NoError(t, err)

	assert.Len(t, categories, 3)
}

func TestPostgresCategoryStorage_Delete(t *testing.T) {
	pool, cleanup := SetupTestDB(t)
	defer cleanup()

	categoryStorage := NewPostgresCategoryStorage(pool)
	restaurantStorage := NewPostgresRestaurantStorage(pool)
	ctx := context.Background()

	// Создаём пользователя
	var userID int64
	err := pool.QueryRow(ctx, "INSERT INTO users (email, password_hash) VALUES ($1, $2) RETURNING id",
		"owner3@test.com", "hash123").Scan(&userID)
	require.NoError(t, err)

	// Создаём ресторан
	restaurant := model.Restaurant{
		Name:    "Restaurant for Delete",
		Address: "Address",
		UserID:  userID,
	}
	createdRestaurant, err := restaurantStorage.Create(restaurant)
	require.NoError(t, err)

	// Создаём категорию
	category := model.Category{
		RestaurantID: createdRestaurant.ID,
		Name:         "To Delete",
	}
	created, err := categoryStorage.Create(category)
	require.NoError(t, err)

	// Удаляем
	err = categoryStorage.Delete(created.ID)
	require.NoError(t, err)

	// Проверяем, что удалена
	_, err = categoryStorage.GetByID(created.ID)
	assert.Error(t, err)
}
