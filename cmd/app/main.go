package main

import (
	"log"

	"food-probnik/internal/auth"
	"food-probnik/internal/handler"
	"food-probnik/internal/service"
	"food-probnik/internal/storage"

	"github.com/gin-gonic/gin"
)

func main() {

	pool, err := storage.NewPostgresPool()
	if err != nil {
		log.Fatal(err)
	}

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

	r := gin.Default()

	// -----------------------------
	// Auth routes (public)
	// -----------------------------

	r.POST("/auth/register", authHandler.Register)
	r.POST("/auth/login", authHandler.Login)

	// -----------------------------
	// Restaurants group
	// -----------------------------

	restaurants := r.Group("/restaurants")
	{
		// Public
		restaurants.GET("", restaurantHandler.GetRestaurants)
		restaurants.GET("/:id", restaurantHandler.GetRestaurantByID)
		restaurants.GET("/:id/categories", categoryHandler.GetByRestaurant)

		// Protected
		protected := restaurants.Group("")
		protected.Use(auth.JWTMiddleware())
		{
			protected.POST("", restaurantHandler.CreateRestaurant)
			protected.PUT("/:id", restaurantHandler.UpdateRestaurant)
			protected.DELETE("/:id", restaurantHandler.DeleteRestaurant)

			protected.POST("/:id/categories", categoryHandler.Create)
		}
	}

	r.Run(":8080")
}