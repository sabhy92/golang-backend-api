package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"
)

type Config struct {
	Server            ServerConfig `json:"server"`
	Auth              AuthConfig   `json:"auth"`
	Routes            []Route      `json:"routes"`
	EnablePprof       bool         `json:"enable_pprof"`
	MaxHeaderBytes    int          `json:"max_header_bytes"`
	ShutdownProbePath string       `json:"shutdown_probe_path"`
}

type ServerConfig struct {
	ListenAddr        string `json:"listen_addr"`
	ReadTimeoutMs     int    `json:"read_timeout_ms"`
	WriteTimeoutMs    int    `json:"write_timeout_ms"`
	IdleTimeoutMs     int    `json:"idle_timeout_ms"`
	ShutdownTimeoutMs int    `json:"shutdown_timeout_ms"`
}

type AuthConfig struct {
	Enabled bool     `json:"enabled"`
	Secrets []string `json:"secrets"`
}

type Route struct {
	ID               string               `json:"id"`
	PathPrefix       string               `json:"path_prefix"`
	Upstream         string               `json:"upstream"`
	Methods          []string             `json:"methods"`
	RateLimitRPS     float64              `json:"rate_limit_rps"`
	RateLimitBurst   int                  `json:"rate_limit_burst"`
	TimeoutMs        int                  `json:"timeout_ms"`
	Retries          int                  `json:"retries"`
	RequireAuth      bool                 `json:"require_auth"`
	CircuitBreaker   CircuitBreakerConfig `json:"circuit_breaker"`
	AllowedAudiences []string             `json:"allowed_audiences"`
}

type CircuitBreakerConfig struct {
	FailureThreshold int `json:"failure_threshold"`
	OpenForMs        int `json:"open_for_ms"`
	HalfOpenRequests int `json:"half_open_requests"`
}

func Load(path string) (Config, error) {
	if path == "" {
		return Config{}, errors.New("config path is required")
	}

	b, err := os.ReadFile(path)
	if err != nil {
		return Config{}, fmt.Errorf("read config: %w", err)
	}

	var cfg Config
	if err := json.Unmarshal(b, &cfg); err != nil {
		return Config{}, fmt.Errorf("decode config: %w", err)
	}
	setDefaults(&cfg)
	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func setDefaults(cfg *Config) {
	if cfg.Server.ListenAddr == "" {
		cfg.Server.ListenAddr = ":8080"
	}
	if cfg.Server.ReadTimeoutMs <= 0 {
		cfg.Server.ReadTimeoutMs = 5000
	}
	if cfg.Server.WriteTimeoutMs <= 0 {
		cfg.Server.WriteTimeoutMs = 10000
	}
	if cfg.Server.IdleTimeoutMs <= 0 {
		cfg.Server.IdleTimeoutMs = 30000
	}
	if cfg.Server.ShutdownTimeoutMs <= 0 {
		cfg.Server.ShutdownTimeoutMs = 10000
	}
	if cfg.MaxHeaderBytes <= 0 {
		cfg.MaxHeaderBytes = 1 << 20
	}
	if cfg.ShutdownProbePath == "" {
		cfg.ShutdownProbePath = "/readyz"
	}
}

func (c Config) Validate() error {
	if len(c.Routes) == 0 {
		return errors.New("at least one route is required")
	}
	if c.Auth.Enabled && len(c.Auth.Secrets) == 0 {
		return errors.New("auth enabled but no auth secrets configured")
	}

	seen := map[string]struct{}{}
	for _, r := range c.Routes {
		if r.ID == "" {
			return errors.New("route id is required")
		}
		if _, ok := seen[r.ID]; ok {
			return fmt.Errorf("duplicate route id: %s", r.ID)
		}
		seen[r.ID] = struct{}{}

		if !strings.HasPrefix(r.PathPrefix, "/") {
			return fmt.Errorf("route %s path_prefix must start with /", r.ID)
		}
		if r.Upstream == "" {
			return fmt.Errorf("route %s upstream is required", r.ID)
		}
		if len(r.Methods) == 0 {
			return fmt.Errorf("route %s requires at least one method", r.ID)
		}
		if r.TimeoutMs <= 0 {
			return fmt.Errorf("route %s timeout_ms must be > 0", r.ID)
		}
		if r.CircuitBreaker.FailureThreshold <= 0 {
			return fmt.Errorf("route %s circuit breaker failure_threshold must be > 0", r.ID)
		}
		if r.CircuitBreaker.OpenForMs <= 0 {
			return fmt.Errorf("route %s circuit breaker open_for_ms must be > 0", r.ID)
		}
		if r.CircuitBreaker.HalfOpenRequests <= 0 {
			return fmt.Errorf("route %s circuit breaker half_open_requests must be > 0", r.ID)
		}
	}
	return nil
}

func (c Config) ReadTimeout() time.Duration {
	return time.Duration(c.Server.ReadTimeoutMs) * time.Millisecond
}

func (c Config) WriteTimeout() time.Duration {
	return time.Duration(c.Server.WriteTimeoutMs) * time.Millisecond
}

func (c Config) IdleTimeout() time.Duration {
	return time.Duration(c.Server.IdleTimeoutMs) * time.Millisecond
}

func (c Config) ShutdownTimeout() time.Duration {
	return time.Duration(c.Server.ShutdownTimeoutMs) * time.Millisecond
}
