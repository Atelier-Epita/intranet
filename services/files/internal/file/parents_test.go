package file

import (
	"context"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/files/internal/delegate"
)

// projectAuthz allows everything on what is in project proj, like authz for a member of proj.
type projectAuthz struct{}

func (projectAuthz) Check(_ context.Context, _ string, target arn.ARN, parents ...arn.ARN) error {
	if slices.ContainsFunc(append(parents, target), func(a arn.ARN) bool { return a.String() == proj }) {
		return nil
	}
	return problem.Forbidden("permission denied")
}

// TestCallerParentsGrantNothing: a member names their own project as the parent of resources outside it,
// for new files and for a stored file whose parents were already forged.
func TestCallerParentsGrantNothing(t *testing.T) {
	const missing = "01JFFFFFFFFFFFFFFFFFFFFFFF"
	owners := []string{"atl:finance:paris:invoice/", "atl:finance:paris:quote/", "atl:inventory:paris:item/",
		"atl:events:paris:event/", "atl:sales:paris:item/"}
	e := newEnv(t)
	d := &fakeDelegate{status: map[string]int{}}
	srv := httptest.NewServer(d)
	t.Cleanup(srv.Close)
	e.svc.Delegate = delegate.New(map[string]string{"finance": srv.URL, "inventory": srv.URL, "events": srv.URL, "sales": srv.URL}, time.Second)
	e.svc.Authz = projectAuthz{}
	ctx, parents := asUser(), []string{proj}
	upload := func(owner string) (File, error) {
		return e.svc.Upload(ctx, Upload{Owner: owner, Parents: parents, Name: "a.txt", Data: []byte("x")})
	}
	for _, o := range owners {
		owner, unknown := o+"01JAAAAAAAAAAAAAAAAAAAAAAA", o+missing
		// The delegate knows the real project of the resource: in proj, everything works.
		d.status[owner+" write"], d.status[owner+" read"] = http.StatusNoContent, http.StatusNoContent
		f, err := upload(owner)
		if err != nil {
			t.Fatalf("%s: %v", owner, err)
		}
		if l, err := e.svc.List(ctx, owner, parents, "", 10); err != nil || len(l) != 1 {
			t.Fatalf("%s: list %v %v", owner, l, err)
		}
		// Outside proj, or unknown: refused in the same way.
		d.status[owner+" write"], d.status[owner+" read"] = http.StatusForbidden, http.StatusForbidden
		d.status[unknown+" write"], d.status[unknown+" read"] = http.StatusNotFound, http.StatusNotFound
		_, refusedUp := upload(owner)
		_, unknownUp := upload(unknown)
		_, refusedList := e.svc.List(ctx, owner, parents, "", 10)
		_, unknownList := e.svc.List(ctx, unknown, parents, "", 10)
		_, get := e.svc.Get(ctx, f.ID)
		_, link := e.svc.URL(ctx, f.ID, "")
		for name, err := range map[string]error{"upload": refusedUp, "unknown upload": unknownUp, "list": refusedList,
			"unknown list": unknownList, "get": get, "url": link, "delete": e.svc.Delete(ctx, f.ID)} {
			if err == nil {
				t.Errorf("%s: %s allowed", owner, name)
			} else if p := problem.From(err); p.Status != http.StatusForbidden || p.Error() != problem.From(refusedUp).Error() {
				t.Errorf("%s: %s differs: %v", owner, name, err)
			}
		}
	}
	// The project itself does not need the delegate.
	n := d.count()
	if _, err := upload(proj); err != nil || d.count() != n {
		t.Fatalf("project file: %v", err)
	}
}

// TestDelegateOutageFailsClosed: without an answer of the delegate nothing is listed or stored.
func TestDelegateOutageFailsClosed(t *testing.T) {
	e := newEnv(t)
	e.upload(t, item, "a.txt", []byte("x"))
	e.svc.Authz = projectAuthz{}
	block := make(chan struct{})
	slow := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { <-block }))
	defer slow.Close()
	defer close(block)
	down := httptest.NewServer(http.NotFoundHandler())
	down.Close()
	for name, url := range map[string]string{"timeout": slow.URL, "down": down.URL} {
		e.svc.Delegate = delegate.New(map[string]string{"inventory": url}, 50*time.Millisecond)
		l, err := e.svc.List(asUser(), item, []string{proj}, "", 10)
		if problem.From(err).Status != http.StatusServiceUnavailable || l != nil {
			t.Errorf("%s: list %v %v", name, l, err)
		}
		_, err = e.svc.Upload(asUser(), Upload{Owner: item, Parents: []string{proj}, Name: "b.txt", Data: []byte("x")})
		if problem.From(err).Status != http.StatusServiceUnavailable || e.blobs.count() != 1 {
			t.Errorf("%s: upload %v", name, err)
		}
	}
}
