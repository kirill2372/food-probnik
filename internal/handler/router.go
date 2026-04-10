package handler

import (
	"github.com/gin-gonic/gin"

	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	_ "food-probnik/docs"

	"food-probnik/internal/auth"
	"food-probnik/internal/middleware"
)

func SetupRouter(
	restaurantHandler *RestaurantHandler,
	categoryHandler *CategoryHandler,
	authHandler *AuthHandler,
	cartHandler *CartHandler,
	productHandler *ProductHandler,
	orderHandler *OrderHandler,
) *gin.Engine {

	r := gin.New()

	// -----------------------------
	// Swagger
	// -----------------------------

	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// -----------------------------
	// Global Middleware
	// -----------------------------

	r.Use(middleware.Recovery())
	r.Use(middleware.RequestID())
	r.Use(middleware.Logger())

	// -----------------------------
	// Health / root
	// -----------------------------

	r.GET("/", func(c *gin.Context) {
		c.String(200, "Food Delivery API")
	})

	// -----------------------------
	// API v1
	// -----------------------------

	api := r.Group("/api")
	v1 := api.Group("/v1")

	// -----------------------------
	// AUTH (public)
	// -----------------------------

	authRoutes := v1.Group("/auth")
authRoutes.Use(middleware.RateLimiter())
{
	authRoutes.POST("/register", authHandler.Register)
	authRoutes.POST("/login", authHandler.Login)
}

	// -----------------------------
	// Restaurants (public)
	// -----------------------------

	restaurants := v1.Group("/restaurants")
	{
		restaurants.GET("", restaurantHandler.GetRestaurants)
		restaurants.GET("/:id", restaurantHandler.GetRestaurantByID)
	}

	// -----------------------------
	// Public products
	// -----------------------------

	v1.GET("/categories/:id/products", productHandler.GetByCategory)
	v1.GET("/restaurants/:id/categories", categoryHandler.GetByRestaurant)

	// -----------------------------
	// Protected routes
	// -----------------------------

	protected := v1.Group("/")
	protected.Use(auth.JWTMiddleware())
	{

		protected.POST("/restaurants", restaurantHandler.CreateRestaurant)
		protected.PUT("/restaurants/:id", restaurantHandler.UpdateRestaurant)
		protected.DELETE("/restaurants/:id", restaurantHandler.DeleteRestaurant)

		protected.POST("/categories", categoryHandler.Create)

		protected.POST("/products", productHandler.Create)

		protected.POST("/cart", cartHandler.AddToCart)
		protected.GET("/cart", cartHandler.GetCart)
		protected.DELETE("/cart/item/:id", cartHandler.RemoveItem)
		protected.DELETE("/cart", cartHandler.ClearCart)

		protected.POST("/orders", orderHandler.CreateOrder)
		protected.GET("/orders", orderHandler.GetOrders)
		protected.GET("/orders/:id", orderHandler.GetOrderByID)
		protected.PATCH("/orders/:id/status", orderHandler.UpdateStatus)

	}

	return r
}