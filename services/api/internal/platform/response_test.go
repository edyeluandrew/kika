package platform

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestSuccessEnvelope(t *testing.T) {
	gin.SetMode(gin.TestMode)
	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	c.Request = httptest.NewRequest(http.MethodGet, "/health", nil)
	c.Set("requestId", "req_test_123")

	Success(c, http.StatusOK, map[string]string{"status": "ok"})

	var body APIResponse
	if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	if !body.Success {
		t.Fatal("expected success=true")
	}
	if body.Error != nil {
		t.Fatal("expected error=null")
	}
	if body.RequestID != "req_test_123" {
		t.Fatalf("unexpected request id: %s", body.RequestID)
	}
}

func TestFailEnvelope(t *testing.T) {
	gin.SetMode(gin.TestMode)
	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	c.Request = httptest.NewRequest(http.MethodGet, "/ready", nil)
	c.Set("requestId", "req_test_456")

	Fail(c, http.StatusServiceUnavailable, "NOT_READY", "Database is not ready.", nil)

	var body APIResponse
	if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	if body.Success {
		t.Fatal("expected success=false")
	}
	if body.Error == nil || body.Error.Code != "NOT_READY" {
		t.Fatalf("unexpected error payload: %#v", body.Error)
	}
}
