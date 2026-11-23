package main

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

var envKeys = []string{"DEVICES_API_URL", "DEVICES_API_KEY", "DEVICES_API_KEY_FILE", "DEVICES_AGENT_DRIVER",
	"DEVICES_AGENT_OUTPUT", "DEVICES_AGENT_WAIT", "DEVICES_AGENT_HEARTBEAT"}

// setEnv clears the agent variables then sets vars for the test.
func setEnv(t *testing.T, vars map[string]string) {
	t.Helper()
	for _, k := range envKeys {
		t.Setenv(k, "")
	}
	for k, v := range vars {
		t.Setenv(k, v)
	}
}

func discard() *slog.Logger { return slog.New(slog.NewTextHandler(io.Discard, nil)) }

func TestRunRejectsInvalidConfiguration(t *testing.T) {
	base := map[string]string{"DEVICES_API_URL": "http://agent.test", "DEVICES_API_KEY": "k"}
	with := func(k, v string) map[string]string {
		m := map[string]string{k: v}
		for bk, bv := range base {
			if _, ok := m[bk]; !ok {
				m[bk] = bv
			}
		}
		return m
	}
	tests := []struct {
		name string
		vars map[string]string
		want string
	}{
		{"missing url and key", nil, "DEVICES_API_URL and DEVICES_API_KEY"},
		{"unreadable key file", map[string]string{"DEVICES_API_URL": "http://agent.test",
			"DEVICES_API_KEY_FILE": filepath.Join(t.TempDir(), "missing")}, "no such file"},
		{"unknown driver", with("DEVICES_AGENT_DRIVER", "zebra"), "only mock"},
		{"wait too long", with("DEVICES_AGENT_WAIT", "31s"), "DEVICES_AGENT_WAIT"},
		{"wait unparsable", with("DEVICES_AGENT_WAIT", "soon"), "DEVICES_AGENT_WAIT"},
		{"heartbeat not positive", with("DEVICES_AGENT_HEARTBEAT", "0s"), "DEVICES_AGENT_HEARTBEAT"},
		{"output in a missing directory", with("DEVICES_AGENT_OUTPUT", filepath.Join(t.TempDir(), "no", "out")), "no such file"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setEnv(t, tt.vars)
			err := run(context.Background(), discard())
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("run() = %v, want an error containing %q", err, tt.want)
			}
		})
	}
}

func TestRunSendsHeartbeatWithKeyFromFile(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var (
		mu   sync.Mutex
		auth string
	)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1/devices/agent/heartbeat" {
			mu.Lock()
			auth = r.Header.Get("Authorization")
			mu.Unlock()
			cancel()
		}
		_, _ = w.Write([]byte(`{}`))
	}))
	defer srv.Close()
	dir := t.TempDir()
	keyFile := filepath.Join(dir, "key")
	if err := os.WriteFile(keyFile, []byte("  secret-key\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	setEnv(t, map[string]string{"DEVICES_API_URL": srv.URL, "DEVICES_API_KEY_FILE": keyFile,
		"DEVICES_AGENT_OUTPUT": filepath.Join(dir, "out.jsonl"), "DEVICES_AGENT_WAIT": "0s", "DEVICES_AGENT_HEARTBEAT": "1h"})

	if err := run(ctx, discard()); err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	defer mu.Unlock()
	if auth != "Bearer secret-key" {
		t.Fatalf("Authorization = %q, want the trimmed key from the file", auth)
	}
}

func TestOutputStdout(t *testing.T) {
	w, closeOut, err := output("-")
	if err != nil || w != os.Stdout {
		t.Fatalf("output(-) = %v, %v", w, err)
	}
	closeOut()
}
