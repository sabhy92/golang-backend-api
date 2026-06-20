package gateway

import (
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestForwardWithRetryWritesSingleFinalResponse(t *testing.T) {
	route := RouteRuntime{
		ID:         "route-1",
		PathPrefix: "/api/",
		Methods:    map[string]struct{}{http.MethodGet: {}},
		Timeout:    2 * time.Second,
		Retries:    1,
		Circuit: CircuitBreakerRuntime{
			FailureThreshold: 5,
			OpenFor:          2 * time.Second,
			HalfOpenRequests: 1,
		},
	}

	var calls atomic.Int32
	h := NewProxyHandler([]RouteRuntime{route})
	h.forward = func(w http.ResponseWriter, _ *http.Request, _ RouteRuntime) error {
		callNum := calls.Add(1)
		if callNum == 1 {
			http.Error(w, "temporary failure", http.StatusServiceUnavailable)
			return errUpstreamFailure
		}
		w.Header().Set("X-Upstream", "ok")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("success"))
		return nil
	}

	req := httptest.NewRequest(http.MethodGet, "http://gateway.local/api/test", nil)
	rec := httptest.NewRecorder()

	if err := h.forwardWithRetry(rec, req, route); err != nil {
		t.Fatalf("forwardWithRetry returned error: %v", err)
	}
	if got := calls.Load(); got != 2 {
		t.Fatalf("expected 2 attempts, got %d", got)
	}
	if rec.Code != http.StatusOK {
		t.Fatalf("expected final status 200, got %d", rec.Code)
	}
	if body := rec.Body.String(); body != "success" {
		t.Fatalf("expected final body success, got %q", body)
	}
	if header := rec.Header().Get("X-Upstream"); header != "ok" {
		t.Fatalf("expected propagated header, got %q", header)
	}
}

var errUpstreamFailure = &temporaryError{}

type temporaryError struct{}

func (temporaryError) Error() string {
	return "temporary upstream failure"
}

