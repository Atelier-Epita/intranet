package store

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/codenotary/immudb/pkg/api/schema"
	"github.com/testcontainers/testcontainers-go"
	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
)

func record(t *testing.T, s *Store) audit.Record {
	t.Helper()
	r := audit.Record{ID: ids.New(), Time: time.Now().UTC().Truncate(time.Microsecond), Service: "members",
		Action: "members.member.update", Outcome: audit.Success, ActorID: ids.New(), IP: "192.0.2.7"}
	if err := s.Insert(context.Background(), r); err != nil {
		t.Fatal(err)
	}
	return r
}

// TestVerifiedState: the state outlives the process, so that a restarted service still notices that immudb
// changed its history or was replaced.
func TestVerifiedState(t *testing.T) {
	ctx := context.Background()
	o := server(t)
	s := connect(t, o)
	r := record(t, s)
	if _, _, err := s.Get(ctx, r.ID); err != nil {
		t.Fatal(err)
	}
	saved, found, err := mongox.Get[verifiedState](ctx, s.state.coll, mongox.ByID(o.Database))
	if err != nil || !found || saved.TxID == 0 || saved.Server == "" {
		t.Fatalf("state: %+v %v", saved, err)
	}
	// An older state never replaces a newer one.
	if err := s.state.Set(saved.Server, o.Database, &schema.ImmutableState{TxId: 1, TxHash: []byte("old")}); err != nil {
		t.Fatal(err)
	}
	if st, err := s.state.Get(saved.Server, o.Database); err != nil || int64(st.GetTxId()) != saved.TxID {
		t.Fatalf("state went back: %+v %v", st, err)
	}

	set := func(key string, v any) {
		t.Helper()
		if _, err := s.state.coll.UpdateByID(ctx, o.Database, bson.D{{Key: "$set", Value: bson.D{{Key: key, Value: v}}}}); err != nil {
			t.Fatal(err)
		}
	}
	// Seen from a new process, the history of immudb no longer contains the verified transaction.
	set("tx_hash", bytes.Repeat([]byte{1}, 32))
	again := connect(t, o)
	if _, found, err := again.Get(ctx, r.ID); err == nil || !found {
		t.Fatalf("rewritten history accepted: %v", err)
	}
	set("tx_hash", saved.TxHash)
	if _, _, err := again.Get(ctx, r.ID); err != nil {
		t.Fatal(err)
	}
	set("server", "another")
	if _, err := Open(ctx, o); !errors.Is(err, errOtherServer) {
		t.Fatalf("replaced server: %v", err)
	}
}

// TestAddresses: immudb never holds the address of an actor, which expires.
func TestAddresses(t *testing.T) {
	ctx := context.Background()
	s := open(t)
	r := record(t, s)
	res, err := s.c.SQLQuery(ctx, "SELECT ip FROM audit_records WHERE id = @id", map[string]any{"id": r.ID}, false) //nolint:staticcheck // see Store
	if err != nil || len(res.Rows) != 1 || res.Rows[0].Values[0].GetS() != "" {
		t.Fatalf("address in immudb: %+v %v", res, err)
	}
	ip := func() string {
		t.Helper()
		got, found, err := s.Get(ctx, r.ID)
		list, lerr := s.Query(ctx, Filter{ActorID: r.ActorID}, 10)
		if err != nil || lerr != nil || !found || len(list) != 1 || list[0].IP != got.IP {
			t.Fatalf("read: %+v %+v %v %v", got, list, err, lerr)
		}
		return got.IP
	}
	if got := ip(); got != r.IP {
		t.Fatalf("address %q", got)
	}
	stored, _, err := mongox.Get[recordIP](ctx, s.ips.coll, mongox.ByID(r.ID))
	if err != nil || !stored.ExpiresAt.Equal(r.Time.Add(s.o.IPRetention).Truncate(time.Millisecond)) {
		t.Fatalf("expiry: %+v %v", stored, err)
	}
	if _, err := s.ips.coll.DeleteOne(ctx, mongox.ByID(r.ID)); err != nil { // as the TTL index does
		t.Fatal(err)
	}
	if got := ip(); got != "" {
		t.Fatalf("expired address %q", got)
	}
	// A record replayed after its retention does not bring its address back.
	old := r
	old.ID, old.ActorID, old.Time = ids.New(), ids.New(), time.Now().Add(-2*s.o.IPRetention)
	if err := s.Insert(ctx, old); err != nil {
		t.Fatal(err)
	}
	if _, found, _ := mongox.Get[recordIP](ctx, s.ips.coll, mongox.ByID(old.ID)); found {
		t.Fatal("expired address stored")
	}
	// Records written before keep the address immudb holds.
	if _, err := s.c.SQLExec(ctx, "UPDATE audit_records SET ip = '192.0.2.8' WHERE id = @id", map[string]any{"id": r.ID}); err != nil {
		t.Fatal(err)
	}
	if got := ip(); got != "192.0.2.8" {
		t.Fatalf("older record: %q", got)
	}
}

// TestServerSignature: with a public key, only the immudb holding the private key is accepted.
func TestServerSignature(t *testing.T) {
	ctx := context.Background()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	other, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	der, _ := x509.MarshalECPrivateKey(key)
	o := server(t, testcontainers.ContainerFile{
		Reader:            bytes.NewReader(pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: der})),
		ContainerFilePath: "/tmp/signing.key", FileMode: 0o644,
	})
	o.PublicKey = &key.PublicKey
	s := connect(t, o)
	r := record(t, s)
	if _, _, err := s.Get(ctx, r.ID); err != nil {
		t.Fatal(err)
	}
	// The key is still checked in the next session.
	if err := s.reopen(ctx, s.c.GetSessionID()); err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.Get(ctx, r.ID); err != nil {
		t.Fatal(err)
	}
	s.c.WithServerSigningPubKey(&other.PublicKey)
	if _, _, err := s.Get(ctx, r.ID); err == nil {
		t.Fatal("signature of another key accepted")
	}
	if err := s.state.coll.Drop(ctx); err != nil {
		t.Fatal(err)
	}
	o.PublicKey = &other.PublicKey
	if _, err := Open(ctx, o); err == nil {
		t.Fatal("first state of another key accepted")
	}
}

func TestParsePublicKey(t *testing.T) {
	key, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	der, _ := x509.MarshalPKIXPublicKey(&key.PublicKey)
	block := string(pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: der}))
	file := filepath.Join(t.TempDir(), "key.pem")
	if err := os.WriteFile(file, []byte(block), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, v := range []string{block, file} {
		if k, err := ParsePublicKey(v); err != nil || !k.Equal(&key.PublicKey) {
			t.Errorf("%v %v", k, err)
		}
	}
	if k, err := ParsePublicKey(""); k != nil || err != nil {
		t.Errorf("empty: %v %v", k, err)
	}
	for _, v := range []string{"/nope", "-----BEGIN nothing", "-----BEGIN PUBLIC KEY-----\nAAAA\n-----END PUBLIC KEY-----\n"} {
		if _, err := ParsePublicKey(v); err == nil {
			t.Errorf("%q accepted", v)
		}
	}
}
