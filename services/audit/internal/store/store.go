// Package store persists audit records in immudb (SQL, tamper-evident).
package store

import (
	"context"
	"crypto/ecdsa"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/codenotary/immudb/pkg/api/schema"
	immu "github.com/codenotary/immudb/pkg/client"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/principal"
)

const table = "audit_records"

var ddl = []string{
	`CREATE TABLE IF NOT EXISTS audit_records (
		id VARCHAR[32], time TIMESTAMP, service VARCHAR[32], action VARCHAR[96], resource VARCHAR[256],
		outcome VARCHAR[16], actor_kind VARCHAR[16], actor_id VARCHAR[64], owner_kind VARCHAR[16],
		owner_id VARCHAR[64], admin_mode BOOLEAN, ip VARCHAR[64], request_id VARCHAR[64],
		trace_id VARCHAR[32], refs VARCHAR[2048], PRIMARY KEY id)`,
	`CREATE INDEX IF NOT EXISTS ON audit_records(actor_id)`,
	`CREATE INDEX IF NOT EXISTS ON audit_records(resource)`,
	`CREATE INDEX IF NOT EXISTS ON audit_records(action)`,
	`CREATE INDEX IF NOT EXISTS ON audit_records(owner_id)`,
}

const columns = "id, time, service, action, resource, outcome, actor_kind, actor_id, owner_kind, owner_id, admin_mode, ip, request_id, trace_id, refs"

// Store reads and writes audit records.
// It uses the deprecated SQLQuery on purpose: VerifyRow needs the *schema.Row it returns.
type Store struct {
	c     immu.ImmuClient
	o     Options
	state *stateCache
	ips   ips
	mu    sync.RWMutex // held exclusively while the session is reopened
}

// Options configure the immudb connection.
type Options struct {
	Address, User, Password, Database string
	Port                              int
	// TLS is nil for a clear connection.
	TLS *tls.Config
	// PublicKey verifies the signature of the server on its state, nil to skip it.
	PublicKey *ecdsa.PublicKey
	// DB holds the verified state of immudb and the addresses of the records, kept for IPRetention.
	DB          *mongo.Database
	IPRetention time.Duration
	// Logger reports session reopenings; defaults to slog.Default().
	Logger *slog.Logger
}

// Open connects to immudb and ensures the schema.
func Open(ctx context.Context, o Options) (*Store, error) {
	if o.Logger == nil {
		o.Logger = slog.Default()
	}
	opts := immu.DefaultOptions().WithAddress(o.Address).WithPort(o.Port)
	if o.TLS != nil {
		opts = opts.WithDialOptions([]grpc.DialOption{grpc.WithTransportCredentials(credentials.NewTLS(o.TLS))})
	}
	s := &Store{
		c: immu.NewClient().WithOptions(opts), o: o, state: &stateCache{coll: o.DB.Collection("immudb_state")},
		ips: ips{coll: o.DB.Collection("record_ips"), keep: o.IPRetention},
	}
	if err := s.ips.ensureIndexes(ctx); err != nil {
		return nil, err
	}
	if err := s.open(ctx); err != nil {
		return nil, err
	}
	for _, q := range ddl {
		if _, err := s.c.SQLExec(ctx, q, nil); err != nil {
			_ = s.c.CloseSession(ctx)
			return nil, fmt.Errorf("store: schema: %w", err)
		}
	}
	return s, nil
}

// Close ends the session.
func (s *Store) Close(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.c.CloseSession(ctx)
}

// Ping checks the session is alive.
func (s *Store) Ping(ctx context.Context) error {
	return s.call(ctx, func(c immu.ImmuClient) error {
		_, err := c.SQLQuery(ctx, "SELECT id FROM audit_records LIMIT 1", nil, false) //nolint:staticcheck // see Store
		return err
	})
}

// Insert stores r, its address apart; inserting an existing ID is a no-op (idempotent replays).
func (s *Store) Insert(ctx context.Context, r audit.Record) error {
	if err := s.ips.put(ctx, r); err != nil {
		return err
	}
	refs := ""
	if len(r.Refs) > 0 {
		b, _ := json.Marshal(r.Refs)
		refs = string(b)
	}
	err := s.call(ctx, func(c immu.ImmuClient) error {
		_, err := c.SQLExec(ctx, `INSERT INTO audit_records(`+columns+`) VALUES (@id, @time, @service, @action,
		@resource, @outcome, @actor_kind, @actor_id, @owner_kind, @owner_id, @admin_mode, @ip, @request_id,
		@trace_id, @refs) ON CONFLICT DO NOTHING`, map[string]any{
			"id": r.ID, "time": r.Time.UTC(), "service": r.Service, "action": r.Action, "resource": r.Resource,
			"outcome": string(r.Outcome), "actor_kind": string(r.ActorKind), "actor_id": r.ActorID,
			"owner_kind": r.OwnerKind, "owner_id": r.OwnerID, "admin_mode": r.AdminMode, "ip": "",
			"request_id": r.RequestID, "trace_id": r.TraceID, "refs": refs,
		})
		return err
	})
	if err != nil {
		return fmt.Errorf("store: insert: %w", err)
	}
	return nil
}

