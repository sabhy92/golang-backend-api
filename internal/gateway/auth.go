package gateway

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"
)

type Authenticator struct {
	secrets [][]byte
	now     func() time.Time
}

type claims struct {
	Sub string   `json:"sub"`
	Aud []string `json:"aud"`
	Exp int64    `json:"exp"`
	Iat int64    `json:"iat"`
	Nbf int64    `json:"nbf"`
}

func NewAuthenticator(secrets []string) *Authenticator {
	parsed := make([][]byte, 0, len(secrets))
	for _, s := range secrets {
		if s == "" {
			continue
		}
		parsed = append(parsed, []byte(s))
	}
	return &Authenticator{
		secrets: parsed,
		now:     time.Now,
	}
}

func (a *Authenticator) Middleware(routeConfigLookup func(routeID string) (RouteRuntime, bool)) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			routeID := RouteIDFromContext(r.Context())
			route, ok := routeConfigLookup(routeID)
			if !ok {
				http.Error(w, "route not configured", http.StatusInternalServerError)
				return
			}
			if !route.RequireAuth {
				next.ServeHTTP(w, r)
				return
			}

			token, err := bearer(r.Header.Get("Authorization"))
			if err != nil {
				http.Error(w, "missing bearer token", http.StatusUnauthorized)
				return
			}
			c, err := a.ValidateHS256(token)
			if err != nil {
				http.Error(w, "invalid token", http.StatusUnauthorized)
				return
			}
			if !audienceAllowed(route.AllowedAudiences, c.Aud) {
				http.Error(w, "forbidden", http.StatusForbidden)
				return
			}
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), ctxKey("subject"), c.Sub)))
		})
	}
}

func (a *Authenticator) ValidateHS256(token string) (claims, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return claims{}, errors.New("malformed jwt")
	}
	headerPart, payloadPart, signaturePart := parts[0], parts[1], parts[2]

	headerRaw, err := base64.RawURLEncoding.DecodeString(headerPart)
	if err != nil {
		return claims{}, err
	}
	var header map[string]any
	if err := json.Unmarshal(headerRaw, &header); err != nil {
		return claims{}, err
	}
	if alg, _ := header["alg"].(string); alg != "HS256" {
		return claims{}, errors.New("unsupported alg")
	}

	signingInput := headerPart + "." + payloadPart
	signature, err := base64.RawURLEncoding.DecodeString(signaturePart)
	if err != nil {
		return claims{}, err
	}
	if !a.verifyAnySecret(signingInput, signature) {
		return claims{}, errors.New("invalid signature")
	}

	payloadRaw, err := base64.RawURLEncoding.DecodeString(payloadPart)
	if err != nil {
		return claims{}, err
	}
	var c claims
	if err := json.Unmarshal(payloadRaw, &c); err != nil {
		return claims{}, err
	}

	now := a.now().Unix()
	if c.Exp != 0 && now >= c.Exp {
		return claims{}, errors.New("token expired")
	}
	if c.Nbf != 0 && now < c.Nbf {
		return claims{}, errors.New("token not yet valid")
	}
	return c, nil
}

func (a *Authenticator) verifyAnySecret(signingInput string, signature []byte) bool {
	for _, secret := range a.secrets {
		mac := hmac.New(sha256.New, secret)
		_, _ = mac.Write([]byte(signingInput))
		expected := mac.Sum(nil)
		if hmac.Equal(signature, expected) {
			return true
		}
	}
	return false
}

func bearer(v string) (string, error) {
	parts := strings.SplitN(v, " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || parts[1] == "" {
		return "", errors.New("missing bearer token")
	}
	return parts[1], nil
}

func audienceAllowed(required []string, got []string) bool {
	if len(required) == 0 {
		return true
	}
	gotSet := map[string]struct{}{}
	for _, a := range got {
		gotSet[a] = struct{}{}
	}
	for _, req := range required {
		if _, ok := gotSet[req]; ok {
			return true
		}
	}
	return false
}
