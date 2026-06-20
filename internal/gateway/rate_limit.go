package gateway

import (
	"net"
	"net/http"
	"sync"
	"time"
)

type tokenBucket struct {
	mu       sync.Mutex
	tokens   float64
	lastFill time.Time
	rps      float64
	burst    float64
}

func newTokenBucket(rps float64, burst int) *tokenBucket {
	if rps <= 0 {
		rps = 1000000
	}
	if burst <= 0 {
		burst = 1
	}
	now := time.Now()
	return &tokenBucket{
		tokens:   float64(burst),
		lastFill: now,
		rps:      rps,
		burst:    float64(burst),
	}
}

func (tb *tokenBucket) allow(now time.Time) bool {
	tb.mu.Lock()
	defer tb.mu.Unlock()

	elapsed := now.Sub(tb.lastFill).Seconds()
	tb.lastFill = now
	tb.tokens += elapsed * tb.rps
	if tb.tokens > tb.burst {
		tb.tokens = tb.burst
	}
	if tb.tokens < 1 {
		return false
	}
	tb.tokens -= 1
	return true
}

type RateLimiter struct {
	mu      sync.RWMutex
	buckets map[string]*tokenBucket
}

func NewRateLimiter() *RateLimiter {
	return &RateLimiter{
		buckets: make(map[string]*tokenBucket),
	}
}

func (r *RateLimiter) Middleware(routeLookup func(routeID string) (RouteRuntime, bool)) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			routeID := RouteIDFromContext(req.Context())
			route, ok := routeLookup(routeID)
			if !ok {
				http.Error(w, "route not found", http.StatusInternalServerError)
				return
			}
			bucket := r.bucketFor(route, req)
			if !bucket.allow(time.Now()) {
				http.Error(w, "rate limit exceeded", http.StatusTooManyRequests)
				return
			}
			next.ServeHTTP(w, req)
		})
	}
}

func (r *RateLimiter) bucketFor(route RouteRuntime, req *http.Request) *tokenBucket {
	key := route.ID + ":" + clientKey(req)

	r.mu.RLock()
	b, ok := r.buckets[key]
	r.mu.RUnlock()
	if ok {
		return b
	}

	r.mu.Lock()
	defer r.mu.Unlock()
	if b, ok = r.buckets[key]; ok {
		return b
	}
	b = newTokenBucket(route.RateLimitRPS, route.RateLimitBurst)
	r.buckets[key] = b
	return b
}

func clientKey(req *http.Request) string {
	addr := req.Header.Get("X-Forwarded-For")
	if addr != "" {
		return addr
	}
	host, _, err := net.SplitHostPort(req.RemoteAddr)
	if err != nil {
		return req.RemoteAddr
	}
	return host
}
