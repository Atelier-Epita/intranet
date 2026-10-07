package file

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/pagination"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/files/internal/delegate"
	"github.com/Atelier-Epita/intranet/services/files/internal/testimg"
)

const (
	sheetOwner = "atl:borrowing:paris:sheet/01JCCCCCCCCCCCCCCCCCCCCCCC"
	issueOwner = "atl:inventory:paris:issue/01JDDDDDDDDDDDDDDDDDDDDDDD"
)

// fakeDelegate answers with the status configured per "owner action" and records requests.
type fakeDelegate struct {
	mu     sync.Mutex
	status map[string]int
	calls  []delegate.Request
	tokens []string
}

func (f *fakeDelegate) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	var req delegate.Request
	_ = json.NewDecoder(r.Body).Decode(&req)
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = append(f.calls, req)
	f.tokens = append(f.tokens, r.Header.Get(principal.Header))
	s, ok := f.status[req.Owner+" "+req.Action]
	if !ok {
		s = http.StatusForbidden
	}
	w.WriteHeader(s)
}

func (f *fakeDelegate) count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.calls)
}

// failingAuthz fails every check with a dependency error.
type failingAuthz struct{}

func (failingAuthz) Check(context.Context, string, arn.ARN, ...arn.ARN) error {
	return problem.Unavailable("authorization service unavailable")
}

func withDelegate(t *testing.T, e *env) *fakeDelegate {
	t.Helper()
	f := &fakeDelegate{status: map[string]int{}}
	srv := httptest.NewServer(f)
	t.Cleanup(srv.Close)
	e.svc.Delegate = delegate.New(map[string]string{"borrowing": srv.URL, "inventory": srv.URL}, time.Second)
	return f
}

func asToken() context.Context { return principal.WithToken(asUser(), "tok") }

func TestDelegatedAccess(t *testing.T) {
	e := newEnv(t)
	d := withDelegate(t, e)
	jpg := testimg.JPEG(8, 8, 1)
	ctx := asToken()

	// Denied by authz and by the delegate: the original denial is kept.
	_, err := e.svc.Upload(ctx, Upload{Owner: sheetOwner, Name: "a.jpg", Data: jpg})
	wantStatus(t, err, http.StatusForbidden)
	if d.count() != 1 || d.calls[0].Action != delegate.ActionWrite || d.calls[0].Owner != sheetOwner ||
		len(d.calls[0].Parents) != 1 || d.tokens[0] != "tok" {
		t.Fatalf("delegate call: %+v %v", d.calls, d.tokens)
	}

	d.status[sheetOwner+" write"] = http.StatusNoContent
	f, err := e.svc.Upload(ctx, Upload{Owner: sheetOwner, Name: "a.jpg", Data: jpg})
	if err != nil {
		t.Fatal(err)
	}
	if e.authz.last().perm != "borrowing.sheet.update" {
		t.Fatalf("derived permission checked first: %+v", e.authz.last())
	}
	// Reads are delegated separately.
	_, err = e.svc.Get(ctx, f.ID)
	wantStatus(t, err, http.StatusForbidden)
	d.status[sheetOwner+" read"] = http.StatusNoContent
	if _, err := e.svc.Get(ctx, f.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.URL(ctx, f.ID, ""); err != nil {
		t.Fatal(err)
	}
	if p, err := e.svc.List(ctx, sheetOwner, nil, pagination.Params{Limit: 10}); err != nil || len(p.Items) != 1 {
		t.Fatalf("list: %v %+v", err, p)
	}
	// The delegate is unavailable: 503.
	d.status[sheetOwner+" write"] = http.StatusInternalServerError
	wantStatus(t, e.svc.Delete(ctx, f.ID), http.StatusServiceUnavailable)
	d.status[sheetOwner+" write"] = http.StatusNotFound
	wantStatus(t, e.svc.Delete(ctx, f.ID), http.StatusForbidden)
	d.status[sheetOwner+" write"] = http.StatusNoContent
	if err := e.svc.Delete(ctx, f.ID); err != nil {
		t.Fatal(err)
	}
}

func TestDelegatedUnknownPermission(t *testing.T) {
	e := newEnv(t)
	d := withDelegate(t, e)
	d.status[issueOwner+" write"] = http.StatusNoContent
	// inventory.issue.update is not in the catalogue: only the delegate can allow it.
	if _, err := e.svc.Upload(asToken(), Upload{Owner: issueOwner, Purpose: "issue", Name: "a.jpg", Data: testimg.JPEG(8, 8, 1)}); err != nil {
		t.Fatal(err)
	}
}

func TestDelegateNotAsked(t *testing.T) {
	e := newEnv(t)
	d := withDelegate(t, e)
	d.status[sheetOwner+" write"] = http.StatusNoContent
	jpg := testimg.JPEG(8, 8, 1)
	// Allowed by authz: no delegation.
	if _, err := e.svc.Upload(asToken(), Upload{Owner: item, Name: "a.jpg", Data: jpg}); err != nil {
		t.Fatal(err)
	}
	// Owner service without delegate.
	_, err := e.svc.Upload(asToken(), Upload{Owner: "atl:events:paris:event/01JEEEEEEEEEEEEEEEEEEEEEEE", Name: "a.jpg", Data: jpg})
	wantStatus(t, err, http.StatusForbidden)
	// Anonymous callers.
	_, err = e.svc.Upload(context.Background(), Upload{Owner: sheetOwner, Name: "a.jpg", Data: jpg})
	wantStatus(t, err, http.StatusForbidden)
	// Authz errors are not denials.
	e.svc.Authz = failingAuthz{}
	_, err = e.svc.Upload(asToken(), Upload{Owner: sheetOwner, Name: "a.jpg", Data: jpg})
	wantStatus(t, err, http.StatusServiceUnavailable)
	if d.count() != 0 {
		t.Fatalf("delegate asked %d times", d.count())
	}
}
