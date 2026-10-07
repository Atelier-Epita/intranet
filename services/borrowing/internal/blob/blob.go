// Package blob stores identity document photos, sealed with the person key, in a dedicated bucket.
package blob

import (
	"bytes"
	"context"
	"errors"
	"io"
	"sync"

	"github.com/Atelier-Epita/intranet/pkg/s3x"
)

// ErrNotFound is returned when an object does not exist.
var ErrNotFound = errors.New("blob: not found")

// Store keeps opaque (already encrypted) objects.
type Store interface {
	Put(ctx context.Context, key string, data []byte) error
	Get(ctx context.Context, key string) ([]byte, error)
	Delete(ctx context.Context, key string) error
}

// S3 is a Store on one bucket.
type S3 struct {
	Client *s3x.Client
	Bucket string
	// MaxBytes bounds a downloaded object.
	MaxBytes int64
}

// Put uploads data.
func (s *S3) Put(ctx context.Context, key string, data []byte) error {
	return s.Client.Put(ctx, s.Bucket, key, "application/octet-stream", bytes.NewReader(data), int64(len(data)))
}

// Get downloads an object.
func (s *S3) Get(ctx context.Context, key string) ([]byte, error) {
	body, err := s.Client.Get(ctx, s.Bucket, key)
	if errors.Is(err, s3x.ErrNotFound) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	defer func() { _ = body.Close() }()
	return io.ReadAll(io.LimitReader(body, s.MaxBytes))
}

// Delete removes an object.
func (s *S3) Delete(ctx context.Context, key string) error {
	return s.Client.Delete(ctx, s.Bucket, key)
}

// Memory is an in-memory Store with failure injection (tests and fakes).
type Memory struct {
	mu      sync.Mutex
	objects map[string][]byte
	Fail    error
}

// NewMemory returns an empty store.
func NewMemory() *Memory { return &Memory{objects: map[string][]byte{}} }

// Put implements Store.
func (m *Memory) Put(_ context.Context, key string, data []byte) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.Fail != nil {
		return m.Fail
	}
	m.objects[key] = bytes.Clone(data)
	return nil
}

// Get implements Store.
func (m *Memory) Get(_ context.Context, key string) ([]byte, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.Fail != nil {
		return nil, m.Fail
	}
	b, ok := m.objects[key]
	if !ok {
		return nil, ErrNotFound
	}
	return bytes.Clone(b), nil
}

// Delete implements Store.
func (m *Memory) Delete(_ context.Context, key string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.Fail != nil {
		return m.Fail
	}
	delete(m.objects, key)
	return nil
}

// Len returns the number of stored objects.
func (m *Memory) Len() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.objects)
}
