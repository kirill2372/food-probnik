package handler

import (
	"github.com/gin-gonic/gin"
	"food-probnik/internal/middleware"
)

// SetupRouter создаёт роутер и регистрирует все маршруты
func SetupRouter(
	restaurantHandler *RestaurantHandler,
	categoryHandler *CategoryHandler,
) *gin.Engine {

	r := gin.Default()
	
	r.Use(middleware.Recovery())
	r.Use(middleware.RequestID())
	r.Use(middleware.Logger())



	// главная страница
	r.GET("/", func(c *gin.Context) {
		c.String(200, "Главная страница нашего сервиса доставки еды")
	})

	// создаём группу API
	api := r.Group("/api")

	// версия API
	v1 := api.Group("/v1")

	// -----------------------------
	// рестораны
	// -----------------------------

	v1.GET("/restaurants", restaurantHandler.GetRestaurants)
	v1.GET("/restaurants/:id", restaurantHandler.GetRestaurantByID)
	v1.POST("/restaurants", restaurantHandler.CreateRestaurant)
	v1.PUT("/restaurants/:id", restaurantHandler.UpdateRestaurant)
	v1.DELETE("/restaurants/:id", restaurantHandler.DeleteRestaurant)

	// -----------------------------
	// категории
	// -----------------------------

	v1.POST("/categories", categoryHandler.Create)
	v1.GET("/restaurants/:restaurant_id/categories", categoryHandler.GetByRestaurant)

	return r
}