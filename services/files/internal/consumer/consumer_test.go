package consumer

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"testing"

	"github.com/twmb/franz-go/pkg/kgo"

	"github.com/Atelier-Epita/intranet/pkg/cloudevent"
	"github.com/Atelier-Epita/intranet/pkg/principal"
)

type fakeOwners struct {
	owners []string
	kind   principal.Kind
	n      int
	err    error
}

func (f *fakeOwners) DeleteByOwner(ctx context.Context, owner string) (int, error) {
	f.owners = append(f.owners, owner)
	f.kind = principal.FromContext(ctx).Kind
	return f.n, f.err
}

func record(t *testing.T, typ, subject string, data any) *kgo.Record {
	t.Helper()
	ev, err := cloudevent.New(context.Background(), "members", typ, subject, data)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(ev)
	return &kgo.Record{Topic: Topics[0], Value: b}
}

func TestHandler(t *testing.T) {
	f := &fakeOwners{n: 2}
	h := Handler(f, slog.New(slog.NewTextHandler(io.Discard, nil)))
	ctx := context.Background()
	if err := h(ctx, record(t, MemberErased, "u1", map[string]any{})); err != nil {
		t.Fatal(err)
	}
	if err := h(ctx, record(t, MemberErased, "", map[string]any{"id": "u2"})); err != nil {
		t.Fatal(err)
	}
	if len(f.owners) != 2 || f.owners[0] != "atl:members:*:member/u1" || f.owners[1] != "atl:members:*:member/u2" ||
		f.kind != principal.KindService {
		t.Fatalf("owners: %v %s", f.owners, f.kind)
	}
	for _, rec := range []*kgo.Record{
		{Value: []byte("{")},
		record(t, "members.member.created", "u3", nil),
		record(t, MemberErased, "", map[string]any{}),
	} {
		if err := h(ctx, rec); err != nil {
			t.Fatal(err)
		}
	}
	if len(f.owners) != 2 {
		t.Fatal("ignored events must not delete")
	}
	f.err = errors.New("db down")
	if err := h(ctx, record(t, MemberErased, "u4", nil)); err == nil {
		t.Fatal("errors must be retried")
	}
}
