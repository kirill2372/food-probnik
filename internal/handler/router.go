package handler

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.opentelemetry.io/contrib/instrumentation/github.com/gin-gonic/gin/otelgin"
	"github.com/jackc/pgx/v5/pgxpool"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	_ "food-probnik/docs"

	"food-probnik/internal/auth"
	"food-probnik/internal/middleware"
	"food-probnik/internal/storage"
)

func SetupRouter(
	restaurantHandler *RestaurantHandler,
	categoryHandler *CategoryHandler,
	authHandler *AuthHandler,
	cartHandler *CartHandler,
	productHandler *ProductHandler,
	orderHandler *OrderHandler,
	db *pgxpool.Pool,                    // 👈 ДОБАВЛЕНО
	redisClient *storage.RedisClient,    // 👈 ДОБАВЛЕНО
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
	r.Use(middleware.MetricsMiddleware())
	r.Use(otelgin.Middleware("food-backend"))

	// -----------------------------
	// Health / root
	// -----------------------------

	r.GET("/", func(c *gin.Context) {
		c.String(200, "Food Delivery API")
	})

	// -----------------------------
	// Health check endpoint (реальная проверка)
	// -----------------------------

	r.GET("/health", func(c *gin.Context) {
		ctx := context.Background()

		// проверка БД
		if err := db.Ping(ctx); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"status": "db down",
			})
			return
		}

		// проверка Redis
		if err := redisClient.Ping(ctx); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"status": "redis down",
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"status": "ok",
		})
	})

	r.GET("/metrics", gin.WrapH(promhttp.Handler()))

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

		protected.POST(
			"/restaurants",
			middleware.RequireRole("owner", "admin"),
			restaurantHandler.CreateRestaurant,
		)
		protected.PUT(
			"/restaurants/:id",
			middleware.RequireRole("owner", "admin"),
			restaurantHandler.UpdateRestaurant,
		)

		protected.DELETE(
			"/restaurants/:id",
			middleware.RequireRole("owner", "admin"),
			restaurantHandler.DeleteRestaurant,
		)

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