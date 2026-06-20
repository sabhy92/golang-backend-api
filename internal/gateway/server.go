package gateway

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/pprof"
	"os"
	"os/signal"
	"sync/atomic"
	"syscall"

	"github.com/saurabhshinde/golang-backend-api/internal/config"
	"github.com/saurabhshinde/golang-backend-api/internal/observability"
)

type Server struct {
	cfg    config.Config
	logger *slog.Logger
	http   *http.Server
	ready  atomic.Bool
}

func NewServer(cfg config.Config, logger *slog.Logger) (*Server, error) {
	routes := make([]RouteRuntime, 0, len(cfg.Routes))
	for _, r := range cfg.Routes {
		rt, err := BuildRuntime(r)
		if err != nil {
			return nil, err
		}
		routes = append(routes, rt)
	}

	proxy := NewProxyHandler(routes)
	auth := NewAuthenticator(cfg.Auth.Secrets)
	limiter := NewRateLimiter()
	requestCounter := &atomic.Uint64{}
	table := NewRouteTable(cfg.Routes)

	mux := http.NewServeMux()
	s := &Server{
		cfg:    cfg,
		logger: logger,
		ready:  atomic.Bool{},
	}
	s.ready.Store(true)

	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	mux.HandleFunc("/readyz", func(w http.ResponseWriter, _ *http.Request) {
		if !s.ready.Load() {
			http.Error(w, "draining", http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ready"))
	})
	observability.Register(mux)
	if cfg.EnablePprof {
		registerPprof(mux)
	}

	handler := Chain(
		proxy,
		observability.TracingMiddleware(observability.NewNoopTracer()),
		func(next http.Handler) http.Handler { return observability.MetricsMiddleware(next) },
		TimeoutMiddleware(cfg.WriteTimeout()),
		limiter.Middleware(proxy.RouteLookup),
		auth.Middleware(proxy.RouteLookup),
		RouteContextMiddleware(table),
		LoggingMiddleware(logger),
		RecoveryMiddleware(logger),
		RequestIDMiddleware(requestCounter),
	)

	mux.Handle("/", handler)

	httpServer := &http.Server{
		Addr:           cfg.Server.ListenAddr,
		Handler:        mux,
		ReadTimeout:    cfg.ReadTimeout(),
		WriteTimeout:   cfg.WriteTimeout(),
		IdleTimeout:    cfg.IdleTimeout(),
		MaxHeaderBytes: cfg.MaxHeaderBytes,
	}
	s.http = httpServer
	return s, nil
}

func (s *Server) Run(ctx context.Context) error {
	errCh := make(chan error, 1)
	go func() {
		s.logger.Info("gateway starting", "addr", s.cfg.Server.ListenAddr)
		if err := s.http.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGTERM, syscall.SIGINT)
	defer signal.Stop(sigCh)

	select {
	case <-ctx.Done():
		return s.Shutdown(context.Background())
	case sig := <-sigCh:
		s.logger.Info("received signal", "signal", sig.String())
		return s.Shutdown(context.Background())
	case err := <-errCh:
		return err
	}
}

func (s *Server) Shutdown(ctx context.Context) error {
	s.ready.Store(false)
	shutdownCtx, cancel := context.WithTimeout(ctx, s.cfg.ShutdownTimeout())
	defer cancel()
	return s.http.Shutdown(shutdownCtx)
}

func registerPprof(mux *http.ServeMux) {
	mux.HandleFunc("/debug/pprof/", pprof.Index)
	mux.HandleFunc("/debug/pprof/cmdline", pprof.Cmdline)
	mux.HandleFunc("/debug/pprof/profile", pprof.Profile)
	mux.HandleFunc("/debug/pprof/symbol", pprof.Symbol)
	mux.HandleFunc("/debug/pprof/trace", pprof.Trace)
}
