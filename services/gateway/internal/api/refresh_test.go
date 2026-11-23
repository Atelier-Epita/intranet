package api_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"strings"
	"testing"

	"github.com/Atelier-Epita/intranet/services/gateway/internal/api"
	"github.com/Atelier-Epita/intranet/services/gateway/internal/kv"
	"github.com/Atelier-Epita/intranet/services/gateway/internal/session"
)

// refreshLock is the Valkey key of the token refresh lock of a session.
func refreshLock(sessionID string) string {
	h := sha256.Sum256([]byte(sessionID))
	return kv.Prefix + "lock:refresh:" + hex.EncodeToString(h[:])
}

func TestTokenRefreshKeepsSession(t *testing.T) {
	e := newEnv(t, nil)
	e.idp.ExpiresIn = 10
	e.oidcLogin("/v1/auth/login")

	// Another replica holds the refresh lock: the session is used as is.
	if err := e.valkey.Set(refreshLock(e.cookie), "1"); err != nil {
		t.Fatal(err)
	}
	e.idp.FailRefresh = true
	if w := e.do(http.MethodGet, "/v1/members", "", nil); w.Code != http.StatusOK || e.cookie == "" {
		t.Fatalf("locked refresh: %d", w.Code)
	}
	e.valkey.Del(refreshLock(e.cookie))

	// A transient identity provider failure keeps the session too.
	e.idp.Close()
	if w := e.do(http.MethodGet, "/v1/members", "", nil); w.Code != http.StatusOK || e.cookie == "" {
		t.Fatalf("idp down: %d", w.Code)
	}

	// Logout still succeeds when revocation fails.
	w := e.do(http.MethodPost, "/v1/auth/logout", "", nil)
	if out := decode[api.LogoutResult](t, w); w.Code != http.StatusOK || !strings.HasPrefix(out.EndSessionURL, e.idp.URL+"/logout?") {
		t.Fatalf("logout: %d %+v", w.Code, out)
	}
}

func TestMeDefaultLocale(t *testing.T) {
	e := newEnv(t, nil)
	s := &session.Session{UserID: "u2", Method: session.MethodDev}
	if err := e.gw.Sessions.Create(context.Background(), s); err != nil {
		t.Fatal(err)
	}
	e.cookie = s.ID
	if me := decode[api.Me](t, e.do(http.MethodGet, "/v1/auth/me", "", nil)); me.ID != "u2" || me.Locale != "fr" {
		t.Fatalf("me: %+v", me)
	}
}
