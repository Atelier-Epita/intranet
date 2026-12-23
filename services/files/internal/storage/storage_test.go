package storage

import (
	"bytes"
	"context"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/s3x"
)

// testConfig targets S3_TEST_* or the local Garage of docker-compose; the test is skipped when unreachable.
func testConfig(t *testing.T) (s3x.Config, string) {
	t.Helper()
	if testing.Short() {
		t.Skip("integration test")
	}
	env := func(k, def string) string {
		if v := os.Getenv(k); v != "" {
			return v
		}
		return def
	}
	cfg := s3x.Config{
		Endpoint:  env("S3_TEST_ENDPOINT", "http://localhost:3900"),
		Region:    env("S3_TEST_REGION", "garage"),
		AccessKey: env("S3_TEST_ACCESS_KEY", "GK0123456789abcdef01234567"),
		SecretKey: env("S3_TEST_SECRET_KEY", "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"),
	}
	u, err := url.Parse(cfg.Endpoint)
	if err != nil {
		t.Fatal(err)
	}
	conn, err := net.DialTimeout("tcp", u.Host, time.Second)
	if err != nil {
		t.Skipf("S3 unreachable at %s", cfg.Endpoint)
	}
	_ = conn.Close()
	return cfg, env("S3_TEST_BUCKET", "atelier-files")
}

func TestS3(t *testing.T) {
	cfg, bucket := testConfig(t)
	ctx := context.Background()
	s := New(cfg, bucket)
	if err := s.Ping(ctx); err != nil {
		t.Skipf("bucket %s not available: %v", bucket, err)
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
