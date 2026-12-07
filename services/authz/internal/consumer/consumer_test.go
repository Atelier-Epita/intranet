package consumer

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"strings"
	"testing"

	"github.com/twmb/franz-go/pkg/kgo"

	"github.com/Atelier-Epita/intranet/pkg/cloudevent"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/services/authz/internal/model"
)

type fakes struct {
	logins  []model.Login
	erased  []string
	revoked []string
	removed []string
	deleted []string
	err     error
}

func (f *fakes) AddLogin(_ context.Context, l model.Login) error {
	f.logins = append(f.logins, l)
	return f.err
}

func (f *fakes) Erase(_ context.Context, id string) error {
	f.erased = append(f.erased, id)
	return f.err
}

func (f *fakes) RevokeOwner(_ context.Context, _ principal.OwnerKind, id string) error {
	f.revoked = append(f.revoked, id)
	return f.err
}

func (f *fakes) RemoveSubject(_ context.Context, _ model.SubjectKind, id string) error {
	f.removed = append(f.removed, id)
	return nil
}

func (f *fakes) DeleteLogins(_ context.Context, id string) error {
	f.deleted = append(f.deleted, id)
	return nil
}

func record(t *testing.T, typ, subject string, data any) *kgo.Record {
	t.Helper()
	ev, err := cloudevent.New(context.Background(), "test", typ, subject, data)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(ev)
	return &kgo.Record{Value: b}
}

func TestHandler(t *testing.T) {
	f := &fakes{}
	h := Handler(f, f, slog.New(slog.NewTextHandler(io.Discard, nil)))
	ctx := context.Background()
	if err := h(ctx, record(t, SessionCreated, "s1", map[string]string{"user_id": "u1", "ip": "1.2.3.4", "user_agent": strings.Repeat("a", 300)})); err != nil {
		t.Fatal(err)
	}
	if err := h(ctx, record(t, SessionFailed, "s2", map[string]string{"reason": "bad_state"})); err != nil {
		t.Fatal(err)
	}
	if len(f.logins) != 2 || f.logins[0].UserID != "u1" || len(f.logins[0].UserAgent) != MaxUserAgent ||
		f.logins[0].Outcome != model.LoginSuccess || f.logins[1].Outcome != model.LoginFailure || f.logins[1].Reason != "bad_state" ||
		!strings.HasPrefix(f.logins[0].EventID, "gateway:") {
		t.Fatalf("logins: %+v", f.logins)
	}
	_ = h(ctx, record(t, SessionCreated, "s3", "not an object"))
	_ = h(ctx, &kgo.Record{Value: []byte("{")})
	_ = h(ctx, record(t, "members.member.created", "u1", map[string]string{}))
	if len(f.logins) != 2 {
		t.Fatal("malformed or unrelated events must be skipped")
	}
	if err := h(ctx, record(t, MemberErased, "u9", map[string]string{})); err != nil || f.erased[0] != "u9" {
		t.Fatalf("erase by subject: %v %v", err, f.erased)
	}
	_ = h(ctx, record(t, MemberErased, "", map[string]string{"id": "u8"}))
	_ = h(ctx, record(t, MemberErased, "", map[string]string{}))
	if len(f.erased) != 2 || f.erased[1] != "u8" {
		t.Fatalf("erase by data: %v", f.erased)
	}
	f.err = errors.New("down")
	if err := h(ctx, record(t, MemberErased, "u7", nil)); err == nil {
		t.Fatal("erasure failures must be retried")
	}
	if ShortUA("  ua  ") != "ua" {
		t.Fatal("ShortUA trims")
	}
}

func TestErasure(t *testing.T) {
	f := &fakes{}
	e := Erasure{Keys: f, Roles: f, Logins: f, MFA: f}
	if err := e.Erase(context.Background(), "u1"); err != nil || f.revoked[0] != "u1" || f.removed[0] != "u1" || f.deleted[0] != "u1" ||
		f.erased[0] != "u1" {
		t.Fatalf("erase: %v %+v", err, f)
	}
	f.err = errors.New("down")
	if err := e.Erase(context.Background(), "u1"); err == nil {
		t.Fatal("error must surface")
	}
	if p := principal.FromContext(ServiceContext(context.Background())); p.Kind != principal.KindService || p.ID != model.Service {
		t.Fatalf("service context: %+v", p)
	}
}
