package gateway

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"testing"
	"time"
)

func makeHS256Token(t *testing.T, secret string, payload map[string]any) string {
	t.Helper()
	header := map[string]any{"alg": "HS256", "typ": "JWT"}
	hb, _ := json.Marshal(header)
	pb, _ := json.Marshal(payload)
	h := base64.RawURLEncoding.EncodeToString(hb)
	p := base64.RawURLEncoding.EncodeToString(pb)
	input := h + "." + p

	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(input))
	sig := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	return input + "." + sig
}

func TestValidateHS256(t *testing.T) {
	now := time.Now().Unix()
	token := makeHS256Token(t, "k1", map[string]any{
		"sub": "u-1",
		"aud": []string{"internal"},
		"exp": now + 60,
	})
	auth := NewAuthenticator([]string{"k1"})
	c, err := auth.ValidateHS256(token)
	if err != nil {
		t.Fatalf("validate token: %v", err)
	}
	if c.Sub != "u-1" {
		t.Fatalf("unexpected subject: %s", c.Sub)
	}
}

func TestValidateHS256Expired(t *testing.T) {
	now := time.Now().Unix()
	token := makeHS256Token(t, "k1", map[string]any{
		"sub": "u-1",
		"exp": now - 1,
	})
	auth := NewAuthenticator([]string{"k1"})
	if _, err := auth.ValidateHS256(token); err == nil {
		t.Fatalf("expected expired token error")
	}
}
