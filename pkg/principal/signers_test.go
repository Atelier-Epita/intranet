package principal

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

// forge signs p with the key of s under any signer name ("" for none).
func forge(t *testing.T, s *Signer, kid string, p Principal) string {
	t.Helper()
	now := time.Now()
	tok := jwt.NewWithClaims(jwt.SigningMethodEdDSA, claims{
		Principal: p, Issuer: issuer, Audience: jwt.ClaimStrings{audience},
		IssuedAt: jwt.NewNumericDate(now), ExpiresAt: jwt.NewNumericDate(now.Add(time.Minute)),
	})
	if kid != "" {
		tok.Header[keyHeader] = kid
	}
	out, err := tok.SignedString(s.key)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// TestServiceKeys: the key of a service proves this service only, never a user nor another service.
func TestServiceKeys(t *testing.T) {
	gw, _ := newPair(t)
	search, _ := newPair(t)
	events, _ := newPair(t)
	v, err := NewVerifier(gw.PublicKey(), "search="+search.PublicKey(), " events = "+events.PublicKey())
	if err != nil {
		t.Fatal(err)
	}
	user := Principal{ID: "u1", Kind: KindUser}
	svc := Principal{ID: "search", Kind: KindService}
	for name, c := range map[string]struct {
		signer *Signer
		kid    string
		p      Principal
		ok     bool
	}{
		"gateway user":               {gw, Gateway, user, true},
		"gateway user, older token":  {gw, "", user, true},
		"gateway itself":             {gw, Gateway, Principal{ID: Gateway, Kind: KindService}, true},
		"service":                    {search, "search", svc, true},
		"delegated":                  {events, "events", Delegated("events", "u1", "r"), true},
		"user by a service":          {search, "search", user, false},
		"user, service as gateway":   {search, Gateway, user, false},
		"user, service without name": {search, "", user, false},
		"api key by a service":       {search, "search", Principal{ID: "k", Kind: KindAPIKey, OwnerKind: OwnerUser, OwnerID: "u1"}, false},
		"anonymous by a service":     {search, "search", Anonymous("::1", "r"), false},
		"other service":              {search, "search", Principal{ID: "notifications", Kind: KindService}, false},
		"other service name":         {search, "events", Principal{ID: "events", Kind: KindService}, false},
		"unknown service":            {search, "nope", Principal{ID: "nope", Kind: KindService}, false},
		"gateway as a service":       {gw, Gateway, svc, false},
		"service with admin mode":    {search, "search", Principal{ID: "search", Kind: KindService, AdminMode: true}, false},
		"service stepped up":         {search, "search", Principal{ID: "search", Kind: KindService, ACR: "passkey", AuthTime: time.Now()}, false},
		"service with an owner":      {search, "search", Principal{ID: "search", Kind: KindService, OwnerKind: OwnerUser, OwnerID: "u1"}, false},
		"delegated, not allowed":     {search, "search", Delegated("search", "u1", "r"), false},
		"delegated for another":      {search, "search", Delegated("events", "u1", "r"), false},
		"delegated without user":     {events, "events", Delegated("events", "", "r"), false},
		"delegated with admin mode":  {events, "events", Principal{ID: "u1", Kind: KindDelegated, Delegate: "events", AdminMode: true}, false},
	} {
		if p, err := v.Verify(forge(t, c.signer, c.kid, c.p)); (err == nil) != c.ok {
			t.Errorf("%s: %+v %v", name, p, err)
		}
	}
	// Sign names the signer by itself.
	for s, p := range map[*Signer]Principal{gw: user, search: svc, events: Delegated("events", "u1", "")} {
		tok, err := s.Sign(p)
		if err != nil {
			t.Fatal(err)
		}
		if out, err := v.Verify(tok); err != nil || out.ID != p.ID {
			t.Errorf("%+v: %+v %v", p, out, err)
		}
	}
	if v.CheckSigner("search", search) != nil || v.CheckSigner("search", events) == nil || v.CheckSigner("nope", search) == nil {
		t.Error("CheckSigner")
	}
}

// TestSharedKey: without service keys (development) one key signs everything, under the same claim rules.
func TestSharedKey(t *testing.T) {
	s, v := newPair(t)
	if _, err := v.Verify(forge(t, s, "search", Principal{ID: "search", Kind: KindService})); err != nil {
		t.Error(err)
	}
	if _, err := v.Verify(forge(t, s, "search", Principal{ID: "u1", Kind: KindUser})); err == nil {
		t.Error("a service asserted a user")
	}
	if err := v.CheckSigner("search", s); err != nil {
		t.Error(err)
	}
}

func TestNewVerifierErrors(t *testing.T) {
	gw, _ := newPair(t)
	a, _ := newPair(t)
	for name, keys := range map[string][]string{
		"shared with the gateway": {"a=" + gw.PublicKey()},
		"shared by two services":  {"a=" + a.PublicKey(), "b=" + a.PublicKey()},
		"twice the same name":     {"a=" + a.PublicKey(), "a=" + a.PublicKey()},
		"gateway name":            {"gateway=" + a.PublicKey()},
		"no name":                 {"=" + a.PublicKey()},
		"no key":                  {"a"},
	} {
		if _, err := NewVerifier(gw.PublicKey(), keys...); err == nil {
			t.Errorf("%s accepted", name)
		}
	}
}

// TestMiddlewareRejectsDelegated: only the authz lookups know what a delegated principal may do.
func TestMiddlewareRejectsDelegated(t *testing.T) {
	s, v := newPair(t)
	e := gin.New()
	e.Use(Middleware(v))
	e.GET("/", func(c *gin.Context) { c.Status(http.StatusOK) })
	for p, want := range map[Principal]int{
		Delegated("events", "u1", ""):     http.StatusUnauthorized,
		{ID: "events", Kind: KindService}: http.StatusOK,
	} {
		tok, _ := s.Sign(p)
		w, r := httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/", nil)
		r.Header.Set(Header, tok)
		e.ServeHTTP(w, r)
		if w.Code != want {
			t.Errorf("%+v: %d", p, w.Code)
		}
	}
}
