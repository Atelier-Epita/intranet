package cryptox

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/Atelier-Epita/intranet/pkg/mongox"
)

// ErrShredded is returned when the subject key was destroyed.
var ErrShredded = errors.New("cryptox: subject key destroyed")

const (
	sealedPrefix = "v1:"
	cacheTTL     = 5 * time.Minute
)

type dataKey struct {
	Subject   string    `bson:"_id"`
	Wrapped   []byte    `bson:"wrapped"`
	KEKID     string    `bson:"kek_id"`
	CreatedAt time.Time `bson:"created_at"`
}

type cached struct {
	dek     []byte
	expires time.Time
}

// Keyring stores wrapped per-subject DEKs in MongoDB.
type Keyring struct {
	coll  *mongo.Collection
	kek   KEK
	mu    sync.Mutex
	cache map[string]cached
}

// NewKeyring returns a keyring using the "data_keys" collection of db.
func NewKeyring(db *mongo.Database, kek KEK) *Keyring {
	return &Keyring{coll: mongox.Primary(db.Collection("data_keys")), kek: kek, cache: map[string]cached{}}
}

// Seal encrypts plaintext for subject, creating its key if needed.
func (k *Keyring) Seal(ctx context.Context, subject string, plaintext []byte) (string, error) {
	dek, err := k.dek(ctx, subject, true)
	if err != nil {
		return "", err
	}
	aead, err := newGCM(dek)
	if err != nil {
		return "", err
	}
	ct, err := seal(aead, plaintext, []byte(subject))
	if err != nil {
		return "", err
	}
	return sealedPrefix + base64.RawStdEncoding.EncodeToString(ct), nil
}

// SealString is Seal for strings; empty strings stay empty.
func (k *Keyring) SealString(ctx context.Context, subject, s string) (string, error) {
	if s == "" {
		return "", nil
	}
	return k.Seal(ctx, subject, []byte(s))
}

// Open decrypts a value sealed for subject.
func (k *Keyring) Open(ctx context.Context, subject, sealed string) ([]byte, error) {
	raw, ok := strings.CutPrefix(sealed, sealedPrefix)
	if !ok {
		return nil, ErrCorrupted
	}
	ct, err := base64.RawStdEncoding.DecodeString(raw)
	if err != nil {
		return nil, ErrCorrupted
	}
	dek, err := k.dek(ctx, subject, false)
	if err != nil {
		return nil, err
	}
	aead, err := newGCM(dek)
	if err != nil {
		return nil, err
	}
	return open(aead, ct, []byte(subject))
}

// OpenString is Open for strings; empty strings stay empty.
func (k *Keyring) OpenString(ctx context.Context, subject, sealed string) (string, error) {
	if sealed == "" {
		return "", nil
	}
	b, err := k.Open(ctx, subject, sealed)
	return string(b), err
}

// Shred destroys the subject key; its data becomes unreadable.
func (k *Keyring) Shred(ctx context.Context, subject string) error {
	k.mu.Lock()
	delete(k.cache, subject)
	k.mu.Unlock()
	if _, err := k.coll.DeleteOne(ctx, bson.D{{Key: "_id", Value: subject}}); err != nil {
		return fmt.Errorf("cryptox: shred: %w", err)
	}
	return nil
}

func (k *Keyring) dek(ctx context.Context, subject string, create bool) ([]byte, error) {
	k.mu.Lock()
	if c, ok := k.cache[subject]; ok && time.Now().Before(c.expires) {
		k.mu.Unlock()
		return c.dek, nil
	}
	k.mu.Unlock()

	var dk dataKey
	err := k.coll.FindOne(ctx, bson.D{{Key: "_id", Value: subject}}).Decode(&dk)
	switch {
	case mongox.IsNotFound(err) && create:
		return k.create(ctx, subject)
	case mongox.IsNotFound(err):
		return nil, ErrShredded
	case err != nil:
		return nil, fmt.Errorf("cryptox: load key: %w", err)
	}
	dek, err := k.kek.Unwrap(dk.Wrapped)
	if err != nil {
		return nil, err
	}
	k.remember(subject, dek)
	return dek, nil
}

func (k *Keyring) create(ctx context.Context, subject string) ([]byte, error) {
	dek := make([]byte, 32)
	if _, err := rand.Read(dek); err != nil {
		return nil, err
	}
	wrapped, err := k.kek.Wrap(dek)
	if err != nil {
		return nil, err
	}
	_, err = k.coll.InsertOne(ctx, dataKey{Subject: subject, Wrapped: wrapped, KEKID: k.kek.ID(), CreatedAt: time.Now().UTC()})
	if mongox.IsDuplicate(err) {
		return k.dek(ctx, subject, false) // created concurrently
	}
	if err != nil {
		return nil, fmt.Errorf("cryptox: store key: %w", err)
	}
	k.remember(subject, dek)
	return dek, nil
}

func (k *Keyring) remember(subject string, dek []byte) {
	k.mu.Lock()
	defer k.mu.Unlock()
	k.cache[subject] = cached{dek: dek, expires: time.Now().Add(cacheTTL)}
}
