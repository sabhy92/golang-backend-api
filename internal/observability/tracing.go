package observability

import (
	"context"
	"net/http"
	"time"
)

type Tracer interface {
	Start(ctx context.Context, name string) (context.Context, Span)
}

type Span interface {
	End()
	SetAttribute(key, value string)
}

type noopTracer struct{}
type noopSpan struct{}

func NewNoopTracer() Tracer {
	return noopTracer{}
}

func (noopTracer) Start(ctx context.Context, _ string) (context.Context, Span) {
	return ctx, noopSpan{}
}

func (noopSpan) End()                     {}
func (noopSpan) SetAttribute(_, _ string) {}

func TracingMiddleware(tracer Tracer) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx, span := tracer.Start(r.Context(), "http.request")
			span.SetAttribute("http.method", r.Method)
			span.SetAttribute("http.path", r.URL.Path)
			defer span.End()

			start := time.Now()
			next.ServeHTTP(w, r.WithContext(ctx))
			_ = start
		})
	}
}
