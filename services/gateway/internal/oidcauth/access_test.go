package oidcauth_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/services/gateway/internal/config"
	"github.com/Atelier-Epita/intranet/services/gateway/internal/oidcauth"
)

func TestVerifyAccess(t *testing.T) {
	ctx := context.Background()
	p, f := setup(t)
	auds := []string{"https://mcp.example.org/mcp"}
	a, err := p.VerifyAccess(ctx, f.AccessToken(auds[0], time.Hour), auds)
	if err != nil || a.Subject != f.Subject || a.Expiry.Before(time.Now()) {
		t.Fatalf("access = %+v, err = %v", a, err)
	}
	for name, tok := range map[string]string{
		"other audience": f.AccessToken("intranet", time.Hour),
		"expired":        f.AccessToken(auds[0], -time.Minute),
		"garbage":        "a.b.c",
	} {
		if _, err := p.VerifyAccess(ctx, tok, auds); !errors.Is(err, oidcauth.ErrInvalidAccessToken) {
			t.Errorf("%s: err = %v", name, err)
		}
	}
}

func TestVerifyAccessDiscoveryFailure(t *testing.T) {
	down := httptest.NewServer(http.NotFoundHandler())
	down.Close()
	p := oidcauth.New(config.OIDC{IssuerURL: down.URL}, nil)
	if _, err := p.VerifyAccess(context.Background(), "a.b.c", nil); err == nil || errors.Is(err, oidcauth.ErrInvalidAccessToken) {
		t.Fatalf("err = %v", err)
	}
}
