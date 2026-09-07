package middleware

import (
	"context"
	"net/http"
	"os"
	"strconv"
	"sync"
	"time"

	"backend-jokes4bapak/internal/shared/response"
	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"
)

type visitor struct {
	limiter  *rate.Limiter
	lastSeen time.Time
}

type ipRateLimiter struct {
	visitors map[string]*visitor
	mu       sync.Mutex
	limit    rate.Limit
	burst    int
	ttl      time.Duration
}

func newIPRateLimiter(ctx context.Context, rps float64, burst int, ttl time.Duration) *ipRateLimiter {
	rl := &ipRateLimiter{
		visitors: make(map[string]*visitor),
		limit:    rate.Limit(rps),
		burst:    burst,
		ttl:      ttl,
	}

	go rl.cleanupVisitors(ctx)

	return rl
}

func (rl *ipRateLimiter) cleanupVisitors(ctx context.Context) {
	ticker := time.NewTicker(rl.ttl)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			rl.mu.Lock()
			for ip, v := range rl.visitors {
				if time.Since(v.lastSeen) > rl.ttl {
					delete(rl.visitors, ip)
				}
			}
			rl.mu.Unlock()
		}
	}
}

func (rl *ipRateLimiter) middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := c.ClientIP()

		rl.mu.Lock()
		v, exists := rl.visitors[ip]
		if !exists {
			v = &visitor{
				limiter: rate.NewLimiter(rl.limit, rl.burst),
			}
			rl.visitors[ip] = v
		}
		v.lastSeen = time.Now()
		limiter := v.limiter
		rl.mu.Unlock()

		if !limiter.Allow() {
			response.Error(c, http.StatusTooManyRequests, "rate limit exceeded")
			c.Abort()
			return
		}

		c.Next()
	}
}

// NewRateLimiter creates an isolated IP-based rate limiter middleware with custom RPS and burst.
func NewRateLimiter(ctx context.Context, rps float64, burst int) gin.HandlerFunc {
	rl := newIPRateLimiter(ctx, rps, burst, 3*time.Minute)
	return rl.middleware()
}

// RateLimiter returns a gin.HandlerFunc for IP-based rate limiting.
func RateLimiter() gin.HandlerFunc {
	return RateLimiterWithContext(context.Background())
}

// RateLimiterWithContext returns a gin.HandlerFunc for IP-based rate limiting and stops cleanup when ctx is cancelled.
func RateLimiterWithContext(ctx context.Context) gin.HandlerFunc {
	rps := 10.0 // default RPS
	if rpsVal, err := strconv.ParseFloat(os.Getenv("RATE_LIMIT_RPS"), 64); err == nil && rpsVal > 0 {
		rps = rpsVal
	}

	burst := 20 // default burst
	if burstVal, err := strconv.Atoi(os.Getenv("RATE_LIMIT_BURST")); err == nil && burstVal > 0 {
		burst = burstVal
	}

	return NewRateLimiter(ctx, rps, burst)
}

// LoginRateLimiterWithContext returns a strict IP-based rate limiter tailored for admin login endpoints.
// Defaults to 5 requests per minute (burst 5) unless overridden via LOGIN_RATE_LIMIT_RPS and LOGIN_RATE_LIMIT_BURST.
func LoginRateLimiterWithContext(ctx context.Context) gin.HandlerFunc {
	rps := 5.0 / 60.0 // 5 attempts per minute
	if rpsVal, err := strconv.ParseFloat(os.Getenv("LOGIN_RATE_LIMIT_RPS"), 64); err == nil && rpsVal > 0 {
		rps = rpsVal
	}

	burst := 5
	if burstVal, err := strconv.Atoi(os.Getenv("LOGIN_RATE_LIMIT_BURST")); err == nil && burstVal > 0 {
		burst = burstVal
	}

	rl := newIPRateLimiter(ctx, rps, burst, 10*time.Minute)
	return rl.middleware()
}
