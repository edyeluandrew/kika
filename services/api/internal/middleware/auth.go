package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/kika-app/kika/services/api/internal/auth"
	"github.com/kika-app/kika/services/api/internal/platform"
)

// RequireAuth validates the access token from cookie or Authorization header.
func RequireAuth(tokens *auth.TokenManager) gin.HandlerFunc {
	return func(c *gin.Context) {
		raw := auth.AccessTokenFromRequest(c)
		if raw == "" {
			platform.Fail(c, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required.", nil)
			c.Abort()
			return
		}

		claims, err := tokens.ParseAccessToken(raw)
		if err != nil {
			platform.Fail(c, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required.", nil)
			c.Abort()
			return
		}

		userID, err := uuid.Parse(claims.UserID)
		if err != nil {
			platform.Fail(c, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required.", nil)
			c.Abort()
			return
		}

		c.Set(auth.ContextUserIDKey, userID)
		c.Set(auth.ContextUserEmailKey, claims.Email)
		c.Next()
	}
}

// RequireAdmin ensures the authenticated user has the ADMIN role.
func RequireAdmin(authService *auth.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		raw, ok := c.Get(auth.ContextUserIDKey)
		if !ok {
			platform.Fail(c, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required.", nil)
			c.Abort()
			return
		}
		userID, ok := raw.(uuid.UUID)
		if !ok {
			platform.Fail(c, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required.", nil)
			c.Abort()
			return
		}
		isAdmin, err := authService.IsAdmin(c.Request.Context(), userID)
		if err != nil || !isAdmin {
			platform.Fail(c, http.StatusForbidden, "FORBIDDEN", "Admin access required.", nil)
			c.Abort()
			return
		}
		c.Next()
	}
}
