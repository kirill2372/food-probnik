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

	// Restaurants
	restaurantStorage := storage.NewPostgresRestaurantStorage(pool)
	restaurantService := service.NewRestaurantService(restaurantStorage)
	restaurantHandler := handler.NewRestaurantHandler(restaurantService)

	// Users
	userStorage := storage.NewPostgresUserStorage(pool)
	userService := service.NewUserService(userStorage)
	authHandler := handler.NewAuthHandler(userService)

	r := gin.Default()

	// Auth routes
	r.POST("/auth/register", authHandler.Register)
	r.POST("/auth/login", authHandler.Login)

	// Public restaurant routes
	r.GET("/restaurants", restaurantHandler.GetRestaurants)
	r.GET("/restaurants/:id", restaurantHandler.GetRestaurantByID)

	// 🔐 Protected routes
	protected := r.Group("/")
	protected.Use(auth.JWTMiddleware())
	{
		protected.POST("/restaurants", restaurantHandler.CreateRestaurant)
		protected.PUT("/restaurants/:id", restaurantHandler.UpdateRestaurant)
		protected.DELETE("/restaurants/:id", restaurantHandler.DeleteRestaurant)
	}

	r.Run(":8080")
}