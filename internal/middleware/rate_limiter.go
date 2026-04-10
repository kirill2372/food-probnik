package middleware

import (
	"net/http"
	"sync"
	"time"

	"golang.org/x/time/rate"

	"github.com/gin-gonic/gin"
)

type client struct {
	limiter  *rate.Limiter
	lastSeen time.Time
}

var (
	clients = make(map[string]*client)
	mu      sync.Mutex
)

// RateLimiter ограничивает количество запросов с одного IP
func RateLimiter() gin.HandlerFunc {

	return func(c *gin.Context) {

		ip := c.ClientIP()

		mu.Lock()

		if _, exists := clients[ip]; !exists {

			clients[ip] = &client{
				limiter: rate.NewLimiter(5, 5), // 5 req/sec burst 5
			}

		}

		clients[ip].lastSeen = time.Now()

		limiter := clients[ip].limiter

		mu.Unlock()

		if !limiter.Allow() {

			c.JSON(http.StatusTooManyRequests, gin.H{
				"error": "too many requests",
			})

			c.Abort()
			return
		}

		c.Next()
	}
}
func cleanupClients() {

	for {

		time.Sleep(time.Minute)

		mu.Lock()

		for ip, client := range clients {

			if time.Since(client.lastSeen) > 3*time.Minute {
				delete(clients, ip)
			}

		}

		mu.Unlock()
	}
}
func init() {
	go cleanupClients()
}