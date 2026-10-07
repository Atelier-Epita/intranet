package s3x

import (
	"context"
	"errors"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/config"
	"github.com/Atelier-Epita/intranet/pkg/ids"
)

// Runs against the local Garage of docker compose (or S3_TEST_* env vars).
func testClient(t *testing.T) (*Client, string) {
	t.Helper()
	if testing.Short() {
		t.Skip("integration test")
	}
	cfg := Config{
		Endpoint: envOr("S3_TEST_ENDPOINT", "http://localhost:3900"), Region: "garage",
		AccessKey: envOr("S3_TEST_ACCESS_KEY", "GK0123456789abcdef01234567"),
		SecretKey: envOr("S3_TEST_SECRET_KEY", "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"),
	}
	cfg.PublicEndpoint = cfg.Endpoint
	c := New(cfg)
	bucket := envOr("S3_TEST_BUCKET", "atelier-files")
	if err := c.Ping(bucket)(context.Background()); err != nil {
		t.Skipf("S3 not reachable: %v", err)
	}
	return c, bucket
}

func envOr(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}

func TestObjects(t *testing.T) {
	c, bucket := testClient(t)
	ctx := context.Background()
	key := "test/" + ids.New()
	if err := c.Put(ctx, bucket, key, "text/plain", strings.NewReader("hello"), 5); err != nil {
		t.Fatal(err)
	}
	body, err := c.Get(ctx, bucket, key)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(body)
	_ = body.Close()
	if string(b) != "hello" {
		t.Fatalf("got %q", b)
	}
	url, err := c.PresignGet(ctx, bucket, key, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	res, err := http.DefaultClient.Do(req)
	if err != nil || res.StatusCode != http.StatusOK {
		t.Fatalf("presigned get: %v %v", err, res)
	}
	_ = res.Body.Close()

	putURL, err := c.PresignPut(ctx, bucket, key+"-2", "text/plain", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	req, _ = http.NewRequestWithContext(ctx, http.MethodPut, putURL, strings.NewReader("x"))
	req.Header.Set("Content-Type", "text/plain")
	if res, err := http.DefaultClient.Do(req); err != nil || res.StatusCode != http.StatusOK {
		t.Fatalf("presigned put: %v %v", err, res)
	} else {
		_ = res.Body.Close()
	}
	for _, k := range []string{key, key + "-2"} {
		if err := c.Delete(ctx, bucket, k); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := c.Get(ctx, bucket, key); !errors.Is(err, ErrNotFound) {
		t.Fatalf("after delete: %v", err)
	}
}

func TestLoadConfig(t *testing.T) {
	t.Setenv("S3_ENDPOINT", "http://s3")
	t.Setenv("S3_ACCESS_KEY", "a")
	t.Setenv("S3_SECRET_KEY", "b")
	var l config.Loader
	c := LoadConfig(&l)
	if l.Err() != nil || c.PublicEndpoint != "http://s3" || c.Region != "garage" {
		t.Fatalf("%+v %v", c, l.Err())
	}
}
