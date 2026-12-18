package envelope

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"sync"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/mongox/mongotest"
	"github.com/Atelier-Epita/intranet/pkg/outbox"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/signatures/internal/documenso"
	"github.com/Atelier-Epita/intranet/services/signatures/internal/store"
)

const owner = "atl:borrowing:paris:sheet/01JZ0000000000000000000001"

type fakeProvider struct {
	mu          sync.Mutex
	envs        map[string]documenso.Envelope
	created     []documenso.NewEnvelope
	deleted     []string
	cancelled   []string
	failCreate  error
	failDistrib error
	failGet     error
	failDelete  error
	recipients  int
}

func newProvider() *fakeProvider { return &fakeProvider{envs: map[string]documenso.Envelope{}} }

func order(i int) *int { return &i }

func (f *fakeProvider) Create(_ context.Context, in documenso.NewEnvelope) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.failCreate != nil {
		return "", f.failCreate
	}
	f.created = append(f.created, in)
	id := "doc_" + in.ExternalID
	rs := make([]documenso.Recipient, len(in.Recipients))
	for i := range in.Recipients {
		tok := "tok" + string(rune('a'+i))
		rs[i] = documenso.Recipient{ID: i + 1, Token: tok, SigningURL: "https://sign.test/sign/" + tok, SigningOrder: order(i + 1), SigningStatus: "NOT_SIGNED"}
	}
	f.envs[id] = documenso.Envelope{ID: id, ExternalID: in.ExternalID, Status: documenso.StatusPending, Recipients: rs,
		Items: []documenso.Item{{ID: "item_" + id}}}
	return id, nil
}

func (f *fakeProvider) Distribute(_ context.Context, id string) ([]documenso.Recipient, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.failDistrib != nil {
		return nil, f.failDistrib
	}
	rs := f.envs[id].Recipients
	if f.recipients > 0 {
		rs = rs[:f.recipients-1]
	}
	return rs, nil
}

func (f *fakeProvider) Get(_ context.Context, id string) (documenso.Envelope, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.failGet != nil {
		return documenso.Envelope{}, f.failGet
	}
	e, ok := f.envs[id]
	if !ok {
		return e, documenso.ErrNotFound
	}
	return e, nil
}

func (f *fakeProvider) set(id string, fn func(*documenso.Envelope)) {
	f.mu.Lock()
	defer f.mu.Unlock()
	e := f.envs[id]
	fn(&e)
	f.envs[id] = e
}

func (f *fakeProvider) DownloadSigned(context.Context, string) ([]byte, error) {
	return []byte("%PDF-s"), nil
}

func (f *fakeProvider) DownloadCertificate(context.Context, string) ([]byte, error) {
	return []byte("%PDF-c"), nil
}

func (f *fakeProvider) Cancel(_ context.Context, id string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.cancelled = append(f.cancelled, id)
	return nil
}

func (f *fakeProvider) Delete(_ context.Context, id string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.failDelete != nil {
		return f.failDelete
	}
	f.deleted = append(f.deleted, id)
	delete(f.envs, id)
	return nil
}

type fakeArchive struct {
	uploads []string
	fail    error
}

func (a *fakeArchive) Upload(_ context.Context, own string, _ []string, _, purpose string, _ []byte) (string, error) {
	if a.fail != nil {
		return "", a.fail
	}
	a.uploads = append(a.uploads, own+"|"+purpose)
	return "file_" + purpose, nil
}

type env struct {
	svc     *Service
	prov    *fakeProvider
	archive *fakeArchive
	st      *store.Store
	ctx     context.Context
}

func setup(t *testing.T) env {
	t.Helper()
	client, db := mongotest.Start(t)
	st := store.New(client, db)
	ctx := principal.WithContext(context.Background(), principal.Principal{ID: "borrowing", Kind: principal.KindService})
	if err := st.EnsureIndexes(ctx); err != nil {
		t.Fatal(err)
	}
	p, a := newProvider(), &fakeArchive{}
	svc := &Service{Store: st, Provider: p, Archive: a, MaxBytes: 1 << 20, DeleteAfterArchive: true,
		Log: slog.New(slog.NewTextHandler(io.Discard, nil))}
	return env{svc: svc, prov: p, archive: a, st: st, ctx: ctx}
}

func input() CreateInput {
	return CreateInput{Owner: owner, Kind: "borrowing_sheet", Title: "Fiche d'emprunt", Document: []byte("%PDF-1.7"),
		RedirectURL: "https://intranet/x",
		Signers:     []SignerInput{{Name: "Ada", Fields: []FieldInput{{Type: "SIGNATURE", Page: 1, X: 10, Y: 80, Width: 30, Height: 8}}}}}
}

