package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"food-probnik/internal/config"
	"food-probnik/internal/handler"
	"food-probnik/internal/service"
	"food-probnik/internal/storage"
	"food-probnik/internal/logger"
	"food-probnik/internal/metrics"
	"food-probnik/internal/tracing"

    _ "food-probnik/docs"
)
// @title API для доставки еды
// @version 1.0
// @description Backend сервиса доставки еды
// @BasePath /api/v1

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
func main() {

	// -----------------------------
// Tracing
// -----------------------------
shutdownTracer := tracing.InitTracer()
defer shutdownTracer()

err := logger.Init()
	if err != nil {
		panic(err)
	}
	defer logger.Sync()

	logger.Log.Info("starting server")

	metrics.Init()

	// -----------------------------
	// Загрузка конфигурации (.env)
	// -----------------------------
	cfg := config.LoadConfig()

	log.Println("📋 Configuration loaded:")
	log.Printf("   DB_HOST: %s", cfg.DBHost)
	log.Printf("   DB_PORT: %s", cfg.DBPort)
	log.Printf("   REDIS_ADDR: %s", cfg.RedisAddr)

	pool, err := storage.NewPostgresPool(cfg)
	if err != nil {
		log.Fatal(err)
	}

	log.Println("✅ Connected to PostgreSQL")

	// -----------------------------
	// Подключение Redis
	// -----------------------------
	redisClient := storage.NewRedisClient(cfg.RedisAddr)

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

	cartStorage := storage.NewCartStorage(redisClient)
	cacheStorage := storage.NewCacheStorage(redisClient.Client)

	// -----------------------------
	// Services
	// -----------------------------

restaurantService := service.NewRestaurantService(
	restaurantStorage,
	cacheStorage,
)
	categoryService := service.NewCategoryService(categoryStorage, restaurantStorage)
	userService := service.NewUserService(userStorage)
	productService := service.NewProductService(productStorage)

	cartService := service.NewCartService(cartStorage, productService)
	orderService := service.NewOrderService(orderStorage, cartStorage, productService)

	// -----------------------------
	// Handlers
	// -----------------------------
	restaurantHandler := handler.NewRestaurantHandler(restaurantService)
	categoryHandler := handler.NewCategoryHandler(categoryService)
	authHandler := handler.NewAuthHandler(userService)
	productHandler := handler.NewProductHandler(productService)
	orderHandler := handler.NewOrderHandler(orderService)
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
    orderHandler,
    pool,           
    redisClient,    
)

	server := &http.Server{
		Addr:    ":8080",
		Handler: router,
	}

	// -----------------------------
	// Запуск сервера
	// -----------------------------
	go func() {
		log.Println("🚀 Server started on :8080")

		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	// -----------------------------
	// Graceful Shutdown
	// -----------------------------
	quit := make(chan os.Signal, 1)

	signal.Notify(
		quit,
		syscall.SIGINT,
		syscall.SIGTERM,
	)

	<-quit

	log.Println("🛑 Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// корректно закрываем HTTP сервер
	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("server shutdown failed: %v", err)
	}

	// закрываем PostgreSQL
	pool.Close()

	// закрываем Redis
	if err := redisClient.Close(); err != nil {
		log.Println("redis close error:", err)
	}

	log.Println("✅ Server exited properly")
}
