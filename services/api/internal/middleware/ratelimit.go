package middleware

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/kika-app/kika/services/api/internal/platform"
)

type visitor struct {
	count    int
	resetAt  time.Time
}

// RateLimit is a simple per-IP fixed-window limiter for auth endpoints.
func RateLimit(limitPerMinute int) gin.HandlerFunc {
	var mu sync.Mutex
	visitors := make(map[string]*visitor)

	go func() {
		ticker := time.NewTicker(5 * time.Minute)
		defer ticker.Stop()
		for range ticker.C {
			mu.Lock()
			now := time.Now()
			for key, v := range visitors {
				if now.After(v.resetAt) {
					delete(visitors, key)
				}
			}
			mu.Unlock()
		}
	}()

	return func(c *gin.Context) {
		ip := c.ClientIP()
		now := time.Now()

		mu.Lock()
		v, ok := visitors[ip]
		if !ok || now.After(v.resetAt) {
			visitors[ip] = &visitor{count: 1, resetAt: now.Add(time.Minute)}
			mu.Unlock()
			c.Next()
			return
		}

		if v.count >= limitPerMinute {
			mu.Unlock()
			platform.Fail(c, http.StatusTooManyRequests, "RATE_LIMITED", "Too many authentication attempts. Try again shortly.", nil)
			c.Abort()
			return
		}

		v.count++
		mu.Unlock()
		c.Next()
	}
}
