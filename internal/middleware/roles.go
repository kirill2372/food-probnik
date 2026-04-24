package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// RequireRole — проверка роли
func RequireRole(roles ...string) gin.HandlerFunc {

	return func(c *gin.Context) {

		userRole := c.GetString("role")
		// 👉 берём роль из JWT

		for _, role := range roles {
			if role == userRole {
				// 👉 если роль разрешена — пускаем дальше
				c.Next()
				return
			}
		}

		// ❌ если нет доступа
		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
			"error": "forbidden",
		})
	}
}