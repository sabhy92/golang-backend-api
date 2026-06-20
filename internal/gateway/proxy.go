package gateway

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"net/http/httputil"
	"net/http/httptest"
	"sync"
	"time"
)

type ProxyHandler struct {
	lookup   map[string]RouteRuntime
	breakers map[string]*CircuitBreaker
	client   *http.Client
	forward  func(http.ResponseWriter, *http.Request, RouteRuntime) error
	mu       sync.RWMutex
	now      func() time.Time
}

func NewProxyHandler(routes []RouteRuntime) *ProxyHandler {
	lookup := make(map[string]RouteRuntime, len(routes))
	breakers := make(map[string]*CircuitBreaker, len(routes))
	for _, route := range routes {
		lookup[route.ID] = route
		breakers[route.ID] = NewCircuitBreaker(route.Circuit)
	}

	h := &ProxyHandler{
		lookup:   lookup,
		breakers: breakers,
		client: &http.Client{
			Timeout: 0, // Per-route timeouts are applied via context deadlines.
		},
		now: time.Now,
	}
	h.forward = h.forwardOnce
	return h
}

func (h *ProxyHandler) RouteLookup(routeID string) (RouteRuntime, bool) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	r, ok := h.lookup[routeID]
	return r, ok
}

func (h *ProxyHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	routeID := RouteIDFromContext(r.Context())
	route, ok := h.RouteLookup(routeID)
	if !ok {
		http.Error(w, "route runtime not found", http.StatusInternalServerError)
		return
	}
	if err := h.breakers[route.ID].Allow(h.now()); err != nil {
		http.Error(w, "upstream unavailable", http.StatusServiceUnavailable)
		return
	}

	if err := h.forwardWithRetry(w, r, route); err != nil {
		h.breakers[route.ID].OnFailure(h.now())
		http.Error(w, "upstream request failed", http.StatusBadGateway)
		return
	}
	h.breakers[route.ID].OnSuccess()
}

func (h *ProxyHandler) forwardWithRetry(w http.ResponseWriter, r *http.Request, route RouteRuntime) error {
	maxAttempts := route.Retries + 1
	if maxAttempts <= 1 {
		maxAttempts = 1
	}

	retryable := IsRetryableMethod(r.Method) || r.Header.Get("X-Retryable") == "true"
	var body []byte
	var err error
	if r.Body != nil {
		body, err = io.ReadAll(r.Body)
		if err != nil {
			return err
		}
	}

	for attempt := 1; attempt <= maxAttempts; attempt++ {
		req, err := cloneRequest(r, body)
		if err != nil {
			return err
		}
		ctx, cancel := context.WithTimeout(req.Context(), route.Timeout)
		req = req.WithContext(ctx)

		attemptRecorder := httptest.NewRecorder()
		err = h.forward(attemptRecorder, req, route)
		cancel()
		if err == nil {
			commitRecordedResponse(w, attemptRecorder)
			return nil
		}
		if !retryable || attempt == maxAttempts {
			return err
		}
		sleepWithJitter(attempt)
	}
	return errors.New("exhausted retry loop")
}

func (h *ProxyHandler) forwardOnce(w http.ResponseWriter, r *http.Request, route RouteRuntime) error {
	proxy := httputil.NewSingleHostReverseProxy(route.Upstream)
	proxy.Transport = h.client.Transport
	proxy.ErrorHandler = func(w http.ResponseWriter, _ *http.Request, err error) {
		http.Error(w, fmt.Sprintf("proxy error: %v", err), http.StatusBadGateway)
	}
	proxy.Rewrite = func(pr *httputil.ProxyRequest) {
		pr.SetURL(route.Upstream)
		pr.Out.URL.Path = singleJoiningSlash(route.Upstream.Path, r.URL.Path)
		pr.Out.URL.RawQuery = r.URL.RawQuery
		pr.Out.Header.Del("Connection")
		pr.Out.Header.Del("Proxy-Connection")
		pr.Out.Header.Del("Keep-Alive")
		pr.Out.Header.Del("TE")
		pr.Out.Header.Del("Trailer")
		pr.Out.Header.Del("Transfer-Encoding")
		pr.Out.Header.Del("Upgrade")
		pr.Out.Header.Set("X-Forwarded-Host", r.Host)
		pr.Out.Header.Set("X-Request-ID", RequestIDFromContext(r.Context()))
	}

	rec := newErrorRecorder(w)
	proxy.ServeHTTP(rec, r)
	if rec.status >= 500 {
		return fmt.Errorf("upstream returned status %d", rec.status)
	}
	return nil
}

type errorRecorder struct {
	http.ResponseWriter
	status int
}

func newErrorRecorder(w http.ResponseWriter) *errorRecorder {
	return &errorRecorder{ResponseWriter: w, status: http.StatusOK}
}

func (r *errorRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

func commitRecordedResponse(dst http.ResponseWriter, rec *httptest.ResponseRecorder) {
	result := rec.Result()
	defer result.Body.Close()

	for k, vals := range result.Header {
		for _, v := range vals {
			dst.Header().Add(k, v)
		}
	}
	dst.WriteHeader(result.StatusCode)
	_, _ = io.Copy(dst, result.Body)
}

func cloneRequest(src *http.Request, body []byte) (*http.Request, error) {
	req, err := http.NewRequestWithContext(src.Context(), src.Method, src.URL.String(), io.NopCloser(bytes.NewReader(body)))
	if err != nil {
		return nil, err
	}
	req.Header = src.Header.Clone()
	req.Host = src.Host
	req.RemoteAddr = src.RemoteAddr
	return req, nil
}

func sleepWithJitter(attempt int) {
	base := time.Duration(attempt*50) * time.Millisecond
	jitter := time.Duration(rand.Intn(25)) * time.Millisecond
	time.Sleep(base + jitter)
}

func singleJoiningSlash(a, b string) string {
	aslash := len(a) > 0 && a[len(a)-1] == '/'
	bslash := len(b) > 0 && b[0] == '/'
	switch {
	case aslash && bslash:
		return a + b[1:]
	case !aslash && !bslash:
		return a + "/" + b
	}
	return a + b
}
