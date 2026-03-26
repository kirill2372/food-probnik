package main

import (
	"context"
	"log"

	"food-probnik/internal/handler"
	"food-probnik/internal/service"
	"food-probnik/internal/storage"
)

func main() {

	// -----------------------------
	// Подключение к PostgreSQL
	// -----------------------------

	pool, err := storage.NewPostgresPool()
	if err != nil {
		log.Fatal(err)
	}

	log.Println("✅ Connected to PostgreSQL")

	// -----------------------------
	// Подключение к Redis
	// -----------------------------

	redisClient := storage.NewRedisClient("127.0.0.1:6379")

	// ❗ ВАЖНО: Ping уже возвращает error, без .Err()
	if err := redisClient.Ping(context.Background()); err != nil {
		log.Fatalf("❌ Redis error: %v", err)
	}

	log.Println("✅ Connected to Redis")

	// -----------------------------
	// Storages
	// -----------------------------

	restaurantStorage := storage.NewPostgresRestaurantStorage(pool)
	categoryStorage := storage.NewPostgresCategoryStorage(pool)
	userStorage := storage.NewPostgresUserStorage(pool)
	productStorage := storage.NewProductStorage(pool)
	orderStorage := storage.NewOrderStorage(pool)

	// ✅ CartStorage (Redis)
	cartStorage := storage.NewCartStorage(redisClient)

	// -----------------------------
	// Services
	// -----------------------------

	restaurantService := service.NewRestaurantService(restaurantStorage)
	categoryService := service.NewCategoryService(categoryStorage, restaurantStorage)
	userService := service.NewUserService(userStorage)
	productService := service.NewProductService(productStorage)
	orderService := service.NewOrderService(orderStorage, cartStorage, productService)

	// ✅ CartService
	cartService := service.NewCartService(cartStorage, productService)

	// -----------------------------
	// Handlers
	// -----------------------------

	restaurantHandler := handler.NewRestaurantHandler(restaurantService)
	categoryHandler := handler.NewCategoryHandler(categoryService)
	authHandler := handler.NewAuthHandler(userService)
	productHandler := handler.NewProductHandler(productService)
	orderHandler := handler.NewOrderHandler(orderService)

	// ✅ CartHandler
	cartHandler := handler.NewCartHandler(cartService)

	// -----------------------------
	// Router
	// -----------------------------

	router := handler.SetupRouter(
		restaurantHandler,
		categoryHandler,
		authHandler,
		cartHandler,
		productHandler,
		orderHandler, // 👈 ДОБАВИЛИ
	)

	log.Println("🚀 Server started on :8080")

	// -----------------------------
	// Запуск сервера
	// -----------------------------

	if err := router.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
