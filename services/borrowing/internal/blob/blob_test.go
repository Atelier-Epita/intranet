package blob_test

import (
	"errors"
	"net/http"
	"testing"

	"github.com/Atelier-Epita/intranet/services/borrowing/internal/blob"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/testenv"
)

// TestS3 runs against a minimal S3 endpoint; pkg/s3x is tested against a real one.
func TestS3(t *testing.T) {
	up := testenv.NewUpstream(t)
	s := &blob.S3{Client: up.S3(), Bucket: testenv.Bucket, MaxBytes: 1 << 10}
	ctx := t.Context()
	if err := s.Put(ctx, "persons/a", []byte("sealed")); err != nil {
		t.Fatal(err)
	}
	if got, err := s.Get(ctx, "persons/a"); err != nil || string(got) != "sealed" {
		t.Fatalf("get %q %v", got, err)
	}
	if err := s.Delete(ctx, "persons/a"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Get(ctx, "persons/a"); !errors.Is(err, blob.ErrNotFound) {
		t.Fatalf("deleted object: %v", err)
	}
	up.Force("/"+testenv.Bucket, http.StatusForbidden)
	if _, err := s.Get(ctx, "persons/a"); err == nil || errors.Is(err, blob.ErrNotFound) {
		t.Fatalf("storage refusing access: %v", err)
	}
}
