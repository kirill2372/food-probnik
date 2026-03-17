package handler

import (
	"github.com/gin-gonic/gin"

	"food-probnik/internal/middleware"
	"food-probnik/internal/auth"
)

// SetupRouter создаёт роутер и регистрирует все маршруты
func SetupRouter(
	restaurantHandler *RestaurantHandler,
	categoryHandler *CategoryHandler,
	authHandler *AuthHandler,
) *gin.Engine {

	r := gin.New()

	// -----------------------------
	// middleware
	// -----------------------------

	r.Use(middleware.Recovery())
	r.Use(middleware.RequestID())
	r.Use(middleware.Logger())

	// -----------------------------
	// главная страница
	// -----------------------------

	r.GET("/", func(c *gin.Context) {
		c.String(200, "Главная страница нашего сервиса доставки еды")
	})

	// -----------------------------
	// API
	// -----------------------------

	api := r.Group("/api")

	v1 := api.Group("/v1")

	// -----------------------------
	// AUTH (публичные маршруты)
	// -----------------------------

	authRoutes := v1.Group("/auth")
	{
		authRoutes.POST("/register", authHandler.Register)
		authRoutes.POST("/login", authHandler.Login)
	}

	// -----------------------------
	// Публичные рестораны
	// -----------------------------

	restaurants := v1.Group("/restaurants")
	{
		restaurants.GET("", restaurantHandler.GetRestaurants)
		restaurants.GET("/:id", restaurantHandler.GetRestaurantByID)
	}

	// -----------------------------
	// Защищённые маршруты
	// -----------------------------

	protected := v1.Group("/")
	protected.Use(auth.JWTMiddleware())
	{
		protected.POST("/restaurants", restaurantHandler.CreateRestaurant)
		protected.PUT("/restaurants/:id", restaurantHandler.UpdateRestaurant)
		protected.DELETE("/restaurants/:id", restaurantHandler.DeleteRestaurant)

		protected.POST("/categories", categoryHandler.Create)
	}

	// -----------------------------
	// категории ресторана
	// -----------------------------

	v1.GET("/restaurants/:id/categories", categoryHandler.GetByRestaurant)

	return r
}