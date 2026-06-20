package gateway

import (
	"net/http"
	"slices"
	"strings"
	"sync/atomic"

	"github.com/saurabhshinde/golang-backend-api/internal/config"
)

type RouteTable struct {
	snapshot atomic.Pointer[routeSnapshot]
}

type routeSnapshot struct {
	routes []config.Route
}

func NewRouteTable(routes []config.Route) *RouteTable {
	t := &RouteTable{}
	t.Update(routes)
	return t
}

func (t *RouteTable) Update(routes []config.Route) {
	copyRoutes := append([]config.Route(nil), routes...)
	slices.SortFunc(copyRoutes, func(a, b config.Route) int {
		switch {
		case len(a.PathPrefix) > len(b.PathPrefix):
			return -1
		case len(a.PathPrefix) < len(b.PathPrefix):
			return 1
		default:
			return strings.Compare(a.ID, b.ID)
		}
	})
	t.snapshot.Store(&routeSnapshot{routes: copyRoutes})
}

func (t *RouteTable) Match(r *http.Request) (config.Route, bool) {
	s := t.snapshot.Load()
	if s == nil {
		return config.Route{}, false
	}

	method := strings.ToUpper(r.Method)
	for _, route := range s.routes {
		if !strings.HasPrefix(r.URL.Path, route.PathPrefix) {
			continue
		}
		if !containsMethod(route.Methods, method) {
			continue
		}
		return route, true
	}
	return config.Route{}, false
}

func containsMethod(allowed []string, method string) bool {
	for _, m := range allowed {
		if strings.EqualFold(m, method) {
			return true
		}
	}
	return false
}
