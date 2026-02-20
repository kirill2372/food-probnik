package main

import (
	"github.com/gin-gonic/gin"
	"food-probnik/internal/handler"
)

func main() {

	// Создаём роутер
	router := gin.Default()

	// Главная страница
	router.GET("/", func(c *gin.Context) {
		c.String(200, "Главная страница нашего сервиса доставки еды")
	})

	// Получение всех ресторанов
	router.GET("/restaurants", handler.GetRestaurants)

	// Получение одного ресторана по ID
	router.GET("/restaurants/:id", handler.GetRestaurantByID)
// Создание нового ресторана
router.POST("/restaurants", handler.CreateRestaurant)
	// Запуск сервера
	router.Run(":8080")
}