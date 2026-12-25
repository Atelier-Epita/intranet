package store

import (
	"context"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/mongox/mongotest"
	"github.com/Atelier-Epita/intranet/pkg/principal"
)

func open(t *testing.T) *Store {
	t.Helper()
	return connect(t, server(t))
}

// server returns the options to reach immudb, started with a signing key when files holds one, or the one of IMMUDB_TEST_ADDRESS.
func server(t *testing.T, files ...testcontainers.ContainerFile) Options {
	t.Helper()
	if testing.Short() {
		t.Skip("integration test")
	}
	ctx := context.Background()
	_, db := mongotest.Start(t)
	o := Options{Address: "localhost", Port: 3322, User: "immudb", Password: "immudb", Database: "defaultdb",
		DB: db, IPRetention: 24 * time.Hour}
	if addr := os.Getenv("IMMUDB_TEST_ADDRESS"); addr != "" && len(files) == 0 {
		o.Address, o.Password = addr, os.Getenv("IMMUDB_TEST_PASSWORD")
		o.Port, _ = strconv.Atoi(os.Getenv("IMMUDB_TEST_PORT"))
	} else {
		var cmd []string
		for _, f := range files {
			cmd = append(cmd, "--signingKey="+f.ContainerFilePath)
		}
		c, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
			ContainerRequest: testcontainers.ContainerRequest{
				Image: "codenotary/immudb:1.11.2", ExposedPorts: []string{"3322/tcp"}, Files: files, Cmd: cmd,
				WaitingFor: wait.ForListeningPort("3322/tcp").WithStartupTimeout(time.Minute),
			},
			Started: true,
		})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = c.Terminate(context.Background()) })
		host, _ := c.Host(ctx)
		port, _ := c.MappedPort(ctx, "3322/tcp")
		o.Address, o.Port = host, int(port.Num())
	}
	return o
}

// connect opens a store once immudb accepts sessions.
func connect(t *testing.T, o Options) *Store {
	t.Helper()
	ctx := context.Background()
	var s *Store
	var err error
	for range 20 { // immudb accepts connections slightly before sessions
		if s, err = Open(ctx, o); err == nil {
			break
		}
		time.Sleep(500 * time.Millisecond)
	}
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close(context.Background()) })
	return s
}

func TestStore(t *testing.T) {
	s := open(t)
	ctx := context.Background()
	actor := ids.New()
	base := time.Now().UTC().Truncate(time.Microsecond)
	var recs []audit.Record
	for i := range 3 {
		recs = append(recs, audit.Record{
			ID: ids.New(), Time: base.Add(time.Duration(i) * time.Second), Service: "members", Action: "members.member.update",
			Resource: "atl:members:*:member/" + actor, Outcome: audit.Success, ActorKind: principal.KindUser, ActorID: actor,
			IP: "10.0.0.1", Refs: map[string]string{"n": strconv.Itoa(i)},
		})
	}
	for _, r := range recs {
		if err := s.Insert(ctx, r); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.Insert(ctx, recs[0]); err != nil {
		t.Fatalf("idempotent insert: %v", err)
	}
	if err := s.Ping(ctx); err != nil {
		t.Fatal(err)
	}

	got, err := s.Query(ctx, Filter{ActorID: actor}, 2)
	if err != nil || len(got) != 2 || got[0].ID != recs[2].ID {
		t.Fatalf("query: %v %+v", err, got)
	}
	next, err := s.Query(ctx, Filter{ActorID: actor, Before: got[1].ID}, 2)
	if err != nil || len(next) != 1 || next[0].ID != recs[0].ID || next[0].Refs["n"] != "0" {
		t.Fatalf("page 2: %v %+v", err, next)
	}
	byRes, err := s.Query(ctx, Filter{Resource: recs[0].Resource, Action: "members.member.update", From: base, To: base.Add(time.Second)}, 10)
	if err != nil || len(byRes) != 1 {
		t.Fatalf("filters: %v %d", err, len(byRes))
	}
	if all, err := s.Query(ctx, Filter{Action: "members.member.update"}, 10); err != nil || len(all) < 3 {
		t.Fatalf("by action: %v %d", err, len(all))
	}

	r, found, err := s.Get(ctx, recs[1].ID)
	if err != nil || !found || r.ActorID != actor || !r.Time.Equal(recs[1].Time) || r.ActorKind != principal.KindUser {
		t.Fatalf("get: %v %v %+v", err, found, r)
	}
	if _, found, err := s.Get(ctx, "missing"); found || err != nil {
		t.Fatalf("missing: %v %v", found, err)
	}
}
