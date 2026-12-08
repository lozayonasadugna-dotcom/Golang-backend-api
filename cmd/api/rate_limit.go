package main

import (
	"fmt"
	"net"
	"net/http"
	"sync"
	"time"

	"golang.org/x/time/rate"
)

type rateLimitClient struct {
	limiter  *rate.Limiter
	lastSeen time.Time
}

type rateLimiter struct {
	mu      sync.Mutex
	clients map[string]*rateLimitClient
}

func newRateLimiter() *rateLimiter {
	limiter := &rateLimiter{clients: make(map[string]*rateLimitClient)}
	go limiter.cleanupOldClients()
	return limiter
}

func clientKey(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err == nil {
		return host
	}
	if r.RemoteAddr != "" {
		return r.RemoteAddr
	}
	return "unknown"
}

func (rl *rateLimiter) getClient(key string, limit rate.Limit, burst int) *rate.Limiter {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	client, ok := rl.clients[key]
	if !ok {
		limiter := rate.NewLimiter(limit, burst)
		rl.clients[key] = &rateLimitClient{limiter: limiter, lastSeen: time.Now()}
		return limiter
	}

	client.lastSeen = time.Now()
	return client.limiter
}

func (rl *rateLimiter) cleanupOldClients() {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()

	for now := range ticker.C {
		rl.mu.Lock()
		for key, client := range rl.clients {
			if now.Sub(client.lastSeen) > 30*time.Minute {
				delete(rl.clients, key)
			}
		}
		rl.mu.Unlock()
	}
}

func (app *application) rateLimit(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1/auth/login" {
			next.ServeHTTP(w, r)
			return
		}

		limiter := app.limiter.getClient(clientKey(r), rate.Limit(2), 4)
		if !limiter.Allow() {
			app.rateLimitExceeded(w, r, 1)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func (app *application) loginRateLimit(w http.ResponseWriter, r *http.Request) bool {
	key := "login:" + clientKey(r)
	limiter := app.limiter.getClient(key, rate.Every(12*time.Second), 5)
	if limiter.Allow() {
		return true
	}

	app.rateLimitExceeded(w, r, 12)
	return false
}

func (app *application) rateLimitExceeded(w http.ResponseWriter, r *http.Request, retryAfterSeconds int) {
	w.Header().Set("Retry-After", fmt.Sprintf("%d", retryAfterSeconds))
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusTooManyRequests, envelope{
		"error": map[string]any{
			"message":    "rate limit exceeded, please try again later",
			"request_id": requestIDFrom(r),
		},
	})
}
