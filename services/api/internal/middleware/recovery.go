package middleware

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/kika-app/kika/services/api/internal/platform"
)

// Recovery recovers from panics and returns a safe API error response.
func Recovery(logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if recovered := recover(); recovered != nil {
				logger.Error("panic_recovered",
					"requestId", platform.RequestIDFromContext(c),
					"error", recovered,
					"path", c.Request.URL.Path,
				)
				platform.Fail(
					c,
					http.StatusInternalServerError,
					"INTERNAL_ERROR",
					"An unexpected error occurred.",
					nil,
				)
				c.Abort()
			}
		}()

		c.Next()
	}
}
