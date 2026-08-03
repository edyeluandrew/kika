package platform

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// APIResponse is the standard envelope returned by every Kika REST endpoint.
type APIResponse struct {
	Success   bool        `json:"success"`
	Data      interface{} `json:"data"`
	Error     *APIError   `json:"error"`
	RequestID string      `json:"requestId"`
}

// APIError describes a client-safe failure.
type APIError struct {
	Code    string      `json:"code"`
	Message string      `json:"message"`
	Details interface{} `json:"details"`
}

// Success writes a successful API envelope.
func Success(c *gin.Context, status int, data interface{}) {
	c.JSON(status, APIResponse{
		Success:   true,
		Data:      data,
		Error:     nil,
		RequestID: RequestIDFromContext(c),
	})
}

// Fail writes a failure API envelope without leaking internal details.
func Fail(c *gin.Context, status int, code, message string, details interface{}) {
	c.JSON(status, APIResponse{
		Success: false,
		Data:    nil,
		Error: &APIError{
			Code:    code,
			Message: message,
			Details: details,
		},
		RequestID: RequestIDFromContext(c),
	})
}

// InternalError is a convenience helper for unexpected failures.
func InternalError(c *gin.Context) {
	Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "An unexpected error occurred.", nil)
}
