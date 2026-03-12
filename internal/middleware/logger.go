package middleware

import (
	"log"
	"time"

	"github.com/gin-gonic/gin"
)

// Logger — middleware логирования запросов
func Logger() gin.HandlerFunc {
	return func(c *gin.Context) {

		start := time.Now()

		// выполняем следующий handler
		c.Next()

		duration := time.Since(start)

		log.Printf(
			"%s %s %d %s",
			c.Request.Method,
			c.Request.URL.Path,
			c.Writer.Status(),
			duration,
		)
	}
}