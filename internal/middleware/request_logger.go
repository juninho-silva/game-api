package middleware

import (
	"log"
	"time"

	"github.com/gin-gonic/gin"
)

func RequestLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		startTime := time.Now()
		requestPath := c.Request.URL.Path
		requestMethod := c.Request.Method

		c.Next()

		elapsed := time.Since(startTime)
		statusCode := c.Writer.Status()
		clientIP := c.ClientIP()

		log.Printf("[%s] %s %s | Status: %d | Duration: %v | IP: %s",
			requestMethod,
			requestPath,
			c.Request.Proto,
			statusCode,
			elapsed,
			clientIP,
		)
	}
}
