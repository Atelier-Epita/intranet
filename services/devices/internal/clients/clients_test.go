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
)

type signer struct{ err error }

func (s signer) Sign(p principal.Principal) (string, error) {
	return "svc-" + p.ID + "-" + string(p.Kind), s.err
}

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
	k := &Keys{BaseURL: url, HTTP: NewHTTP(time.Second), Signer: signer{}}
	ctx := context.Background()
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
		if c.method+" "+c.path != want[i] || c.token != "svc-devices-service" {
			t.Errorf("call %d: %+v", i, c)
		}
	}
	k.Signer = signer{err: errors.New("no key")}
	if _, err := k.Create(ctx, "d1", "x"); problem.From(err).Status != 500 {
		t.Fatalf("signer failure: %v", err)
	}
}

func TestInventory(t *testing.T) {
	url, calls := fake(t, http.StatusOK, `{"id":"i1","kind":"consumable","unit":"g","items":[{"reference":"r1"}]}`)
	inv := &Inventory{BaseURL: url, HTTP: NewHTTP(time.Second), Signer: signer{}}
	user := principal.WithToken(context.Background(), "user-token")
	if it, err := inv.Item(user, "i1"); err != nil || it.Unit != "g" {
		t.Fatalf("item: %+v %v", it, err)
	}
	if err := inv.Move(user, "i1", Movement{Type: "out", Quantity: 1, Reference: "r1"}, false); err != nil {
		t.Fatal(err)
	}
	if err := inv.Move(user, "i1", Movement{Type: "out", Quantity: 1, Reference: "r2"}, true); err != nil {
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
	cs := *calls
	var m Movement
	_ = json.Unmarshal([]byte(cs[1].body), &m)
	if cs[0].token != "svc-devices-service" || cs[1].token != "user-token" || cs[2].token != "svc-devices-service" ||
		cs[1].path != "/v1/inventory/items/i1/movements" || m.Reference != "r1" || cs[3].path != "/v1/inventory/items/i1/movements?limit=200" ||
		cs[5].path != "/v1/inventory/items/i1/label.svg?template=large" {
		t.Fatalf("calls %+v", cs)
	}
}

func TestStatusErrors(t *testing.T) {
	ctx := context.Background()
	for status, check := range map[int]func(error) bool{
		http.StatusNotFound:            func(err error) bool { return errors.Is(err, ErrNotFound) },
		http.StatusForbidden:           func(err error) bool { return errors.Is(err, ErrForbidden) },
		http.StatusConflict:            func(err error) bool { return errors.Is(err, ErrRejected) },
		http.StatusServiceUnavailable:  func(err error) bool { return problem.From(err).Status == 503 },
		http.StatusTeapot:              func(err error) bool { return problem.From(err).Status == 502 },
		http.StatusUnprocessableEntity: func(err error) bool { return errors.Is(err, ErrRejected) },
	} {
		url, _ := fake(t, status, "")
		inv := &Inventory{BaseURL: url, HTTP: NewHTTP(time.Second), Signer: signer{}}
		if _, err := inv.Item(ctx, "x"); !check(err) {
			t.Errorf("%d: %v", status, err)
		}
	}
	url, _ := fake(t, http.StatusOK, "not json")
	inv := &Inventory{BaseURL: url, HTTP: NewHTTP(time.Second), Signer: signer{}}
	if _, err := inv.Item(ctx, "x"); problem.From(err).Status != 502 {
		t.Fatalf("invalid body: %v", err)
	}
	if _, err := inv.HasMovement(ctx, "x", "r"); problem.From(err).Status != 502 {
		t.Fatalf("invalid page: %v", err)
	}
	inv.BaseURL = "http://127.0.0.1:1"
	if err := inv.Move(ctx, "x", Movement{}, true); problem.From(err).Status != 503 {
		t.Fatalf("unreachable: %v", err)
	}
	inv.Signer = signer{err: errors.New("no key")}
	for _, err := range []error{inv.Move(ctx, "x", Movement{}, true), func() error { _, err := inv.LabelSVG(ctx, "x", ""); return err }(),
		func() error { _, err := inv.HasMovement(ctx, "x", "r"); return err }()} {
		if problem.From(err).Status != 500 {
			t.Errorf("signer failure: %v", err)
		}
	}
	inv.BaseURL = "http://[::1"
	if _, err := call(ctx, inv.HTTP, "x", http.MethodGet, inv.BaseURL, "", nil); problem.From(err).Status != 500 {
		t.Fatalf("bad url: %v", err)
	}
	if _, err := call(ctx, inv.HTTP, "x", http.MethodPost, "http://x", "", func() {}); problem.From(err).Status != 500 {
		t.Fatalf("bad body: %v", err)
	}
}

func TestSalesLabelSVG(t *testing.T) {
	url, calls := fake(t, http.StatusOK, `<svg/>`)
	s := &Sales{BaseURL: url, HTTP: NewHTTP(time.Second), Signer: signer{}}
	ctx := context.Background()
	if svg, err := s.LabelSVG(ctx, "i1", "small"); err != nil || string(svg) != "<svg/>" {
		t.Fatalf("label: %q %v", svg, err)
	}
	if _, err := s.LabelSVG(ctx, "i1", ""); err != nil {
		t.Fatal(err)
	}
	cs := *calls
	if cs[0].path != "/v1/sales/items/i1/label.svg?template=small" || cs[1].path != "/v1/sales/items/i1/label.svg" || cs[0].token != "svc-devices-service" {
		t.Fatalf("calls %+v", cs)
	}
	s.Signer = signer{err: errors.New("no key")}
	if _, err := s.LabelSVG(ctx, "i1", ""); problem.From(err).Status != 500 {
		t.Fatalf("signer failure: %v", err)
	}
	missing, _ := fake(t, http.StatusNotFound, "")
	s = &Sales{BaseURL: missing, HTTP: NewHTTP(time.Second), Signer: signer{}}
	if _, err := s.LabelSVG(ctx, "gone", ""); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing item: %v", err)
	}
}
