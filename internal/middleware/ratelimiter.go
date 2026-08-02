package middleware

import (
	"context"
	"net/http"
	"os"
	"strconv"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"
)

type visitor struct {
	limiter  *rate.Limiter
	lastSeen time.Time
}

var (
	visitors    = make(map[string]*visitor)
	mu          sync.Mutex
	cleanupOnce sync.Once
)

func cleanupVisitors(ctx context.Context) {
	ticker := time.NewTicker(3 * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			mu.Lock()
			for ip, v := range visitors {
				if time.Since(v.lastSeen) > 3*time.Minute {
					delete(visitors, ip)
				}
			}
			mu.Unlock()
		}
	}
}

// RateLimiter returns a gin.HandlerFunc for IP-based rate limiting
func RateLimiter() gin.HandlerFunc {
	return RateLimiterWithContext(context.Background())
}

// RateLimiterWithContext returns a gin.HandlerFunc for IP-based rate limiting and stops cleanup when ctx is cancelled
func RateLimiterWithContext(ctx context.Context) gin.HandlerFunc {
	cleanupOnce.Do(func() {
		go cleanupVisitors(ctx)
	})

	rpsStr := os.Getenv("RATE_LIMIT_RPS")
	burstStr := os.Getenv("RATE_LIMIT_BURST")

	rps := 10.0 // default RPS
	if rpsVal, err := strconv.ParseFloat(rpsStr, 64); err == nil && rpsVal > 0 {
		rps = rpsVal
	}

	burst := 20 // default burst
	if burstVal, err := strconv.Atoi(burstStr); err == nil && burstVal > 0 {
		burst = burstVal
	}

	limit := rate.Limit(rps)

	return func(c *gin.Context) {
		ip := c.ClientIP()

		mu.Lock()
		v, exists := visitors[ip]
		if !exists {
			v = &visitor{
				limiter: rate.NewLimiter(limit, burst),
			}
			visitors[ip] = v
		}
		v.lastSeen = time.Now()
		limiter := v.limiter
		mu.Unlock()

		if !limiter.Allow() {
			c.JSON(http.StatusTooManyRequests, gin.H{
				"error": "rate limit exceeded",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}
