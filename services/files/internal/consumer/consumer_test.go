package consumer

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/cloudevent"
	"github.com/Atelier-Epita/intranet/pkg/testkit"
)

type fakeOwners struct {
	owners []string
	n      int
	err    error
}

func (f *fakeOwners) DeleteByOwner(_ context.Context, owner string) (int, error) {
	f.owners = append(f.owners, owner)
	return f.n, f.err
}

func TestHandler(t *testing.T) {
	f := &fakeOwners{n: 2}
	handle := func(typ, subject string, data any) error {
		t.Helper()
		ev, err := cloudevent.New(context.Background(), "members", typ, subject, data)
		if err != nil {
			t.Fatal(err)
		}
		return Handler(f, testkit.Logger())(context.Background(), ev)
	}
	for _, e := range []struct {
		typ, subject string
		data         map[string]any
	}{
		{MemberErased, "u1", nil},
		{MemberErased, "", map[string]any{"id": "u2"}},
		{MemberErased, "", nil},
		{"members.member.created", "u3", nil},
	} {
		if err := handle(e.typ, e.subject, e.data); err != nil {
			t.Fatal(err)
		}
	}
	if !slices.Equal(f.owners, []string{"atl:members:*:member/u1", "atl:members:*:member/u2"}) {
		t.Fatalf("owners: %v", f.owners)
	}
	f.err = errors.New("db down")
	if err := handle(MemberErased, "u4", nil); err == nil {
		t.Fatal("errors must be retried")
	}
}
