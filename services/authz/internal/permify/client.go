// Package permify wraps the Permify gRPC API: schema, checks and tuple synchronisation.
package permify

import (
	"context"
	"crypto/tls"
	"fmt"
	"sync"

	"buf.build/gen/go/permifyco/permify/grpc/go/base/v1/basev1grpc"
	basev1 "buf.build/gen/go/permifyco/permify/protocolbuffers/go/base/v1"
	permifygrpc "github.com/Permify/permify-go/grpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"

	"github.com/Atelier-Epita/intranet/services/authz/internal/schema"
)

// batchSize bounds the tuples sent per write.
const batchSize = 100

// Config holds the connection settings.
type Config struct {
	Endpoint string
	Tenant   string
	// APIKey is the optional Permify pre-shared key.
	APIKey string
	// TLS is nil for a clear connection.
	TLS *tls.Config
}

// Client talks to Permify.
type Client struct {
	api    *permifygrpc.Client
	conn   *grpc.ClientConn
	tenant string

	mu            sync.RWMutex
	schemaVersion string
	snapToken     string
}

type bearer string

func (b bearer) GetRequestMetadata(context.Context, ...string) (map[string]string, error) {
	return map[string]string{"authorization": "Bearer " + string(b)}, nil
}

func (bearer) RequireTransportSecurity() bool { return false }

// Dial connects to Permify.
func Dial(cfg Config) (*Client, error) {
	creds := insecure.NewCredentials()
	if cfg.TLS != nil {
		creds = credentials.NewTLS(cfg.TLS)
	}
	opts := []grpc.DialOption{grpc.WithTransportCredentials(creds)}
	if cfg.APIKey != "" {
		opts = append(opts, grpc.WithPerRPCCredentials(bearer(cfg.APIKey)))
	}
	conn, err := grpc.NewClient(cfg.Endpoint, opts...)
	if err != nil {
		return nil, fmt.Errorf("permify: dial: %w", err)
	}
	// Same clients as permifygrpc.NewClient, on a connection we can close.
	api := &permifygrpc.Client{
		Permission: basev1grpc.NewPermissionClient(conn), Schema: basev1grpc.NewSchemaClient(conn),
		Data: basev1grpc.NewDataClient(conn), Tenancy: basev1grpc.NewTenancyClient(conn),
	}
	return &Client{api: api, conn: conn, tenant: cfg.Tenant}, nil
}

// Close releases the connection.
func (c *Client) Close() error { return c.conn.Close() }

// EnsureTenant creates the tenant when it does not exist yet.
func (c *Client) EnsureTenant(ctx context.Context) error {
	_, err := c.api.Tenancy.Create(ctx, &basev1.TenantCreateRequest{Id: c.tenant, Name: c.tenant})
	if err == nil || status.Code(err) == codes.AlreadyExists {
		return nil
	}
	if s, ok := status.FromError(err); ok && s.Message() == basev1.ErrorCode_ERROR_CODE_UNIQUE_CONSTRAINT.String() {
		return nil
	}
	return fmt.Errorf("permify: create tenant: %w", err)
}

// WriteSchema writes the schema and uses its version for later calls.
func (c *Client) WriteSchema(ctx context.Context, s string) error {
	res, err := c.api.Schema.Write(ctx, &basev1.SchemaWriteRequest{TenantId: c.tenant, Schema: s})
	if err != nil {
		return fmt.Errorf("permify: write schema: %w", err)
	}
	c.mu.Lock()
	c.schemaVersion = res.GetSchemaVersion()
	c.mu.Unlock()
	return nil
}

// Ping checks that Permify answers.
func (c *Client) Ping(ctx context.Context) error {
	_, err := c.api.Schema.List(ctx, &basev1.SchemaListRequest{TenantId: c.tenant, PageSize: 1})
	return err
}

func (c *Client) versions() (string, string) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.schemaVersion, c.snapToken
}

func (c *Client) setSnap(token string) {
	if token == "" {
		return
	}
	c.mu.Lock()
	c.snapToken = token
	c.mu.Unlock()
}

