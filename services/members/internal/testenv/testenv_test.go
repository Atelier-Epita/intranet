package testenv

import (
	"context"
	"errors"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/services/members/internal/provision"
)

func TestFakes(t *testing.T) {
	ctx := context.Background()
	w := NewWorkspace()
	id, _ := w.CreateUser(ctx, provision.NewUser{Email: "a@x"})
	if again, _ := w.CreateUser(ctx, provision.NewUser{Email: "a@x"}); again != id {
		t.Fatal("workspace create must be idempotent")
	}
	if ok, _ := w.Exists(ctx, "a@x"); !ok {
		t.Fatal("exists")
	}
	_ = w.SetSuspended(ctx, "a@x", true)
	if !w.IsSuspended("a@x") {
		t.Fatal("suspended")
	}
	w.FailCreate, w.FailSuspend = errors.New("x"), errors.New("x")
	if _, err := w.CreateUser(ctx, provision.NewUser{}); err == nil || w.SetSuspended(ctx, "a@x", false) == nil {
		t.Fatal("failures")
	}

	d := NewDirectory()
	kid, _ := d.CreateUser(ctx, provision.NewUser{Email: "a@x"})
	if again, _ := d.CreateUser(ctx, provision.NewUser{Email: "a@x"}); again != kid || !d.IsEnabled(kid) {
		t.Fatal("directory create")
	}
	_ = d.LinkGoogle(ctx, kid, id, "a@x")
	_ = d.SetEnabled(ctx, kid, false)
	if d.IsEnabled(kid) || d.Links[kid] != id {
		t.Fatal("link/enable")
	}
	d.Add(provision.User{ID: "u2"})
	if _, err := d.GetUser(ctx, "u2"); err != nil {
		t.Fatal(err)
	}
	_ = d.DeleteUser(ctx, "u2")
	if _, err := d.GetUser(ctx, "u2"); !errors.Is(err, provision.ErrNotFound) {
		t.Fatal("deleted")
	}
	d.FailCreate, d.FailLink, d.FailEnable, d.FailDelete, d.FailGet = errors.New("x"), errors.New("x"), errors.New("x"), errors.New("x"), errors.New("x")
	if _, err := d.CreateUser(ctx, provision.NewUser{}); err == nil {
		t.Fatal("fail create")
	}
	if d.LinkGoogle(ctx, "", "", "") == nil || d.SetEnabled(ctx, "", true) == nil || d.DeleteUser(ctx, "") == nil {
		t.Fatal("failures")
	}
	if _, err := d.GetUser(ctx, ""); err == nil {
		t.Fatal("fail get")
	}
	if principal.FromContext(As("u")).UserID() != "u" {
		t.Fatal("as")
	}
}

func TestNew(t *testing.T) {
	e := New(t)
	if e.Clock.Now().IsZero() || e.Members == nil || Logger() == nil {
		t.Fatal("env not wired")
	}
}
