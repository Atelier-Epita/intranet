package storage

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/s3x"
	"github.com/Atelier-Epita/intranet/pkg/s3x/garagetest"
)

func TestS3(t *testing.T) {
	cfg, bucket := garagetest.Start(t)
	ctx := context.Background()
	s := New(cfg, bucket)
	if err := s.Ping(ctx); err != nil {
		t.Fatalf("bucket %s not available: %v", bucket, err)
	}
	o := Object{Key: "test/" + ids.New() + "/original", ContentType: "text/plain; charset=utf-8",
		Disposition: `attachment; filename="notes.txt"`}
	if err := s.Put(ctx, o, []byte("bonjour")); err != nil {
		t.Fatal(err)
	}
	u, err := s.PresignGet(ctx, o, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(res.Body)
	_ = res.Body.Close()
	if res.StatusCode != http.StatusOK || !bytes.Equal(body, []byte("bonjour")) ||
		res.Header.Get("Content-Disposition") != o.Disposition || res.Header.Get("Content-Type") != o.ContentType {
		t.Fatalf("download: %d %q %v", res.StatusCode, body, res.Header)
	}
	r, err := s.Get(ctx, o.Key)
	if err != nil {
		t.Fatal(err)
	}
	got, _ := io.ReadAll(r)
	if _ = r.Close(); string(got) != "bonjour" {
		t.Fatalf("content %q", got)
	}
	if err := s.Delete(ctx, o.Key); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Get(ctx, o.Key); err == nil {
		t.Fatal("a deleted object must not open")
	}
	if err := s.Delete(ctx, o.Key); err != nil {
		t.Fatalf("deleting a missing object: %v", err)
	}
	bad := New(cfg, "missing-"+ids.New()[:8])
	if bad.Ping(ctx) == nil || bad.Put(ctx, o, []byte("x")) == nil || bad.Delete(ctx, o.Key) == nil {
		t.Fatal("missing bucket must fail")
	}
	cfg.PublicEndpoint = "http://files.example"
	if u, _ := New(cfg, bucket).PresignGet(ctx, o, time.Minute); !bytes.HasPrefix([]byte(u), []byte("http://files.example/")) {
		t.Fatalf("public endpoint not used: %s", u)
	}
}

func TestPresignError(t *testing.T) {
	s := New(s3x.Config{Endpoint: "http://localhost:1", Region: "garage"}, "b")
	if _, err := s.PresignGet(context.Background(), Object{Key: "k"}, time.Minute); err == nil {
		t.Fatal("missing credentials must fail")
	}
}