func (e env) events(t *testing.T) []string {
	t.Helper()
	cur, err := e.st.DB.Collection(outbox.Collection).Find(e.ctx, bson.D{{Key: "topic", Value: Topic}})
	if err != nil {
		t.Fatal(err)
	}
	var docs []bson.M
	if err := cur.All(e.ctx, &docs); err != nil {
		t.Fatal(err)
	}
	out := make([]string, len(docs))
	for i, d := range docs {
		out[i] = string(d["value"].(bson.Binary).Data)
	}
	return out
}

func TestCreateAndGet(t *testing.T) {
	e := setup(t)
	env, err := e.svc.Create(e.ctx, input())
	if err != nil {
		t.Fatal(err)
	}
	if env.Status != StatusPending || env.Signers[0].Token != "toka" || env.Signers[0].SigningURL != "https://sign.test/sign/toka" || env.Site != "paris" || env.ProviderID == "" {
		t.Fatalf("envelope %+v", env)
	}
	if got := e.prov.created[0]; got.Language != "fr" || got.Recipients[0].Order != 1 || got.ExternalID != env.ID {
		t.Fatalf("provider input %+v", got)
	}
	if g, err := e.svc.Get(e.ctx, env.ID); err != nil || g.ID != env.ID {
		t.Fatalf("get: %v", err)
	}
	other := principal.WithContext(context.Background(), principal.Principal{ID: "members", Kind: principal.KindService})
	if _, err := e.svc.Get(other, env.ID); problem.From(err).Status != http.StatusNotFound {
		t.Fatalf("other service: %v", err)
	}
	if _, err := e.svc.Get(e.ctx, "nope"); problem.From(err).Status != http.StatusNotFound {
		t.Fatalf("invalid id: %v", err)
	}
	if len(e.events(t)) != 1 {
		t.Fatal("created event missing")
	}
}

func TestCreateFailures(t *testing.T) {
	e := setup(t)
	in := input()
	in.Owner = "atl:members:paris:application/01JZ0000000000000000000001"
	if _, err := e.svc.Create(e.ctx, in); problem.From(err).Fields["owner"] != "service" {
		t.Fatalf("foreign owner: %v", err)
	}
	e.prov.failCreate = problem.Unavailable("down")
	if _, err := e.svc.Create(e.ctx, input()); problem.From(err).Status != http.StatusServiceUnavailable {
		t.Fatalf("create: %v", err)
	}
	e.prov.failCreate, e.prov.failDistrib = nil, errors.New("boom")
	if _, err := e.svc.Create(e.ctx, input()); err == nil || len(e.prov.deleted) != 1 {
		t.Fatalf("distribute: %v %v", err, e.prov.deleted)
	}
	e.prov.failDistrib, e.prov.recipients = nil, 1
	if _, err := e.svc.Create(e.ctx, input()); problem.From(err).Status != http.StatusBadGateway || len(e.prov.deleted) != 2 {
		t.Fatalf("recipients: %v", err)
	}
}

func TestCancel(t *testing.T) {
	e := setup(t)
	env, _ := e.svc.Create(e.ctx, input())
	got, err := e.svc.Cancel(e.ctx, env.ID)
	if err != nil || got.Status != StatusCancelled || !got.ProviderDeleted || len(e.prov.cancelled) != 1 {
		t.Fatalf("cancel: %+v %v", got, err)
	}
	if again, err := e.svc.Cancel(e.ctx, env.ID); err != nil || again.Status != StatusCancelled {
		t.Fatalf("idempotent: %v", err)
	}
}

func TestSyncSignedThenCompleted(t *testing.T) {
	e := setup(t)
	in := input()
	in.Signers = append(in.Signers, SignerInput{Name: "Bob", Fields: in.Signers[0].Fields})
	env, _ := e.svc.Create(e.ctx, in)
	if err := e.svc.Sync(e.ctx, env.ID); err != nil {
		t.Fatalf("no-op sync: %v", err)
	}
	at := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	e.prov.set(env.ProviderID, func(d *documenso.Envelope) {
		d.Recipients[0].SigningStatus, d.Recipients[0].SignedAt = documenso.SigningSigned, &at
	})
	if err := e.svc.SyncProvider(e.ctx, env.ProviderID); err != nil {
		t.Fatal(err)
	}
	got, _ := e.svc.Get(e.ctx, env.ID)
	if got.Signers[0].SignedAt == nil || !got.Signers[0].SignedAt.Equal(at) || got.Signers[1].SignedAt != nil || got.Status != StatusPending {
		t.Fatalf("signed: %+v", got.Signers)
	}
	e.prov.set(env.ProviderID, func(d *documenso.Envelope) {
		d.Status, d.Recipients[1].SigningStatus = documenso.StatusCompleted, documenso.SigningSigned
	})
	if err := e.svc.Sync(e.ctx, env.ID); err != nil {
		t.Fatal(err)
	}
	got, _ = e.svc.Get(e.ctx, env.ID)
	if got.Status != StatusCompleted || got.SignedFileID != "file_signed_document" || got.CertificateFileID == "" ||
		got.CompletedAt == nil || got.LockUntil != nil || !got.ProviderDeleted {
		t.Fatalf("completed: %+v", got)
	}
	if len(e.archive.uploads) != 2 || e.archive.uploads[0] != owner+"|"+PurposeSigned {
		t.Fatalf("uploads %v", e.archive.uploads)
	}
	if n := len(e.events(t)); n != 3 {
		t.Fatalf("events: %d", n)
	}
}

