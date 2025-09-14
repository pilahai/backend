package middlewares

import (
	"log"
	"time"

	"github.com/gin-gonic/gin"
)

// LoggerMiddleware logs details of each HTTP request
func LoggerMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		// Process request
		c.Next()

		// After request
		duration := time.Since(start)
		status := c.Writer.Status()

		log.Printf(
			"[PilahAI] %s %s | %d | %s",
			c.Request.Method,
			c.Request.URL.Path,
			status,
			duration,
		)
	}
}
