package salesapi_test

import (
	"crypto/ed25519"
	"encoding/base64"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/projects/internal/salesapi"
)

func TestClient(t *testing.T) {
	status, uri, token := http.StatusOK, "", ""
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		uri, token = r.RequestURI, r.Header.Get(principal.Header)
		w.WriteHeader(status)
		_, _ = io.WriteString(w, `{"order_id":"O","revision":3,"lines":[{"line_id":"L","per_parent":2}],"items":[{"_id":"A"}],"next":"A"}`)
	}))
	t.Cleanup(srv.Close)
	c, ctx := salesapi.New(srv.URL), testkit.As("u")
	p, err := c.Plan(ctx, "O 1")
	if err != nil || p.Revision != 3 || p.Lines[0].PerParent != 2 || uri != "/v1/sales/orders/O%201/plan" || token != principal.TokenFromContext(ctx) {
		t.Fatalf("%+v %v %s", p, err, uri)
	}
	for s, code := range map[int]string{403: "order_forbidden", 404: "order_not_found", 409: "order_rejected", 503: "unavailable"} {
		status = s
		if _, err := c.Plan(ctx, "O"); err == nil || problem.From(err).Code != code {
			t.Errorf("%d: %v, want %s", s, err, code)
		}
	}
	status = http.StatusOK
	signer, err := principal.NewSigner(base64.StdEncoding.EncodeToString(make([]byte, ed25519.SeedSize)))
	if err != nil {
		t.Fatal(err)
	}
	docs, next, err := salesapi.NewImport(srv.URL, signer).Legacy(ctx, "items", "Z", 5)
	if err != nil || len(docs) != 1 || next != "A" || uri != "/internal/v1/production/legacy?after=Z&collection=items&limit=5" {
		t.Fatalf("%s %s %v %s", docs, next, err, uri)
	}
	verifier, err := principal.NewVerifier(signer.PublicKey())
	if err != nil {
		t.Fatal(err)
	}
	if p, err := verifier.Verify(token); err != nil || p.Kind != principal.KindService {
		t.Fatalf("principal %+v %v", p, err)
	}
}