func TestSyncArchiveFailureKeepsPending(t *testing.T) {
	e := setup(t)
	env, _ := e.svc.Create(e.ctx, input())
	e.prov.set(env.ProviderID, func(d *documenso.Envelope) { d.Status = documenso.StatusCompleted })
	e.archive.fail = problem.Unavailable("files down")
	if err := e.svc.Sync(e.ctx, env.ID); err == nil {
		t.Fatal("archive failure must fail the sync")
	}
	got, _ := e.svc.Get(e.ctx, env.ID)
	if got.Status != StatusPending || got.LockUntil != nil {
		t.Fatalf("state after failure: %+v", got)
	}
	e.archive.fail = nil
	if err := e.svc.SyncStale(e.ctx, 0, 10); err != nil {
		t.Fatal(err)
	}
	if got, _ = e.svc.Get(e.ctx, env.ID); got.Status != StatusCompleted {
		t.Fatalf("reconciled: %s", got.Status)
	}
}

func TestSyncRejectedCancelledAndMissing(t *testing.T) {
	e := setup(t)
	for _, tc := range []struct {
		status, want string
	}{{documenso.StatusRejected, StatusRejected}, {documenso.StatusCancelled, StatusCancelled}, {"", StatusCancelled}} {
		env, _ := e.svc.Create(e.ctx, input())
		if tc.status == "" {
			_ = e.prov.Delete(e.ctx, env.ProviderID)
		} else {
			e.prov.set(env.ProviderID, func(d *documenso.Envelope) {
				d.Status, d.Recipients[0].SigningStatus = tc.status, documenso.SigningRejected
			})
		}
		if err := e.svc.Sync(e.ctx, env.ID); err != nil {
			t.Fatal(err)
		}
		if got, _ := e.svc.Get(e.ctx, env.ID); got.Status != tc.want {
			t.Fatalf("%q: %s", tc.status, got.Status)
		}
	}
}

func TestSyncLockAndPurgeRetry(t *testing.T) {
	e := setup(t)
	env, _ := e.svc.Create(e.ctx, input())
	if _, ok, err := e.svc.claim(e.ctx, env.ID); !ok || err != nil {
		t.Fatalf("claim: %v", err)
	}
	if err := e.svc.Sync(e.ctx, env.ID); err != nil {
		t.Fatalf("locked sync must be a no-op: %v", err)
	}
	e.svc.release(e.ctx, env.ID)
	e.prov.failDelete = errors.New("down")
	if _, err := e.svc.Cancel(e.ctx, env.ID); err != nil {
		t.Fatal(err)
	}
	got, _ := e.svc.Get(e.ctx, env.ID)
	if got.ProviderDeleted {
		t.Fatal("delete failed but marked deleted")
	}
	if err := e.svc.SyncStale(e.ctx, time.Hour, 10); err == nil {
		t.Fatal("purge failure must be reported")
	}
	e.prov.failDelete = nil
	if err := e.svc.SyncStale(e.ctx, time.Hour, 10); err != nil {
		t.Fatal(err)
	}
	if got, _ = e.svc.Get(e.ctx, env.ID); !got.ProviderDeleted {
		t.Fatal("purge not retried")
	}
	if err := e.svc.SyncProvider(e.ctx, "unknown"); err != nil {
		t.Fatal(err)
	}
	if err := e.svc.SyncProvider(e.ctx, ""); err != nil {
		t.Fatal(err)
	}
}

func TestSyncProviderError(t *testing.T) {
	e := setup(t)
	env, _ := e.svc.Create(e.ctx, input())
	e.prov.failGet = problem.Unavailable("down")
	if err := e.svc.Sync(e.ctx, env.ID); err == nil {
		t.Fatal("provider error must fail")
	}
	if got, _ := e.svc.Get(e.ctx, env.ID); got.LockUntil != nil {
		t.Fatal("lock not released")
	}
}
