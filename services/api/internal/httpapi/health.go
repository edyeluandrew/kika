package httpapi

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/kika-app/kika/services/api/internal/database"
	"github.com/kika-app/kika/services/api/internal/platform"
)

// HealthHandler serves liveness and readiness probes.
type HealthHandler struct {
	pool           *pgxpool.Pool
	healthTimeout  time.Duration
	startedAt      time.Time
	serviceVersion string
}

// NewHealthHandler constructs a health handler.
func NewHealthHandler(pool *pgxpool.Pool, healthTimeout time.Duration) *HealthHandler {
	return &HealthHandler{
		pool:           pool,
		healthTimeout:  healthTimeout,
		startedAt:      time.Now().UTC(),
		serviceVersion: "0.1.0",
	}
}

// Health is a liveness probe that does not depend on external systems.
func (h *HealthHandler) Health(c *gin.Context) {
	platform.Success(c, http.StatusOK, gin.H{
		"status":    "ok",
		"service":   "kika-api",
		"version":   h.serviceVersion,
		"startedAt": h.startedAt,
	})
}

// Ready is a readiness probe that verifies PostgreSQL connectivity.
func (h *HealthHandler) Ready(c *gin.Context) {
	if h.pool == nil {
		platform.Fail(c, http.StatusServiceUnavailable, "NOT_READY", "Database pool is not configured.", nil)
		return
	}

	if err := database.Ping(c.Request.Context(), h.pool, h.healthTimeout); err != nil {
		platform.Fail(c, http.StatusServiceUnavailable, "NOT_READY", "Database is not ready.", nil)
		return
	}

	platform.Success(c, http.StatusOK, gin.H{
		"status":   "ready",
		"service":  "kika-api",
		"database": "up",
	})
}
