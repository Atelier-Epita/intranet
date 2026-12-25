package store

import (
	"context"
	"crypto/ecdsa"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/codenotary/immudb/pkg/api/schema"
	"github.com/codenotary/immudb/pkg/client/cache"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/mongox"
)

// stateTimeout bounds the reads and writes of the verified state: the immudb client gives no context.
const stateTimeout = 10 * time.Second

// verifiedState is the last state of an immudb database proven consistent with the previous ones.
type verifiedState struct {
	DB     string `bson:"_id"`
	Server string `bson:"server"`
	TxID   int64  `bson:"tx_id"`
	TxHash []byte `bson:"tx_hash"`
}

// stateCache keeps the verified states in MongoDB, so that a restart does not trust whatever immudb then
// answers. There is one state per database: another server under the same name is refused.
type stateCache struct {
	coll *mongo.Collection
	mu   sync.Mutex
}

var _ cache.Cache = (*stateCache)(nil)

// Get implements cache.Cache.
func (s *stateCache) Get(server, db string) (*schema.ImmutableState, error) {
	ctx, cancel := context.WithTimeout(context.Background(), stateTimeout)
	defer cancel()
	v, found, err := mongox.Get[verifiedState](ctx, mongox.Primary(s.coll), mongox.ByID(db))
	switch {
	case err != nil:
		return nil, fmt.Errorf("store: verified state: %w", err)
	case !found:
		return nil, cache.ErrPrevStateNotFound
	case v.Server != server:
		return nil, cache.ErrServerIdentityValidationFailed
	}
	return &schema.ImmutableState{Db: db, TxId: uint64(v.TxID), TxHash: v.TxHash}, nil //nolint:gosec // written by Set
}

// Set implements cache.Cache. The state never goes back, whatever the order of the replicas.
func (s *stateCache) Set(server, db string, st *schema.ImmutableState) error {
	ctx, cancel := context.WithTimeout(context.Background(), stateTimeout)
	defer cancel()
	id := int64(st.GetTxId()) //nolint:gosec // a transaction counter
	_, err := s.coll.UpdateOne(ctx,
		bson.D{{Key: "_id", Value: db}, {Key: "server", Value: server}, {Key: "tx_id", Value: bson.D{{Key: "$lte", Value: id}}}},
		bson.D{{Key: "$set", Value: bson.D{{Key: "tx_id", Value: id}, {Key: "tx_hash", Value: st.GetTxHash()}}}},
		options.UpdateOne().SetUpsert(true))
	if err != nil && !mongox.IsDuplicate(err) { // duplicate: a newer state is stored
		return fmt.Errorf("store: verified state: %w", err)
	}
	return nil
}

// Lock implements cache.Cache; Unlock releases it.
func (s *stateCache) Lock(string) error {
	s.mu.Lock()
	return nil // nosemgrep: missing-unlock-before-return
}

// Unlock implements cache.Cache.
func (s *stateCache) Unlock() error {
	s.mu.Unlock()
	return nil
}

// ServerIdentityCheck implements cache.Cache: Get compares the server with the stored one.
func (s *stateCache) ServerIdentityCheck(string, string) error { return nil }

// ParsePublicKey returns the ECDSA public key in v, a PEM block or the path of its file; nil when v is empty.
func ParsePublicKey(v string) (*ecdsa.PublicKey, error) {
	if v == "" {
		return nil, nil
	}
	raw := []byte(v)
	if !strings.Contains(v, "-----BEGIN") {
		var err error
		if raw, err = os.ReadFile(v); err != nil { //nolint:gosec // path from the deployment settings
			return nil, fmt.Errorf("store: immudb public key: %w", err)
		}
	}
	block, _ := pem.Decode(raw)
	if block == nil {
		return nil, errors.New("store: immudb public key: no PEM block")
	}
	key, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("store: immudb public key: %w", err)
	}
	ec, ok := key.(*ecdsa.PublicKey)
	if !ok {
		return nil, errors.New("store: immudb public key: not an ECDSA key")
	}
	return ec, nil
}
