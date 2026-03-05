package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/go-redis/redis/v8"
	"golang.org/x/time/rate"
)

type RateLimitMiddleware struct {
	redisClient *redis.Client
	rate        rate.Limit
	burst       int
}

func NewRateLimitMiddleware(redisClient *redis.Client, ratePerMinute int) *RateLimitMiddleware {
	// Convert per minute to per second
	r := rate.Limit(float64(ratePerMinute) / 60.0)

	return &RateLimitMiddleware{
		redisClient: redisClient,
		rate:        r,
		burst:       ratePerMinute,
	}
}

func (m *RateLimitMiddleware) RateLimiter() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get client IP or user ID for rate limiting
		key := c.ClientIP()

		// If user is authenticated, use user ID instead
		if userID, exists := c.Get("userID"); exists {
			key = "user:" + userID.(string)
		}

		limiter := m.getLimiter(key)

		if !limiter.Allow() {
			c.JSON(http.StatusTooManyRequests, gin.H{
				"error":   "Rate Limit Exceeded",
				"message": "Too many requests, please try again later",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

func (m *RateLimitMiddleware) getLimiter(key string) *rate.Limiter {
	// This is a simple implementation. In production, you'd want to store
	// limiters in Redis for distributed rate limiting
	return rate.NewLimiter(m.rate, m.burst)
}
