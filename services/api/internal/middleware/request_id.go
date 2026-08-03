package middleware

import (
	"github.com/gin-gonic/gin"
	"github.com/kika-app/kika/services/api/internal/platform"
)

// RequestID attaches a unique request identifier to every request.
func RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		platform.EnsureRequestID(c)
		c.Next()
	}
}
