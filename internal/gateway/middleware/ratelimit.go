package middleware

import (
	"net/http"
	"sync"
	"time"

	"github.com/abuka13/adibet/internal/shared/httputil"
	"golang.org/x/time/rate"
)

type RateLimiter struct {
	mu       sync.Mutex
	visitors map[string]*visitor
	r        rate.Limit
	b        int
}

type visitor struct {
	limiter  *rate.Limiter
	lastSeen time.Time
}

func NewRateLimiter(rps float64, burst int) *RateLimiter {
	rl := &RateLimiter{
		visitors: make(map[string]*visitor),
		r:        rate.Limit(rps),
		b:        burst,
	}
	go rl.cleanup()
	return rl
}

func (rl *RateLimiter) cleanup() {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()
	for range ticker.C {
		rl.mu.Lock()
		for k, v := range rl.visitors {
			if time.Since(v.lastSeen) > 5*time.Minute {
				delete(rl.visitors, k)
			}
		}
		rl.mu.Unlock()
	}
}

func (rl *RateLimiter) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key := clientKey(r)
		rl.mu.Lock()
		v, ok := rl.visitors[key]
		if !ok {
			v = &visitor{limiter: rate.NewLimiter(rl.r, rl.b)}
			rl.visitors[key] = v
		}
		v.lastSeen = time.Now()
		rl.mu.Unlock()
		if !v.limiter.Allow() {
			httputil.WriteJSON(w, http.StatusTooManyRequests, map[string]any{
				"error": map[string]string{"code": "rate_limited", "message": "too many requests"},
			})
			return
		}
		next.ServeHTTP(w, r)
	})
}

func clientKey(r *http.Request) string {
	if id, _ := r.Context().Value(ctxKeyUserID).(string); id != "" {
		return "u:" + id
	}
	ip := r.Header.Get("X-Forwarded-For")
	if ip != "" {
		return "ip:" + ip
	}
	return "ip:" + r.RemoteAddr
}
