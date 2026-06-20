package gateway

import (
	"net/http/httptest"
	"testing"

	"github.com/saurabhshinde/golang-backend-api/internal/config"
)

func TestRouteTableMatchLongestPrefix(t *testing.T) {
	table := NewRouteTable([]config.Route{
		{ID: "v1", PathPrefix: "/api/", Methods: []string{"GET"}},
		{ID: "v1-users", PathPrefix: "/api/users/", Methods: []string{"GET"}},
	})
	req := httptest.NewRequest("GET", "http://localhost/api/users/42", nil)
	route, ok := table.Match(req)
	if !ok {
		t.Fatalf("expected route")
	}
	if route.ID != "v1-users" {
		t.Fatalf("expected v1-users, got %s", route.ID)
	}
}

func BenchmarkRouteMatch(b *testing.B) {
	routes := make([]config.Route, 0, 1000)
	for i := 0; i < 1000; i++ {
		routes = append(routes, config.Route{
			ID:         "route",
			PathPrefix: "/svc/" + string(rune('a'+(i%26))) + "/",
			Methods:    []string{"GET"},
		})
	}
	table := NewRouteTable(routes)
	req := httptest.NewRequest("GET", "http://localhost/svc/z/resource", nil)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = table.Match(req)
	}
}
