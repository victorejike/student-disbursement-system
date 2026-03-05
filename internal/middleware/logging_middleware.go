package middleware

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
)

type LoggingMiddleware struct {
	logger *logrus.Logger
}

func NewLoggingMiddleware(logger *logrus.Logger) *LoggingMiddleware {
	return &LoggingMiddleware{
		logger: logger,
	}
}

func (m *LoggingMiddleware) Logger() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Generate request ID
		requestID := uuid.New().String()
		c.Set("requestID", requestID)
		c.Header("X-Request-ID", requestID)

		// Start timer
		start := time.Now()

		// Process request
		c.Next()

		// End timer
		end := time.Now()
		latency := end.Sub(start)

		// Get status code
		statusCode := c.Writer.Status()

		// Get user ID if available
		userID, _ := c.Get("userID")

		// Log entry
		entry := m.logger.WithFields(logrus.Fields{
			"request_id":  requestID,
			"status_code": statusCode,
			"latency":     latency,
			"client_ip":   c.ClientIP(),
			"method":      c.Request.Method,
			"path":        c.Request.URL.Path,
			"user_agent":  c.Request.UserAgent(),
			"user_id":     userID,
		})

		if len(c.Errors) > 0 {
			// Log error
			entry.Error(c.Errors.String())
		} else {
			// Log info
			if statusCode >= 400 && statusCode < 500 {
				entry.Warn("Client error")
			} else if statusCode >= 500 {
				entry.Error("Server error")
			} else {
				entry.Info("Request completed")
			}
		}
	}
}
