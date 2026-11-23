package api_test

import (
	"net/http"
	"testing"
	"time"

	authzv1 "github.com/Atelier-Epita/intranet/pkg/gen/authz/v1"
	"github.com/Atelier-Epita/intranet/pkg/problem"
)

func TestAPIKeyRejections(t *testing.T) {
	e := newEnv(t, nil)
	keys := map[string]struct {
		meta   *authzv1.AuthenticateAPIKeyResponse
		detail string
		reason string
	}{
		"atl_ip01_s3cr3ts3cr3ts3cr3t": {
			meta:   &authzv1.AuthenticateAPIKeyResponse{KeyId: "01CIDR", OwnerKind: "project", OwnerId: "p1", AllowedCidrs: []string{"10.0.0.0/8"}},
			detail: "API key not allowed from this address", reason: "ip_not_allowed",
		},
		"atl_ex01_s3cr3ts3cr3ts3cr3t": {
			meta:   &authzv1.AuthenticateAPIKeyResponse{KeyId: "01EXP", OwnerKind: "project", OwnerId: "p1", ExpiresAt: time.Now().Add(-time.Hour).Unix()},
			detail: "invalid API key", reason: "expired",
		},
	}
	want := map[string]string{}
	for raw, k := range keys {
		e.authz.SetKey(raw, k.meta)
		w := e.do(http.MethodGet, "/v1/members/x", "", map[string]string{"Authorization": "Bearer " + raw})
		if p := decode[problem.Problem](t, w); w.Code != http.StatusUnauthorized || p.Detail != k.detail {
			t.Fatalf("%s: %d %+v", k.meta.GetKeyId(), w.Code, p)
		}
		want[k.meta.GetKeyId()] = k.reason
	}
	got := map[string]string{}
	for _, r := range e.waitMessages("audit.records.v1", len(keys)) {
		refs, _ := r["refs"].(map[string]any)
		if r["action"] == "gateway.apikey.authenticate" && r["outcome"] == "denied" {
			got[refs["key_id"].(string)] = refs["reason"].(string)
		}
	}
	for id, reason := range want {
		if got[id] != reason {
			t.Fatalf("audit reasons: got %v, want %v", got, want)
		}
	}
}

func TestAPIKeyUpstreamFailureAudited(t *testing.T) {
	e := newEnv(t, nil)
	const key = "atl_up01_s3cr3ts3cr3ts3cr3t"
	e.authz.SetKey(key, &authzv1.AuthenticateAPIKeyResponse{KeyId: "01UP", OwnerKind: "project", OwnerId: "p1"})
	if w := e.do(http.MethodGet, "/v1/audit/records", "", map[string]string{"Authorization": "Bearer " + key}); w.Code != http.StatusServiceUnavailable {
		t.Fatalf("unrouted path: %d", w.Code)
	}
	rec := e.waitMessages("audit.records.v1", 1)[0]
	if rec["action"] != "gateway.apikey.request" || rec["outcome"] != "failure" {
		t.Fatalf("audit: %v", rec)
	}
}
