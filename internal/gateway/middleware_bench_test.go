package gateway

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"sync/atomic"
	"testing"
	"time"
)

func BenchmarkMiddlewareChain(b *testing.B) {
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelError}))
	counter := &atomic.Uint64{}
	final := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	h := Chain(
		final,
		TimeoutMiddleware(500*time.Millisecond),
		LoggingMiddleware(logger),
		RecoveryMiddleware(logger),
		RequestIDMiddleware(counter),
	)
	req := httptest.NewRequest(http.MethodGet, "http://localhost/api/test", nil)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		rr := httptest.NewRecorder()
		h.ServeHTTP(rr, req)
	}
}
