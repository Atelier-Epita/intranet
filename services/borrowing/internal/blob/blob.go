// Package blob stores identity document photos, sealed with the person key, in a dedicated bucket.
package blob

import (
	"bytes"
	"context"
	"errors"
	"io"

	"github.com/Atelier-Epita/intranet/pkg/s3x"
)

// ErrNotFound is returned when an object does not exist.
var ErrNotFound = errors.New("blob: not found")

// S3 keeps opaque (already encrypted) objects in one bucket.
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
