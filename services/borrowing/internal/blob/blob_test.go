package blob

import (
	"bufio"
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/s3x"
)

func exercise(t *testing.T, s Store) {
	t.Helper()
	ctx := context.Background()
	key := "persons/" + ids.New()
	if err := s.Put(ctx, key, []byte("sealed")); err != nil {
		t.Fatal(err)
	}
	got, err := s.Get(ctx, key)
	if err != nil || string(got) != "sealed" {
		t.Fatalf("get %q %v", got, err)
	}
	if err := s.Delete(ctx, key); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Get(ctx, key); !errors.Is(err, ErrNotFound) {
		t.Fatalf("deleted object: %v", err)
	}
}

func TestMemory(t *testing.T) {
	m := NewMemory()
	exercise(t, m)
	_ = m.Put(context.Background(), "k", []byte("v"))
	if m.Len() != 1 {
		t.Fatal("len")
	}
	m.Fail = errors.New("down")
	ctx := context.Background()
	if m.Put(ctx, "k", nil) == nil || m.Delete(ctx, "k") == nil {
		t.Fatal("failure not injected")
	}
	if _, err := m.Get(ctx, "k"); err == nil {
		t.Fatal("failure not injected")
	}
}

// fakeS3 is a minimal path-style S3 endpoint (PUT, GET, DELETE).
type fakeS3 struct {
	mu   sync.Mutex
	objs map[string][]byte
}

// unchunk decodes an aws-chunked body.
func unchunk(r io.Reader) []byte {
	br := bufio.NewReader(r)
	var out []byte
	for {
		line, err := br.ReadString('\n')
		if err != nil {
			return out
		}
		size, err := strconv.ParseInt(strings.TrimSpace(strings.Split(line, ";")[0]), 16, 64)
		if err != nil || size == 0 {
			return out
		}
		buf := make([]byte, size)
		_, _ = io.ReadFull(br, buf)
		out = append(out, buf...)
		_, _ = br.ReadString('\n')
	}
}

func (f *fakeS3) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	switch r.Method {
	case http.MethodPut:
		var body []byte
		if strings.Contains(r.Header.Get("Content-Encoding"), "aws-chunked") || r.Header.Get("X-Amz-Decoded-Content-Length") != "" {
			body = unchunk(r.Body)
		} else {
			body, _ = io.ReadAll(r.Body)
		}
		f.objs[r.URL.Path] = body
	case http.MethodGet:
		b, ok := f.objs[r.URL.Path]
		if !ok {
			w.Header().Set("Content-Type", "application/xml")
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`<?xml version="1.0" encoding="UTF-8"?><Error><Code>NoSuchKey</Code><Message>missing</Message></Error>`))
			return
		}
		_, _ = w.Write(b)
	case http.MethodDelete:
		delete(f.objs, r.URL.Path)
		w.WriteHeader(http.StatusNoContent)
	}
}

func TestS3Fake(t *testing.T) {
	srv := httptest.NewServer(&fakeS3{objs: map[string][]byte{}})
	defer srv.Close()
	c := s3x.New(s3x.Config{Endpoint: srv.URL, Region: "garage", AccessKey: "k", SecretKey: "s"})
	exercise(t, &S3{Client: c, Bucket: "atelier-identity", MaxBytes: 1 << 10})
	broken := s3x.New(s3x.Config{Endpoint: "http://127.0.0.1:1", Region: "garage", AccessKey: "k", SecretKey: "s"})
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if _, err := (&S3{Client: broken, Bucket: "b", MaxBytes: 1}).Get(ctx, "k"); err == nil || errors.Is(err, ErrNotFound) {
		t.Fatalf("unreachable store: %v", err)
	}
}

// TestS3Garage uses the local Garage bucket when it is reachable.
func TestS3Garage(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test")
	}
	conn, err := (&net.Dialer{Timeout: time.Second}).DialContext(context.Background(), "tcp", "localhost:3900")
	if err != nil {
		t.Skip("garage not reachable")
	}
	_ = conn.Close()
	c := s3x.New(s3x.Config{Endpoint: "http://localhost:3900", Region: "garage",
		AccessKey: "GK0123456789abcdef01234567", SecretKey: "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"})
	exercise(t, &S3{Client: c, Bucket: "atelier-identity", MaxBytes: 1 << 10})
}
