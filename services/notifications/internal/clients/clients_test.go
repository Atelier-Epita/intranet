package clients

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/principal"
)

func signer(t *testing.T) *principal.Signer {
	t.Helper()
	seed := make([]byte, ed25519.SeedSize)
	_, _ = rand.Read(seed)
	s, err := principal.NewSigner(base64.StdEncoding.EncodeToString(seed))
	if err != nil {
		t.Fatal(err)
	}
	return s
}

type badSigner struct{}

func (badSigner) Sign(principal.Principal) (string, error) { return "", errors.New("no key") }

func TestMembers(t *testing.T) {
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if r.Header.Get(principal.Header) == "" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		switch {
		case r.URL.Path == "/v1/members/u1":
			_, _ = w.Write([]byte(`{"id":"u1","workspace_email":"u1@x.test","locale":"en","extra":1}`))
		case r.URL.Path == "/v1/members/broken":
			_, _ = w.Write([]byte(`{`))
		case r.URL.Path == "/v1/members/down":
			w.WriteHeader(http.StatusServiceUnavailable)
		case r.URL.Path == "/v1/members/teapot":
			w.WriteHeader(http.StatusTeapot)
		case r.URL.Path == "/v1/members/directory" && r.URL.Query().Get("cursor") == "":
			_, _ = w.Write([]byte(`{"items":[{"id":"a"},{"id":"b"}],"next_cursor":"c1"}`))
		case r.URL.Path == "/v1/members/directory":
			_, _ = w.Write([]byte(`{"items":[{"id":"c"}]}`))
		case r.URL.Path == "/v1/members/trainings/expiring" && r.URL.Query().Get("within") == "24h":
			_, _ = w.Write([]byte(`{"items":[{"id":"v1","member_id":"u1","training_name":"Laser","active":true,"expires_at":"2026-10-09T08:00:00Z"}]}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()
	m := &Members{BaseURL: srv.URL + "/", HTTP: srv.Client(), Signer: signer(t), TTL: time.Minute}
	ctx := context.Background()
	c, found, err := m.Contact(ctx, "u1")
	if err != nil || !found || c.Email != "u1@x.test" || !c.Reachable() {
		t.Fatalf("contact: %+v %v %v", c, found, err)
	}
	if _, _, _ = m.Contact(ctx, "u1"); calls != 1 {
		t.Fatal("contacts are cached")
	}
	m.Forget("u1")
	_, _, _ = m.Contact(ctx, "u1")
	if calls != 2 {
		t.Fatal("forget drops the cache")
	}
	if _, found, err := m.Contact(ctx, "nobody"); found || err != nil {
		t.Fatalf("unknown: %v %v", found, err)
	}
	for _, id := range []string{"broken", "down", "teapot"} {
		if _, _, err := m.Contact(ctx, id); err == nil {
			t.Errorf("%s: error expected", id)
		}
	}
	ids, err := m.ActiveIDs(ctx, 10)
	if err != nil || strings.Join(ids, ",") != "a,b,c" {
		t.Fatalf("active: %v %v", ids, err)
	}
	if ids, _ := m.ActiveIDs(ctx, 1); len(ids) != 1 {
		t.Fatal("max")
	}
	vs, err := m.ExpiringTrainings(ctx, 24*time.Hour, 10)
	if err != nil || len(vs) != 1 || vs[0].TrainingName != "Laser" {
		t.Fatalf("expiring: %+v %v", vs, err)
	}
	m.Signer = badSigner{}
	m.TTL = 0
	if _, _, err := m.Contact(ctx, "u1"); err == nil {
		t.Fatal("signer error")
	}
	m.Signer, m.BaseURL = signer(t), "http://127.0.0.1:1"
	if _, err := m.ActiveIDs(ctx, 1); err == nil {
		t.Fatal("network error")
	}
	if _, err := m.ExpiringTrainings(ctx, time.Hour, 1); err == nil {
		t.Fatal("network error")
	}
}

type fakeLookup struct{ kind principal.Kind }

func (f *fakeLookup) Subjects(ctx context.Context, perm string, _ arn.ARN, _ ...arn.ARN) (authzclient.Holders, error) {
	f.kind = principal.FromContext(ctx).Kind
	if principal.TokenFromContext(ctx) == "" || perm == "fail" {
		return authzclient.Holders{}, errors.New("down")
	}
	return authzclient.Holders{UserIDs: []string{"u1"}, DefaultRole: true}, nil
}

func TestHolders(t *testing.T) {
	f := &fakeLookup{}
	h := &Holders{Authz: f, Signer: signer(t)}
	users, err := h.Of(context.Background(), "inventory.issue.handle", arn.New("inventory", "paris", "issue", "*"))
	if err != nil || len(users) != 1 || f.kind != principal.KindService {
		t.Fatalf("holders: %v %v", users, err)
	}
	if _, err := h.Of(context.Background(), "fail", arn.ARN{}); err == nil {
		t.Fatal("error expected")
	}
	h.Signer = badSigner{}
	if _, err := h.Of(context.Background(), "x", arn.ARN{}); err == nil {
		t.Fatal("signer error expected")
	}
}
