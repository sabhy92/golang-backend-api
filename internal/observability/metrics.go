package observability

import (
	"expvar"
	"net/http"
	"sync/atomic"
	"time"
)

var (
	requestsTotal     = expvar.NewInt("gateway_requests_total")
	requests5xx       = expvar.NewInt("gateway_requests_5xx_total")
	inFlight          = expvar.NewInt("gateway_inflight_requests")
	totalLatencyNanos atomic.Int64
)

func MetricsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		requestsTotal.Add(1)
		inFlight.Add(1)
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		inFlight.Add(-1)
		totalLatencyNanos.Add(time.Since(start).Nanoseconds())
		if rec.status >= 500 {
			requests5xx.Add(1)
		}
	})
}

func Register(mux *http.ServeMux) {
	mux.Handle("/metrics", expvar.Handler())
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (s *statusRecorder) WriteHeader(code int) {
	s.status = code
	s.ResponseWriter.WriteHeader(code)
}
