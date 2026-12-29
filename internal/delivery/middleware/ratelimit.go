package middleware

import (
	"fmt"
	"scale_models_hub/internal/apperr"
	"scale_models_hub/internal/delivery/httpx"
	"strconv"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"
)

type bucket struct {
	lim  *rate.Limiter
	seen time.Time
}

type RateLimiter struct {
	mu      sync.Mutex
	buckets map[string]*bucket
	r       rate.Limit
	burst   int
	ttl     time.Duration
}

func NewRateLimiter(perMinute int) *RateLimiter {
	rl := &RateLimiter{
		buckets: make(map[string]*bucket),
		r:       rate.Limit(float64(perMinute) / 60.0),
		burst:   perMinute,
		ttl:     time.Hour,
	}
	go rl.cleanup()
	return rl
}

func (rl *RateLimiter) cleanup() {
	ticker := time.NewTicker(time.Hour)
	defer ticker.Stop()
	for range ticker.C {
		now := time.Now()
		rl.mu.Lock()
		for k, b := range rl.buckets {
			if now.Sub(b.seen) > rl.ttl {
				delete(rl.buckets, k)
			}
		}
		rl.mu.Unlock()
	}
}

func (rl *RateLimiter) allow(key string) (bool, time.Duration) {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	b, ok := rl.buckets[key]
	if !ok {
		b = &bucket{lim: rate.NewLimiter(rl.r, rl.burst)}
		rl.buckets[key] = b
	}
	b.seen = time.Now()

	if b.lim.Allow() {
		return true, 0
	}

	res := b.lim.Reserve()
	wait := res.Delay()
	res.Cancel()
	return false, wait
}

func (rl *RateLimiter) Middleware(keyFn func(*gin.Context) string) gin.HandlerFunc {
	return func(c *gin.Context) {
		key := keyFn(c)
		ok, wait := rl.allow(key)
		if !ok {
			secs := int(wait.Seconds())
			if secs < 1 {
				secs = 1
			}
			c.Header("Retry-After", strconv.Itoa(secs))
			httpx.RespondError(c, nil, apperr.RateLimited(
				fmt.Sprintf("слишком много запросов, повторите через %d сек", secs)))
			c.Abort()
			return
		}
		c.Next()
	}
}

func KeyByIP(c *gin.Context) string {
	return "ip:" + c.ClientIP()
}

func KeyByUser(c *gin.Context) string {
	if uid, ok := c.Get(CtxKeyUserID); ok {
		return fmt.Sprintf("user:%v", uid)
	}
	return "ip:" + c.ClientIP()
}
