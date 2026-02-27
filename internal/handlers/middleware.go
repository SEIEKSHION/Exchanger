package handlers

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func CORSMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Credentials", "true")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Header("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	}
}

func RequestIDMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		requestID := c.GetHeader("X-Request-ID")
		if requestID == "" {
			requestID = uuid.New().String()
		}

		c.Set("requestID", requestID)
		c.Header("X-Request-ID", requestID)

		c.Next()
	}
}

func RateLimitMiddleware(maxRequests int, window time.Duration) gin.HandlerFunc {
	type RequestInfo struct {
		Count int
		Time  time.Time
	}

	requests := make(map[string]*RequestInfo)

	return func(c *gin.Context) {
		ip := c.ClientIP()

		now := time.Now()

		if info, exists := requests[ip]; exists {
			if now.Sub(info.Time) < window {
				if info.Count >= maxRequests {
					c.JSON(http.StatusTooManyRequests, gin.H{
						"error": "Rate limit exceeded",
					})
					c.Abort()
					return
				}
				info.Count++
			} else {
				requests[ip] = &RequestInfo{Count: 1, Time: now}
			}
		} else {
			requests[ip] = &RequestInfo{Count: 1, Time: now}
		}

		c.Next()
	}
}