// Check evaluates q for subject with extra contextual tuples.
func (c *Client) Check(ctx context.Context, q schema.Query, subject schema.Subject, extra ...schema.Tuple) (bool, error) {
	sv, snap := c.versions()
	res, err := c.api.Permission.Check(ctx, &basev1.PermissionCheckRequest{
		TenantId:   c.tenant,
		Metadata:   &basev1.PermissionCheckRequestMetadata{SchemaVersion: sv, SnapToken: snap, Depth: 20},
		Entity:     &basev1.Entity{Type: q.Entity.Type, Id: q.Entity.ID},
		Permission: q.Permission,
		Subject:    toSubject(subject),
		Context:    &basev1.Context{Tuples: toTuples(append(append([]schema.Tuple(nil), q.Context...), extra...))},
	})
	if err != nil {
		return false, fmt.Errorf("permify: check: %w", err)
	}
	return res.GetCan() == basev1.CheckResult_CHECK_RESULT_ALLOWED, nil
}

// Apply writes add and deletes del.
func (c *Client) Apply(ctx context.Context, add, del []schema.Tuple) error {
	sv, _ := c.versions()
	for start := 0; start < len(add); start += batchSize {
		batch := add[start:min(start+batchSize, len(add))]
		res, err := c.api.Data.Write(ctx, &basev1.DataWriteRequest{
			TenantId: c.tenant, Metadata: &basev1.DataWriteRequestMetadata{SchemaVersion: sv}, Tuples: toTuples(batch),
		})
		if err != nil {
			return fmt.Errorf("permify: write: %w", err)
		}
		c.setSnap(res.GetSnapToken())
	}
	for _, t := range del {
		f := &basev1.TupleFilter{
			Entity:   &basev1.EntityFilter{Type: t.Entity.Type, Ids: []string{t.Entity.ID}},
			Relation: t.Relation,
			Subject:  &basev1.SubjectFilter{Type: t.Subject.Type, Ids: []string{t.Subject.ID}, Relation: t.Subject.Relation},
		}
		res, err := c.api.Data.Delete(ctx, &basev1.DataDeleteRequest{
			TenantId: c.tenant, TupleFilter: f, AttributeFilter: &basev1.AttributeFilter{},
		})
		if err != nil {
			return fmt.Errorf("permify: delete: %w", err)
		}
		c.setSnap(res.GetSnapToken())
	}
	return nil
}

// Read returns every tuple whose entity has the given type.
func (c *Client) Read(ctx context.Context, entityType string) ([]schema.Tuple, error) {
	var out []schema.Tuple
	token := ""
	for {
		res, err := c.api.Data.ReadRelationships(ctx, &basev1.RelationshipReadRequest{
			TenantId: c.tenant, Metadata: &basev1.RelationshipReadRequestMetadata{},
			Filter:   &basev1.TupleFilter{Entity: &basev1.EntityFilter{Type: entityType}},
			PageSize: 100, ContinuousToken: token,
		})
		if err != nil {
			return nil, fmt.Errorf("permify: read %s: %w", entityType, err)
		}
		for _, t := range res.GetTuples() {
			out = append(out, schema.Tuple{
				Entity:   schema.Node{Type: t.GetEntity().GetType(), ID: t.GetEntity().GetId()},
				Relation: t.GetRelation(),
				Subject:  schema.Subject{Type: t.GetSubject().GetType(), ID: t.GetSubject().GetId(), Relation: t.GetSubject().GetRelation()},
			})
		}
		if token = res.GetContinuousToken(); token == "" || len(res.GetTuples()) == 0 {
			return out, nil
		}
	}
}

// Reconcile makes Permify hold exactly want, returning the number of tuples added and deleted.
func (c *Client) Reconcile(ctx context.Context, want []schema.Tuple) (int, int, error) {
	var have []schema.Tuple
	for _, et := range append(schema.EntityTypes(), schema.RetiredTypes()...) {
		ts, err := c.Read(ctx, et)
		if err != nil {
			return 0, 0, err
		}
		have = append(have, ts...)
	}
	add, del := schema.Diff(have, want)
	return len(add), len(del), c.Apply(ctx, add, del)
}

func toSubject(s schema.Subject) *basev1.Subject {
	return &basev1.Subject{Type: s.Type, Id: s.ID, Relation: s.Relation}
}

func toTuples(ts []schema.Tuple) []*basev1.Tuple {
	out := make([]*basev1.Tuple, len(ts))
	for i, t := range ts {
		out[i] = &basev1.Tuple{
			Entity: &basev1.Entity{Type: t.Entity.Type, Id: t.Entity.ID}, Relation: t.Relation, Subject: toSubject(t.Subject),
		}
	}
	return out
}