// Filter narrows a query. Empty fields are ignored.
type Filter struct {
	ActorID  string
	OwnerID  string // of the API key used
	Resource string
	Action   string
	From, To time.Time
	Before   string // cursor: only IDs lower than this one
}

// Query returns up to limit records, newest first.
func (s *Store) Query(ctx context.Context, f Filter, limit int) ([]audit.Record, error) {
	var where []string
	params := map[string]any{"limit": limit}
	index := ""
	add := func(cond, key string, v any) {
		where = append(where, cond)
		params[key] = v
	}
	// The first equality filter picks the index.
	for _, eq := range []struct{ column, value string }{
		{"actor_id", f.ActorID}, {"owner_id", f.OwnerID}, {"resource", f.Resource}, {"action", f.Action},
	} {
		if eq.value == "" {
			continue
		}
		if index == "" {
			index = " USE INDEX ON (" + eq.column + ")"
		}
		add(eq.column+" = @"+eq.column, eq.column, eq.value)
	}
	if !f.From.IsZero() {
		add("time >= @from", "from", f.From.UTC())
	}
	if !f.To.IsZero() {
		add("time < @to", "to", f.To.UTC())
	}
	if f.Before != "" {
		add("id < @before", "before", f.Before)
	}
	q := "SELECT " + columns + " FROM " + table + index
	if len(where) > 0 {
		q += " WHERE " + strings.Join(where, " AND ")
	}
	q += " ORDER BY id DESC LIMIT @limit"
	var res *schema.SQLQueryResult
	err := s.call(ctx, func(c immu.ImmuClient) (err error) {
		res, err = c.SQLQuery(ctx, q, params, false) //nolint:staticcheck // see Store
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("store: query: %w", err)
	}
	out := make([]audit.Record, 0, len(res.Rows))
	for _, row := range res.Rows {
		out = append(out, decode(row))
	}
	return out, s.ips.fill(ctx, out)
}

// Get returns a record and verifies it cryptographically against the server state. Its address, which
// immudb does not hold, is not covered.
func (s *Store) Get(ctx context.Context, id string) (audit.Record, bool, error) {
	var res *schema.SQLQueryResult
	err := s.call(ctx, func(c immu.ImmuClient) (err error) {
		res, err = c.SQLQuery(ctx, "SELECT "+columns+" FROM "+table+" WHERE id = @id", map[string]any{"id": id}, false) //nolint:staticcheck // see Store
		return err
	})
	if err != nil {
		return audit.Record{}, false, fmt.Errorf("store: get: %w", err)
	}
	if len(res.Rows) == 0 {
		return audit.Record{}, false, nil
	}
	row := res.Rows[0]
	err = s.call(ctx, func(c immu.ImmuClient) error {
		return c.VerifyRow(ctx, row, table, []*schema.SQLValue{{Value: &schema.SQLValue_S{S: id}}})
	})
	if err != nil {
		return audit.Record{}, true, fmt.Errorf("store: verification failed: %w", err)
	}
	recs := []audit.Record{decode(row)}
	if err := s.ips.fill(ctx, recs); err != nil {
		return audit.Record{}, false, err
	}
	return recs[0], true, nil
}

func decode(row *schema.Row) audit.Record {
	v := row.Values
	str := func(i int) string { return v[i].GetS() }
	r := audit.Record{
		ID: str(0), Time: time.UnixMicro(v[1].GetTs()).UTC(), Service: str(2), Action: str(3), Resource: str(4),
		Outcome: audit.Outcome(str(5)), ActorKind: principal.Kind(str(6)), ActorID: str(7), OwnerKind: str(8), OwnerID: str(9),
		AdminMode: v[10].GetB(), IP: str(11), RequestID: str(12), TraceID: str(13),
	}
	if refs := str(14); refs != "" {
		_ = json.Unmarshal([]byte(refs), &r.Refs)
	}
	return r
}
