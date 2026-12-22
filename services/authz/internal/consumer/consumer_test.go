package consumer

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/cloudevent"
	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/authz/internal/model"
)

// fakes records the calls made by the handler.
type fakes struct {
	logins []model.Login
	calls  []string
	err    error
}

func (f *fakes) AddLogin(_ context.Context, l model.Login) error {
	f.logins = append(f.logins, l)
	return f.err
}

func (f *fakes) call(name, id string) error {
	f.calls = append(f.calls, name+" "+id)
	return f.err
}

func (f *fakes) Suspend(_ context.Context, id string) error { return f.call("suspend", id) }
func (f *fakes) Resume(_ context.Context, id string) error  { return f.call("resume", id) }
func (f *fakes) Erase(_ context.Context, id string) error   { return f.call("erase", id) }

func TestHandler(t *testing.T) {
	f := &fakes{}
	h := Handler(f, f, testkit.Logger())
	send := func(typ, subject string, data any) error {
		t.Helper()
		ev, err := cloudevent.New(context.Background(), "test", typ, subject, data)
		if err != nil {
			t.Fatal(err)
		}
		return h(context.Background(), ev)
	}
	for _, ev := range []struct {
		typ, subject string
		data         any
	}{
		{SessionCreated, "s1", map[string]string{"user_id": "u1", "ip": "1.2.3.4", "user_agent": " " + strings.Repeat("a", 300)}},
		{SessionFailed, "s2", map[string]string{"reason": "bad_state"}},
		{SessionCreated, "s3", "not an object"},
		{"members.member.created", "u1", map[string]string{}},
		{MemberDeleted, "u9", map[string]string{"purge_at": "2026-01-01T00:00:00Z"}},
		{MemberRestored, "u9", map[string]string{}},
		{MemberErased, "u9", map[string]string{}},
		{MemberErased, "", map[string]string{}},
	} {
		if err := send(ev.typ, ev.subject, ev.data); err != nil {
			t.Fatalf("%s: %v", ev.typ, err)
		}
	}
	if len(f.logins) != 2 || f.logins[0].UserID != "u1" || len(f.logins[0].UserAgent) != 200 ||
		f.logins[0].Outcome != model.LoginSuccess || f.logins[1].Outcome != model.LoginFailure || f.logins[1].Reason != "bad_state" ||
		!strings.HasPrefix(f.logins[0].EventID, "gateway:") {
		t.Fatalf("logins: %+v", f.logins)
	}
	if want := []string{"suspend u9", "resume u9", "erase u9"}; !slices.Equal(f.calls, want) {
		t.Fatalf("member events: %v, want %v", f.calls, want)
	}
	f.err = errors.New("down")
	for _, typ := range []string{SessionCreated, MemberDeleted, MemberRestored, MemberErased} {
		if err := send(typ, "u7", map[string]string{}); err == nil {
			t.Errorf("%s: failures must be retried", typ)
		}
	}
}
