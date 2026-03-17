package main

import (
	"log"

	"food-probnik/internal/handler"
	"food-probnik/internal/service"
	"food-probnik/internal/storage"
)

func main() {

	// -----------------------------
	// Подключение к БД
	// -----------------------------

	pool, err := storage.NewPostgresPool()
	if err != nil {
		log.Fatal(err)
	}

	log.Println("✅ Connected to PostgreSQL")

	// -----------------------------
	// Storages
	// -----------------------------

	restaurantStorage := storage.NewPostgresRestaurantStorage(pool)
	categoryStorage := storage.NewPostgresCategoryStorage(pool)
	userStorage := storage.NewPostgresUserStorage(pool)

	// -----------------------------
	// Services
	// -----------------------------

	restaurantService := service.NewRestaurantService(restaurantStorage)
	categoryService := service.NewCategoryService(categoryStorage, restaurantStorage)
	userService := service.NewUserService(userStorage)

	// -----------------------------
	// Handlers
	// -----------------------------

	restaurantHandler := handler.NewRestaurantHandler(restaurantService)
	categoryHandler := handler.NewCategoryHandler(categoryService)
	authHandler := handler.NewAuthHandler(userService)

	// -----------------------------
	// Router
	// -----------------------------

	router := handler.SetupRouter(
		restaurantHandler,
		categoryHandler,
		authHandler,
	)

	log.Println("🚀 Server started on :8080")

	// -----------------------------
	// Запуск сервера
	// -----------------------------

	if err := router.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}