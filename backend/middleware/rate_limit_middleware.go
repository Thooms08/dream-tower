package middleware

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

// rateLimitEntry tracks request count and window start time per IP.
type rateLimitEntry struct {
	count     int
	windowStart time.Time
	mu        sync.Mutex
}

var (
	rateLimitStore = make(map[string]*rateLimitEntry)
	storeMu        sync.Mutex
)

// RateLimit returns a simple in-memory rate limiter middleware.
// maxRequests: maximum number of requests allowed per window.
// windowDuration: the time window for counting requests.
func RateLimit(maxRequests int, windowDuration time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := c.ClientIP()

		storeMu.Lock()
		entry, exists := rateLimitStore[ip]
		if !exists {
			entry = &rateLimitEntry{windowStart: time.Now()}
			rateLimitStore[ip] = entry
		}
		storeMu.Unlock()

		entry.mu.Lock()
		defer entry.mu.Unlock()

		now := time.Now()

		// Reset window if expired
		if now.Sub(entry.windowStart) > windowDuration {
			entry.count = 0
			entry.windowStart = now
		}

		entry.count++

		if entry.count > maxRequests {
			c.JSON(http.StatusTooManyRequests, gin.H{
				"success": false,
				"message": "Too many requests. Please try again later.",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}
