package gateway

import (
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/saurabhshinde/golang-backend-api/internal/config"
)

type RouteRuntime struct {
	ID               string
	PathPrefix       string
	Upstream         *url.URL
	Methods          map[string]struct{}
	RateLimitRPS     float64
	RateLimitBurst   int
	Timeout          time.Duration
	Retries          int
	RequireAuth      bool
	AllowedAudiences []string
	Circuit          CircuitBreakerRuntime
}

type CircuitBreakerRuntime struct {
	FailureThreshold int
	OpenFor          time.Duration
	HalfOpenRequests int
}

func BuildRuntime(route config.Route) (RouteRuntime, error) {
	u, err := url.Parse(route.Upstream)
	if err != nil {
		return RouteRuntime{}, err
	}
	methods := map[string]struct{}{}
	for _, m := range route.Methods {
		methods[strings.ToUpper(m)] = struct{}{}
	}
	return RouteRuntime{
		ID:               route.ID,
		PathPrefix:       route.PathPrefix,
		Upstream:         u,
		Methods:          methods,
		RateLimitRPS:     route.RateLimitRPS,
		RateLimitBurst:   route.RateLimitBurst,
		Timeout:          time.Duration(route.TimeoutMs) * time.Millisecond,
		Retries:          route.Retries,
		RequireAuth:      route.RequireAuth,
		AllowedAudiences: append([]string(nil), route.AllowedAudiences...),
		Circuit: CircuitBreakerRuntime{
			FailureThreshold: route.CircuitBreaker.FailureThreshold,
			OpenFor:          time.Duration(route.CircuitBreaker.OpenForMs) * time.Millisecond,
			HalfOpenRequests: route.CircuitBreaker.HalfOpenRequests,
		},
	}, nil
}

func IsRetryableMethod(method string) bool {
	switch strings.ToUpper(method) {
	case http.MethodGet, http.MethodHead, http.MethodOptions:
		return true
	default:
		return false
	}
}
