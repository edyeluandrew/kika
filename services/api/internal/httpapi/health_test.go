package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/kika-app/kika/services/api/internal/platform"
)

func TestHealthEndpoint(t *testing.T) {
	gin.SetMode(gin.TestMode)
	handler := NewHealthHandler(nil, time.Second)

	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set("requestId", "req_health_test")
		c.Next()
	})
	router.GET("/health", handler.Health)

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}

	var body platform.APIResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !body.Success {
		t.Fatal("expected success envelope")
	}
}

func TestReadyWithoutPool(t *testing.T) {
	gin.SetMode(gin.TestMode)
	handler := NewHealthHandler(nil, time.Second)

	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set("requestId", "req_ready_test")
		c.Next()
	})
	router.GET("/ready", handler.Ready)

	req := httptest.NewRequest(http.MethodGet, "/ready", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503, got %d", rec.Code)
	}
}
