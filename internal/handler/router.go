package handler

import (
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
    ginSwagger "github.com/swaggo/gin-swagger"

    _ "food-probnik/docs"

	"food-probnik/internal/middleware"
	"food-probnik/internal/auth"
)

// SetupRouter создаёт роутер и регистрирует все маршруты
func SetupRouter(
	restaurantHandler *RestaurantHandler,
	categoryHandler *CategoryHandler,
	authHandler *AuthHandler,
	cartHandler *CartHandler,
	productHandler *ProductHandler, 
	orderHandler *OrderHandler,// 👈 1. ДОБАВЛЕНО: новый аргумент
) *gin.Engine {

	r := gin.New()
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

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

		protected.POST("/cart", cartHandler.AddToCart)
		protected.GET("/cart", cartHandler.GetCart)
		protected.DELETE("/cart/item/:id", cartHandler.RemoveItem)
		protected.DELETE("/cart", cartHandler.ClearCart)
		
		// 👇 2. ДОБАВЛЕНО: защищённый роут для создания продукта
		protected.POST("/products", productHandler.Create)
		// создание заказа
		protected.POST("/orders", orderHandler.CreateOrder)
		protected.GET("/orders", orderHandler.GetOrders)
		protected.GET("/orders/:id", orderHandler.GetOrderByID)
		protected.PATCH("/orders/:id/status", orderHandler.UpdateStatus)
	}

	// -----------------------------
	// категории ресторана
	// -----------------------------

	v1.GET("/restaurants/:id/categories", categoryHandler.GetByRestaurant)
	
	// 👇 3. ДОБАВЛЕНО: публичный роут для продуктов по категории
	v1.GET("/categories/:id/products", productHandler.GetByCategory)

	return r
}