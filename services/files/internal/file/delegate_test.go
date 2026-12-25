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
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/files/internal/delegate"
	"github.com/Atelier-Epita/intranet/services/files/internal/testimg"
)

const (
	orderOwner = "atl:sales:paris:order/01JCCCCCCCCCCCCCCCCCCCCCCC"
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
	e.svc.Delegate = delegate.New(map[string]string{"sales": srv.URL, "inventory": srv.URL}, time.Second)
	return f
}

func TestDelegatedAccess(t *testing.T) {
	e := newEnv(t)
	d := withDelegate(t, e)
	jpg := testimg.JPEG(8, 8, 1)
	ctx := asUser()

	// Denied by authz and by the delegate: the original denial is kept.
	_, err := e.svc.Upload(ctx, Upload{Owner: orderOwner, Name: "a.jpg", Data: jpg})
	wantStatus(t, err, http.StatusForbidden)
	if d.count() != 1 || d.calls[0].Action != delegate.ActionWrite || d.calls[0].Owner != orderOwner ||
		len(d.calls[0].Parents) != 1 || d.tokens[0] != "token-"+user {
		t.Fatalf("delegate call: %+v %v", d.calls, d.tokens)
	}

	d.status[orderOwner+" write"] = http.StatusNoContent
	f, err := e.svc.Upload(ctx, Upload{Owner: orderOwner, Name: "a.jpg", Data: jpg})
	if err != nil {
		t.Fatal(err)
	}
	if e.authz.last().perm != "sales.order.update" {
		t.Fatalf("derived permission checked first: %+v", e.authz.last())
	}
	// Reads are delegated separately.
	_, err = e.svc.Get(ctx, f.ID)
	wantStatus(t, err, http.StatusForbidden)
	d.status[orderOwner+" read"] = http.StatusNoContent
	if _, err := e.svc.Get(ctx, f.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.URL(ctx, f.ID, ""); err != nil {
		t.Fatal(err)
	}
	if p, err := e.svc.List(ctx, orderOwner, nil, "", 10); err != nil || len(p) != 1 {
		t.Fatalf("list: %v %+v", err, p)
	}
	// The delegate is unavailable: 503.
	d.status[orderOwner+" write"] = http.StatusInternalServerError
	wantStatus(t, e.svc.Delete(ctx, f.ID), http.StatusServiceUnavailable)
	d.status[orderOwner+" write"] = http.StatusNotFound
	wantStatus(t, e.svc.Delete(ctx, f.ID), http.StatusForbidden)
	d.status[orderOwner+" write"] = http.StatusNoContent
	if err := e.svc.Delete(ctx, f.ID); err != nil {
		t.Fatal(err)
	}
}

func TestDelegatedUnknownPermission(t *testing.T) {
	e := newEnv(t)
	d := withDelegate(t, e)
	d.status[issueOwner+" write"] = http.StatusNoContent
	// inventory.issue.update is not in the catalogue: only the delegate can allow it.
	if _, err := e.svc.Upload(asUser(), Upload{Owner: issueOwner, Purpose: "issue", Name: "a.jpg", Data: testimg.JPEG(8, 8, 1)}); err != nil {
		t.Fatal(err)
	}
}

// TestOwnerDecides: holding the derived permission on every site is not enough for the owners whose service has a
// stricter rule (private events, production items).
func TestOwnerDecides(t *testing.T) {
	const invitee = "00000000-0000-4000-8000-000000000003"
	e := newEnv(t)
	e.authz.allow["events.event.read"], e.authz.allow["events.event.update"] = true, true
	member, invited := testkit.As(user), testkit.As(invitee)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get(principal.Header) != "token-"+invitee {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(srv.Close)
	for _, owner := range []string{"atl:events:paris:event/01JEEEEEEEEEEEEEEEEEEEEEEE", "atl:projects:paris:item/01JEEEEEEEEEEEEEEEEEEEEEEE"} {
		e.svc.Delegate = delegate.New(map[string]string{"events": srv.URL, "projects": srv.URL}, time.Second)
		up := Upload{Owner: owner, Name: "a.txt", Data: []byte("minutes")}
		_, err := e.svc.Upload(member, up)
		wantStatus(t, err, http.StatusForbidden)
		f, err := e.svc.Upload(invited, up)
		if err != nil {
			t.Fatalf("%s: upload: %v", owner, err)
		}
		calls := func(ctx context.Context) map[string]error {
			_, get := e.svc.Get(ctx, f.ID)
			_, list := e.svc.List(ctx, owner, nil, "", 10)
			_, link := e.svc.URL(ctx, f.ID, "")
			_, _, content := e.svc.Content(ctx, f.ID)
			return map[string]error{"get": get, "list": list, "url": link, "content": content}
		}
		for name, err := range calls(member) {
			if problem.From(err).Status != http.StatusForbidden {
				t.Errorf("%s: member %s: %v", owner, name, err)
			}
		}
		wantStatus(t, e.svc.Delete(member, f.ID), http.StatusForbidden)
		for name, err := range calls(invited) {
			if err != nil {
				t.Errorf("%s: invitee %s: %v", owner, name, err)
			}
		}
		// Without a delegate nobody is allowed.
		configured := e.svc.Delegate
		e.svc.Delegate = delegate.New(nil, time.Second)
		_, err = e.svc.Get(invited, f.ID)
		wantStatus(t, err, http.StatusForbidden)
		e.svc.Delegate = configured
		if err := e.svc.Delete(invited, f.ID); err != nil {
			t.Errorf("%s: invitee delete: %v", owner, err)
		}
	}
}

// TestOwnerDeletes: the service of the owner decides the deletions, knowing the file, whatever the caller holds;
// the delegates that only know reads and writes are asked a write.
func TestOwnerDeletes(t *testing.T) {
	const id = "/01JEEEEEEEEEEEEEEEEEEEEEEE"
	e := newEnv(t)
	d := &fakeDelegate{status: map[string]int{}}
	srv := httptest.NewServer(d)
	t.Cleanup(srv.Close)
	e.svc.Delegate = delegate.New(map[string]string{"borrowing": srv.URL, "finance": srv.URL, "inventory": srv.URL}, time.Second)
	for _, p := range []string{"borrowing.sheet", "finance.invoice", "finance.quote"} {
		e.authz.allow[p+".read"], e.authz.allow[p+".update"] = true, true
	}
	for owner, action := range map[string]string{
		"atl:borrowing:paris:sheet" + id:                     delegate.ActionDelete,
		"atl:borrowing:paris:sheet" + id + "/signature" + id: delegate.ActionDelete,
		"atl:finance:paris:invoice" + id:                     delegate.ActionDelete,
		"atl:finance:paris:quote" + id:                       delegate.ActionDelete,
		"atl:finance:paris:purchase" + id:                    delegate.ActionDelete,
		"atl:finance:paris:expense" + id:                     delegate.ActionDelete,
		issueOwner:                                           delegate.ActionWrite,
	} {
		d.status[owner+" write"], d.status[owner+" read"] = http.StatusNoContent, http.StatusNoContent
		f, err := e.svc.Upload(asUser(), Upload{Owner: owner, Purpose: "signed_copy", Name: "a.txt", Data: []byte("x")})
		if err != nil || f.SiteID != "paris" {
			t.Fatalf("%s: upload %+v %v", owner, f, err)
		}
		if l, err := e.svc.List(asUser(), owner, nil, "", 10); err != nil || len(l) != 1 {
			t.Fatalf("%s: list %+v %v", owner, l, err)
		}
		if last := d.calls[len(d.calls)-1]; action == delegate.ActionDelete && (last.Action != delegate.ActionRead || last.File != nil) {
			t.Errorf("%s: list request %+v", owner, last)
		}
		if _, err := e.svc.Get(asUser(), f.ID); err != nil {
			t.Fatalf("%s: read %v", owner, err)
		}
		// The owner is told which file is read: some are more private than others.
		if last := d.calls[len(d.calls)-1]; last.Action != delegate.ActionRead || last.File == nil || last.File.ID != f.ID || last.File.Purpose != "signed_copy" {
			t.Errorf("%s: read request %+v", owner, last)
		}
		if action == delegate.ActionDelete {
			// The right to write is not the right to delete.
			wantStatus(t, e.svc.Delete(asUser(), f.ID), http.StatusForbidden)
			last := d.calls[len(d.calls)-1]
			if last.File == nil || *last.File != (delegate.File{ID: f.ID, Purpose: "signed_copy", UploadedBy: user}) || len(last.Parents) != 1 {
				t.Errorf("%s: request %+v", owner, last)
			}
			d.status[owner+" delete"] = http.StatusNoContent
		}
		if err := e.svc.Delete(asUser(), f.ID); err != nil {
			t.Errorf("%s: delete: %v", owner, err)
		}
		if last := d.calls[len(d.calls)-1]; last.Action != action || last.Owner != owner || last.File == nil || last.File.ID != f.ID {
			t.Errorf("%s: request %+v", owner, last)
		}
	}
}

func TestDelegateNotAsked(t *testing.T) {
	e := newEnv(t)
	d := withDelegate(t, e)
	d.status[orderOwner+" write"] = http.StatusNoContent
	jpg := testimg.JPEG(8, 8, 1)
	// Allowed by authz: no delegation.
	if _, err := e.svc.Upload(asUser(), Upload{Owner: item, Name: "a.jpg", Data: jpg}); err != nil {
		t.Fatal(err)
	}
	// Owner service without delegate.
	_, err := e.svc.Upload(asUser(), Upload{Owner: "atl:events:paris:event/01JEEEEEEEEEEEEEEEEEEEEEEE", Name: "a.jpg", Data: jpg})
	wantStatus(t, err, http.StatusForbidden)
	// Anonymous callers.
	_, err = e.svc.Upload(context.Background(), Upload{Owner: orderOwner, Name: "a.jpg", Data: jpg})
	wantStatus(t, err, http.StatusForbidden)
	// Authz errors are not denials.
	e.svc.Authz = failingAuthz{}
	_, err = e.svc.Upload(asUser(), Upload{Owner: orderOwner, Name: "a.jpg", Data: jpg})
	wantStatus(t, err, http.StatusServiceUnavailable)
	if d.count() != 0 {
		t.Fatalf("delegate asked %d times", d.count())
	}
}

// TestFinanceDecides: the right to edit invoices does not reach the files of an issued one, and finance is told the
// purpose of what is added.
func TestFinanceDecides(t *testing.T) {
	const owner = "atl:finance:paris:invoice/01JEEEEEEEEEEEEEEEEEEEEEEE"
	e := newEnv(t)
	d := &fakeDelegate{status: map[string]int{}}
	srv := httptest.NewServer(d)
	t.Cleanup(srv.Close)
	e.svc.Delegate = delegate.New(map[string]string{"finance": srv.URL}, time.Second)
	e.authz.allow["finance.invoice.read"], e.authz.allow["finance.invoice.update"] = true, true
	_, err := e.svc.Upload(asUser(), Upload{Owner: owner, Purpose: "invoice", Name: "a.txt", Data: []byte("x")})
	wantStatus(t, err, http.StatusForbidden)
	if last := d.calls[len(d.calls)-1]; last.Action != delegate.ActionWrite || last.File == nil || last.File.Purpose != "invoice" {
		t.Fatalf("request %+v", last)
	}
}
