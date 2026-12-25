package provision

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"google.golang.org/api/option"
)

type transport func(*http.Request) (*http.Response, error)

func (f transport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// TestErrorsHaveNoAddress: provider errors are logged, so they must not quote the member's address.
func TestErrorsHaveNoAddress(t *testing.T) {
	const email = "jeanne.dupont@test.example"
	ctx, down := context.Background(), errors.New("connection reset")
	fail := transport(func(r *http.Request) (*http.Response, error) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/token"):
			return &http.Response{StatusCode: http.StatusOK, Header: http.Header{}, Request: r,
				Body: io.NopCloser(strings.NewReader(`{"access_token":"t","expires_in":60}`))}, nil
		case r.Method == http.MethodPost:
			return &http.Response{StatusCode: http.StatusConflict, Header: http.Header{}, Request: r, Body: http.NoBody}, nil
		}
		return nil, down
	})
	k := NewKeycloak("http://keycloak.test", "atelier", "id", "secret", "google")
	k.hc.Transport = fail
	g, err := NewGoogleWithOptions(ctx, option.WithEndpoint("http://google.test/"), option.WithHTTPClient(&http.Client{Transport: fail}))
	if err != nil {
		t.Fatal(err)
	}
	quoting := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		_, _ = io.WriteString(w, `{"error":{"code":403,"message":"Not authorized: `+email+`"}}`)
	}))
	t.Cleanup(quoting.Close)
	refused, err := NewGoogleWithOptions(ctx, option.WithEndpoint(quoting.URL+"/"), option.WithHTTPClient(quoting.Client()))
	if err != nil {
		t.Fatal(err)
	}

	u := NewUser{Email: email}
	_, kcErr := k.CreateUser(ctx, u)
	_, getErr := g.Exists(ctx, email)
	_, insertErr := g.CreateUser(ctx, u)
	_, refusedErr := refused.Exists(ctx, email)
	for name, err := range map[string]error{"keycloak": kcErr, "google get": getErr, "google insert": insertErr,
		"google suspend": g.SetSuspended(ctx, email, true), "google refusal": refusedErr} {
		if err == nil {
			t.Errorf("%s: no error", name)
			continue
		}
		if strings.Contains(err.Error(), "jeanne") {
			t.Errorf("%s: %v", name, err)
		}
		if name != "google refusal" && !errors.Is(err, down) {
			t.Errorf("%s: cause lost: %v", name, err)
		}
	}
}
