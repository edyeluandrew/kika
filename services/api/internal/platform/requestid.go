package platform

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

const (
	// RequestIDHeader is the HTTP header used to propagate request IDs.
	RequestIDHeader = "X-Request-ID"
	requestIDKey    = "requestId"
)

// EnsureRequestID returns an existing request ID or generates a new one.
func EnsureRequestID(c *gin.Context) string {
	requestID := c.GetHeader(RequestIDHeader)
	if requestID == "" {
		requestID = "req_" + uuid.NewString()
	}

	c.Set(requestIDKey, requestID)
	c.Writer.Header().Set(RequestIDHeader, requestID)
	return requestID
}

// RequestIDFromContext reads the request ID previously stored on the Gin context.
func RequestIDFromContext(c *gin.Context) string {
	if value, ok := c.Get(requestIDKey); ok {
		if requestID, ok := value.(string); ok {
			return requestID
		}
	}
	return EnsureRequestID(c)
}
