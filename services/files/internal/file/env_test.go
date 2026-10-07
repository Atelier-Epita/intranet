package file

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/mongox/mongotest"
	"github.com/Atelier-Epita/intranet/pkg/outbox"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/files/internal/media"
	"github.com/Atelier-Epita/intranet/services/files/internal/storage"
	"github.com/Atelier-Epita/intranet/services/files/internal/store"
)

const (
	user  = "00000000-0000-4000-8000-000000000002"
	item  = "atl:inventory:paris:item/01JAAAAAAAAAAAAAAAAAAAAAAA"
	proj  = "atl:projects:paris:project/01JBBBBBBBBBBBBBBBBBBBBBBB"
	ttl   = 5 * time.Minute
	delay = 24 * time.Hour
)

var errBoom = errors.New("boom")

type blob struct {
	obj  storage.Object
	data []byte
}

// memBlobs is an in-memory Blobs with failure injection.
type memBlobs struct {
	mu                               sync.Mutex
	objects                          map[string]blob
	failPut, failDelete, failPresign error
	putCalls                         int
	failPutAfter                     int
}

func (m *memBlobs) Put(_ context.Context, o storage.Object, data []byte) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.putCalls++
	if m.failPut != nil && m.putCalls > m.failPutAfter {
		return m.failPut
	}
	m.objects[o.Key] = blob{obj: o, data: data}
	return nil
}

func (m *memBlobs) Delete(_ context.Context, key string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.failDelete != nil {
		return m.failDelete
	}
	delete(m.objects, key)
	return nil
}

func (m *memBlobs) PresignGet(_ context.Context, o storage.Object, ttl time.Duration) (string, error) {
	if m.failPresign != nil {
		return "", m.failPresign
	}
	return "https://s3.test/" + o.Key + "?ttl=" + ttl.String(), nil
}

func (m *memBlobs) count() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.objects)
}

type check struct {
	perm    string
	target  string
	parents []string
}

// fakeAuthz allows the listed permissions and records checks.
type fakeAuthz struct {
	mu     sync.Mutex
	allow  map[string]bool
	checks []check
}

func (f *fakeAuthz) Check(_ context.Context, perm string, target arn.ARN, parents ...arn.ARN) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	c := check{perm: perm, target: target.String()}
	for _, p := range parents {
		c.parents = append(c.parents, p.String())
	}
	f.checks = append(f.checks, c)
	if f.allow[perm] {
		return nil
	}
	return problem.Forbidden("permission denied")
}

func (f *fakeAuthz) last() check {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.checks[len(f.checks)-1]
}

type env struct {
	svc   *Service
	blobs *memBlobs
	authz *fakeAuthz
	now   time.Time
}

func newEnv(t *testing.T) *env {
	t.Helper()
	client, db := mongotest.Start(t)
	st := store.New(client, db)
	if err := st.EnsureIndexes(context.Background()); err != nil {
		t.Fatal(err)
	}
	e := &env{
		blobs: &memBlobs{objects: map[string]blob{}},
		authz: &fakeAuthz{allow: map[string]bool{
			"inventory.item.read": true, "inventory.item.update": true, "projects.file.read": true,
			"projects.file.write": true, "members.member.read": true, "members.member.update": true,
		}},
		now: time.Date(2026, 10, 6, 12, 0, 0, 0, time.UTC),
	}
	e.svc = &Service{
		Store: st, Blobs: e.blobs, Authz: e.authz, MaxBytes: 1 << 20, URLTTL: ttl, PurgeDelay: delay,
		Limits: media.Limits{MaxDimension: 64, ThumbDimension: 16, MaxPixels: 1 << 20},
		Now:    func() time.Time { return e.now },
	}
	return e
}

func asUser() context.Context {
	return principal.WithContext(context.Background(), principal.Principal{ID: user, Kind: principal.KindUser})
}

// outboxCount counts outbox messages of a topic.
func (e *env) outboxCount(t *testing.T, topic string) int {
	t.Helper()
	n, err := e.svc.Store.DB.Collection(outbox.Collection).CountDocuments(context.Background(), bson.D{{Key: "topic", Value: topic}})
	if err != nil {
		t.Fatal(err)
	}
	return int(n)
}

func wantStatus(t *testing.T, err error, status int) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected status %d, got nil", status)
	}
	if got := problem.From(err).Status; got != status {
		t.Fatalf("status %d (%v), want %d", got, err, status)
	}
}
