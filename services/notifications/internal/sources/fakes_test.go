package sources

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/twmb/franz-go/pkg/kgo"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/cloudevent"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/clients"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/dispatch"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/testenv"
)

var errDown = errors.New("down")

type fakeDispatcher struct {
	reqs []dispatch.Request
	err  error
}

func (f *fakeDispatcher) Dispatch(_ context.Context, r dispatch.Request) (dispatch.Result, error) {
	f.reqs = append(f.reqs, r)
	return dispatch.Result{Notifications: len(r.Users)}, f.err
}

type fakeHolders struct {
	users   map[string][]string
	targets []string
	err     error
}

func (f *fakeHolders) Of(_ context.Context, perm string, target arn.ARN, parents ...arn.ARN) ([]string, error) {
	t := perm + " " + target.String()
	for _, p := range parents {
		t += " " + p.String()
	}
	f.targets = append(f.targets, t)
	return f.users[perm], f.err
}

type fakeMisc struct {
	optIns   []string
	active   []string
	creators map[string]string
	erased   []string
	expiring []clients.Expiring
	err      error
}

func (f *fakeMisc) OptedIn(context.Context, string) ([]string, error) { return f.optIns, f.err }
func (f *fakeMisc) ActiveIDs(context.Context, int) ([]string, error)  { return f.active, f.err }
func (f *fakeMisc) Creator(_ context.Context, id string) (string, error) {
	return f.creators[id], f.err
}
func (f *fakeMisc) Erase(_ context.Context, id string) error {
	f.erased = append(f.erased, id)
	return f.err
}

func (f *fakeMisc) SetCreator(_ context.Context, id, user string) error {
	f.creators[id] = user
	return f.err
}

func (f *fakeMisc) ExpiringTrainings(context.Context, time.Duration, int) ([]clients.Expiring, error) {
	return f.expiring, f.err
}

func newHandler() (*Handler, *fakeDispatcher, *fakeHolders, *fakeMisc) {
	d, h, m := &fakeDispatcher{}, &fakeHolders{users: map[string][]string{}}, &fakeMisc{creators: map[string]string{}}
	return &Handler{Dispatcher: d, Holders: h, OptIns: m, Directory: m, Creators: m, Eraser: m, MaxBroadcast: 10, Log: testenv.Logger()}, d, h, m
}

// record builds a Kafka record carrying a CloudEvent.
func record(t *testing.T, typ, subject, site, actor string, data any) *kgo.Record {
	t.Helper()
	raw, _ := json.Marshal(data)
	ev := cloudevent.Event{SpecVersion: "1.0", ID: "ev-" + typ, Source: "test", Type: typ, Subject: subject, Site: site,
		Time: time.Date(2026, 10, 7, 10, 0, 0, 0, time.UTC), Data: raw}
	if actor != "" {
		ev.ActorKind, ev.ActorID = "user", actor
	}
	b, _ := json.Marshal(ev)
	return &kgo.Record{Topic: "t", Value: b}
}
