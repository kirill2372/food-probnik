package handler

import "github.com/gin-gonic/gin"

// SetupRouter создаёт роутер и регистрирует все маршруты
// h — это handler с подключённым сервисом
func SetupRouter(h *RestaurantHandler) *gin.Engine {
	r := gin.Default() // создаём Gin с логгером и Recovery middleware

	// Главная страница
	r.GET("/", func(c *gin.Context) {
		c.String(200, "Главная страница нашего сервиса доставки еды")
	})

	// -----------------------------
	// REST маршруты для ресторанов
	// -----------------------------

	// Список всех ресторанов
	r.GET("/restaurants", h.GetRestaurants)

	// Один ресторан по ID
	r.GET("/restaurants/:id", h.GetRestaurantByID)

	// Создать ресторан
	r.POST("/restaurants", h.CreateRestaurant)

	// Обновить ресторан по ID
	r.PUT("/restaurants/:id", h.UpdateRestaurant)

	// Удалить ресторан по ID
	r.DELETE("/restaurants/:id", h.DeleteRestaurant)

	return r
}