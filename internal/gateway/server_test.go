package gateway

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/saurabhshinde/golang-backend-api/internal/config"
)

func testConfig(upstream string) config.Config {
	return config.Config{
		Server: config.ServerConfig{
			ListenAddr:        ":0",
			ReadTimeoutMs:     1000,
			WriteTimeoutMs:    1000,
			IdleTimeoutMs:     1000,
			ShutdownTimeoutMs: 2000,
		},
		Auth: config.AuthConfig{
			Enabled: false,
		},
		Routes: []config.Route{
			{
				ID:             "api",
				PathPrefix:     "/api/",
				Upstream:       upstream,
				Methods:        []string{"GET"},
				RateLimitRPS:   100,
				RateLimitBurst: 100,
				TimeoutMs:      500,
				Retries:        0,
				CircuitBreaker: config.CircuitBreakerConfig{
					FailureThreshold: 2,
					OpenForMs:        200,
					HalfOpenRequests: 1,
				},
			},
		},
	}
}

func TestServerBuilds(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	}))
	defer upstream.Close()

	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	_, err := NewServer(testConfig(upstream.URL), logger)
	if err != nil {
		t.Fatalf("new server: %v", err)
	}
}

func TestCircuitBreakerTransitions(t *testing.T) {
	cb := NewCircuitBreaker(CircuitBreakerRuntime{
		FailureThreshold: 1,
		OpenFor:          10 * time.Millisecond,
		HalfOpenRequests: 1,
	})
	now := time.Now()
	if err := cb.Allow(now); err != nil {
		t.Fatalf("allow closed: %v", err)
	}
	cb.OnFailure(now)
	if err := cb.Allow(now.Add(1 * time.Millisecond)); err == nil {
		t.Fatalf("expected open state reject")
	}
	if err := cb.Allow(now.Add(11 * time.Millisecond)); err != nil {
		t.Fatalf("expected half-open allow: %v", err)
	}
	cb.OnSuccess()
	if err := cb.Allow(now.Add(12 * time.Millisecond)); err != nil {
		t.Fatalf("expected closed allow: %v", err)
	}
}

func TestTokenBucket(t *testing.T) {
	tb := newTokenBucket(2, 2)
	now := time.Now()
	if !tb.allow(now) || !tb.allow(now) {
		t.Fatalf("expected first two requests allowed")
	}
	if tb.allow(now) {
		t.Fatalf("expected burst exhausted")
	}
	if !tb.allow(now.Add(600 * time.Millisecond)) {
		t.Fatalf("expected refill")
	}
}

func TestGracefulShutdownContext(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(10 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
	}))
	defer upstream.Close()

	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	srv, err := NewServer(testConfig(upstream.URL), logger)
	if err != nil {
		t.Fatalf("new server: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := srv.Run(ctx); err != nil {
		t.Fatalf("run with cancelled context: %v", err)
	}
}
