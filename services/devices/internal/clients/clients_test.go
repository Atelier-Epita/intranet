package clients

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/pkg/svcclient"
)

type signer struct{}

func (signer) Sign(p principal.Principal) (string, error) {
	return "svc-" + p.ID + "-" + string(p.Kind), nil
}

const serviceToken = "svc-devices-service"

type request struct{ method, path, token, body string }

func fake(t *testing.T, status int, answer string) (string, *[]request) {
	t.Helper()
	var calls []request
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		calls = append(calls, request{r.Method, r.URL.RequestURI(), r.Header.Get(principal.Header), string(b)})
		w.WriteHeader(status)
		_, _ = w.Write([]byte(answer))
	}))
	t.Cleanup(srv.Close)
	return srv.URL, &calls
}

func TestKeys(t *testing.T) {
	url, calls := fake(t, http.StatusCreated, `{"id":"k1","prefix":"abc","key":"atl_abc_x"}`)
	k := NewKeys(url, time.Second, signer{})
	ctx := principal.WithToken(context.Background(), "user-token")
	key, err := k.Create(ctx, "d1", "device d1")
	if err != nil || key.Secret != "atl_abc_x" || key.Prefix != "abc" {
		t.Fatalf("create: %+v %v", key, err)
	}
	if _, err := k.Rotate(ctx, "d1", "k1"); err != nil {
		t.Fatal(err)
	}
	if err := k.RevokeAll(ctx, "d1"); err != nil {
		t.Fatal(err)
	}
	want := []string{"POST /internal/v1/devices/d1/api-keys", "POST /internal/v1/devices/d1/api-keys/k1/rotate", "DELETE /internal/v1/devices/d1/api-keys"}
	for i, c := range *calls {
		if c.method+" "+c.path != want[i] || c.token != serviceToken {
			t.Errorf("call %d: %+v", i, c)
		}
	}
}

func TestInventory(t *testing.T) {
	url, calls := fake(t, http.StatusOK, `{"id":"i1","kind":"consumable","unit":"g","items":[{"reference":"r1"}]}`)
	inv := NewInventory(url, time.Second, signer{})
	user := principal.WithToken(context.Background(), "user-token")
	if it, err := inv.Item(user, "i1"); err != nil || it.Unit != "g" {
		t.Fatalf("item: %+v %v", it, err)
	}
	if err := inv.Move(user, "i1", Movement{Type: "out", Quantity: 1, Reference: "r1"}); err != nil {
		t.Fatal(err)
	}
	if err := inv.Move(context.Background(), "i1", Movement{Type: "out", Quantity: 1, Reference: "r2"}); err != nil {
		t.Fatal(err)
	}
	if found, err := inv.HasMovement(user, "i1", "r1"); err != nil || !found {
		t.Fatalf("has r1: %v %v", found, err)
	}
	if found, _ := inv.HasMovement(user, "i1", "r9"); found {
		t.Fatal("has r9")
	}
	if svg, err := inv.LabelSVG(user, "i1", "large"); err != nil || len(svg) == 0 {
		t.Fatalf("label: %v", err)
	}
	if svg, err := (LocationLabels{inv}).LabelSVG(user, "l1", "small"); err != nil || len(svg) == 0 {
		t.Fatalf("location label: %v", err)
	}
	cs := *calls
	var m Movement
	_ = json.Unmarshal([]byte(cs[1].body), &m)
	if cs[0].token != serviceToken || cs[1].token != "user-token" || cs[2].token != serviceToken || cs[3].token != serviceToken ||
		cs[1].path != "/v1/inventory/items/i1/movements" || m.Reference != "r1" || cs[3].path != "/v1/inventory/items/i1/movements?limit=200" ||
		cs[5].path != "/v1/inventory/items/i1/label.svg?template=large" ||
		cs[6].path != "/v1/inventory/locations/l1/label.svg?template=small" || cs[6].token != serviceToken {
		t.Fatalf("calls %+v", cs)
	}
}

func TestStatusErrors(t *testing.T) {
	is := func(want error) func(error) bool { return func(err error) bool { return errors.Is(err, want) } }
	for status, check := range map[int]func(error) bool{
		http.StatusNotFound:            is(svcclient.ErrNotFound),
		http.StatusForbidden:           is(svcclient.ErrForbidden),
		http.StatusConflict:            is(ErrRejected),
		http.StatusUnprocessableEntity: is(ErrRejected),
		http.StatusServiceUnavailable:  func(err error) bool { return problem.From(err).Status == 503 && !errors.Is(err, ErrRejected) },
	} {
		url, _ := fake(t, status, "")
		if err := NewInventory(url, time.Second, signer{}).Move(context.Background(), "x", Movement{}); !check(err) {
			t.Errorf("%d: %v", status, err)
		}
	}
}

func TestProjectsLabelSVG(t *testing.T) {
	url, calls := fake(t, http.StatusOK, `<svg/>`)
	s := NewProjects(url, time.Second, signer{})
	ctx := context.Background()
	if svg, err := s.LabelSVG(ctx, "i1", "small"); err != nil || string(svg) != "<svg/>" {
		t.Fatalf("label: %q %v", svg, err)
	}
	if _, err := s.LabelSVG(ctx, "i1", ""); err != nil {
		t.Fatal(err)
	}
	cs := *calls
	if cs[0].path != "/v1/projects/items/i1/label.svg?template=small" || cs[1].path != "/v1/projects/items/i1/label.svg" || cs[0].token != serviceToken {
		t.Fatalf("calls %+v", cs)
	}
}
