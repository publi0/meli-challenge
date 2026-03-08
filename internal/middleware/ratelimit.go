package middleware

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"
)

const (
	defaultCleanupInterval = 5 * time.Minute
	defaultMaxAge          = 10 * time.Minute
)

// RateLimiterConfig holds rate limiter configuration
type RateLimiterConfig struct {
	RequestsPerSecond float64
	BurstSize         int
}

// DefaultRateLimiterConfig returns sensible defaults
func DefaultRateLimiterConfig() RateLimiterConfig {
	return RateLimiterConfig{
		RequestsPerSecond: 10,
		BurstSize:         20,
	}
}

// IPRateLimiter manages rate limiters per IP with automatic cleanup
type IPRateLimiter struct {
	limiters map[string]*limiterEntry
	mu       *sync.RWMutex
	rps      float64
	burst    int
}

type limiterEntry struct {
	limiter  *rate.Limiter
	lastSeen time.Time
}

// NewIPRateLimiter creates a new IP-based rate limiter with automatic cleanup
func NewIPRateLimiter(rps float64, burst int) *IPRateLimiter {
	limiter := &IPRateLimiter{
		limiters: make(map[string]*limiterEntry),
		mu:       &sync.RWMutex{},
		rps:      rps,
		burst:    burst,
	}
	go limiter.cleanupLoop()
	return limiter
}

func (i *IPRateLimiter) cleanupLoop() {
	ticker := time.NewTicker(defaultCleanupInterval)
	for range ticker.C {
		i.cleanup()
	}
}

func (i *IPRateLimiter) cleanup() {
	i.mu.Lock()
	defer i.mu.Unlock()

	cutoff := time.Now().Add(-defaultMaxAge)
	for ip, entry := range i.limiters {
		if entry.lastSeen.Before(cutoff) {
			delete(i.limiters, ip)
		}
	}
}

// GetLimiter returns a rate limiter for the given IP
func (i *IPRateLimiter) GetLimiter(ip string) *rate.Limiter {
	i.mu.RLock()
	entry, exists := i.limiters[ip]
	i.mu.RUnlock()

	if !exists {
		i.mu.Lock()
		entry, exists = i.limiters[ip]
		if !exists {
			entry = &limiterEntry{
				limiter:  rate.NewLimiter(rate.Limit(i.rps), i.burst),
				lastSeen: time.Now(),
			}
			i.limiters[ip] = entry
		}
		i.mu.Unlock()
		return entry.limiter
	}

	i.mu.Lock()
	entry.lastSeen = time.Now()
	i.mu.Unlock()
	return entry.limiter
}

// RateLimit returns a gin middleware that rate limits by IP
func RateLimit(config RateLimiterConfig) gin.HandlerFunc {
	limiter := NewIPRateLimiter(config.RequestsPerSecond, config.BurstSize)

	return func(c *gin.Context) {
		ip := c.ClientIP()
		if ip == "" {
			ip = c.Request.RemoteAddr
		}

		if !limiter.GetLimiter(ip).Allow() {
			c.JSON(http.StatusTooManyRequests, gin.H{
				"error": "rate limit exceeded",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}
