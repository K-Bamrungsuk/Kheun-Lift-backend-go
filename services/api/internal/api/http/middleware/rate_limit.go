package middleware

import (
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

const maxRateLimitKeys = 100_000

// RateLimiter allows each key a number of tries per window.
// shortcut: limits are local to this process; use shared storage when scaling to multiple instances.
type RateLimiter struct {
	limit  int
	window time.Duration

	mu          sync.Mutex
	entries     map[string]rateLimitEntry
	nextCleanup time.Time
}

type rateLimitEntry struct {
	count   int
	resetAt time.Time
}

func NewRateLimiter(limit int, window time.Duration) *RateLimiter {
	return &RateLimiter{limit: limit, window: window, entries: make(map[string]rateLimitEntry)}
}

// Take counts one try of key. When the key has none left it answers 429 and returns false.
func (limiter *RateLimiter) Take(c *gin.Context, key string) bool {
	limiter.mu.Lock()
	now := time.Now()
	if !now.Before(limiter.nextCleanup) {
		for key, value := range limiter.entries {
			if !now.Before(value.resetAt) {
				delete(limiter.entries, key)
			}
		}
		limiter.nextCleanup = now.Add(limiter.window)
	}

	current := limiter.entries[key]
	if !now.Before(current.resetAt) {
		delete(limiter.entries, key)
		current = rateLimitEntry{resetAt: now.Add(limiter.window)}
	}

	retryAfter := 0
	switch {
	case current.count >= limiter.limit:
		retryAfter = int((current.resetAt.Sub(now) + time.Second - 1) / time.Second)
	case current.count == 0 && len(limiter.entries) >= maxRateLimitKeys:
		retryAfter = int(limiter.window / time.Second)
	default:
		current.count++
		limiter.entries[key] = current
	}
	limiter.mu.Unlock()

	if retryAfter > 0 {
		c.Header("Retry-After", strconv.Itoa(retryAfter))
		c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
			"message": "Too many requests. Please try again later.",
		})
		return false
	}
	return true
}

// Refund gives key one try back.
func (limiter *RateLimiter) Refund(key string) {
	limiter.mu.Lock()
	defer limiter.mu.Unlock()
	current := limiter.entries[key]
	if current.count <= 1 {
		delete(limiter.entries, key)
		return
	}
	current.count--
	limiter.entries[key] = current
}

// RateLimit allows each IP limit requests per minute.
func RateLimit(limit int) gin.HandlerFunc {
	limiter := NewRateLimiter(limit, time.Minute)
	return func(c *gin.Context) {
		c.Header("Cache-Control", "no-store")
		if limiter.Take(c, c.ClientIP()) {
			c.Next()
		}
	}
}
