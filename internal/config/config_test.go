package config

import "testing"

func TestValidateRejectsMissingRoutes(t *testing.T) {
	cfg := Config{}
	if err := cfg.Validate(); err == nil {
		t.Fatalf("expected validation error")
	}
}
