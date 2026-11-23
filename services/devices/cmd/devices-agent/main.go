// Command devices-agent is the reference device agent (Raspberry Pi, label printer host): it sends
// heartbeats and executes the jobs of its device with a driver (only "mock" for now).
//
// Configuration (env): DEVICES_API_URL (gateway URL), DEVICES_API_KEY or DEVICES_API_KEY_FILE,
// DEVICES_AGENT_DRIVER (mock), DEVICES_AGENT_OUTPUT (mock output file, "-" for stdout),
// DEVICES_AGENT_WAIT (long poll, default 30s), DEVICES_AGENT_HEARTBEAT (default 30s).
package main

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/Atelier-Epita/intranet/services/devices/internal/agent"
)

// version is set at build time (-ldflags "-X main.version=...").
var version = "dev"

func main() {
	log := slog.New(slog.NewTextHandler(os.Stderr, nil))
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	err := run(ctx, log)
	stop()
	if err != nil {
		log.Error("devices-agent stopped", "err", err)
		os.Exit(1)
	}
}

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func duration(key string, def time.Duration) (time.Duration, error) {
	v := os.Getenv(key)
	if v == "" {
		return def, nil
	}
	return time.ParseDuration(v)
}

func output(path string) (io.Writer, func(), error) {
	if path == "-" {
		return os.Stdout, func() {}, nil
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600) //nolint:gosec // operator-chosen path
	if err != nil {
		return nil, nil, err
	}
	return f, func() { _ = f.Close() }, nil
}

// run reads the configuration from env and runs the agent until ctx ends.
func run(ctx context.Context, log *slog.Logger) error {
	url, key := env("DEVICES_API_URL", ""), env("DEVICES_API_KEY", "")
	if f := env("DEVICES_API_KEY_FILE", ""); key == "" && f != "" {
		raw, err := os.ReadFile(f) //nolint:gosec // operator-chosen path
		if err != nil {
			return err
		}
		key = strings.TrimSpace(string(raw))
	}
	if url == "" || key == "" {
		return errors.New("DEVICES_API_URL and DEVICES_API_KEY (or DEVICES_API_KEY_FILE) are required")
	}
	if d := env("DEVICES_AGENT_DRIVER", "mock"); d != "mock" {
		return errors.New("DEVICES_AGENT_DRIVER: only mock is available")
	}
	wait, err := duration("DEVICES_AGENT_WAIT", 30*time.Second)
	if err != nil || wait < 0 || wait > 30*time.Second {
		return errors.New("DEVICES_AGENT_WAIT must be between 0s and 30s")
	}
	beat, err := duration("DEVICES_AGENT_HEARTBEAT", 30*time.Second)
	if err != nil || beat <= 0 {
		return errors.New("DEVICES_AGENT_HEARTBEAT must be positive")
	}
	out, closeOut, err := output(env("DEVICES_AGENT_OUTPUT", "-"))
	if err != nil {
		return err
	}
	defer closeOut()
	log.Info("devices-agent started", "api", url, "version", version)
	(&agent.Agent{Client: agent.NewClient(url, key), Driver: &agent.Mock{Out: out}, Wait: wait, Heartbeat: beat,
		Retry: 5 * time.Second, Version: version, Log: log}).Run(ctx)
	return nil
}
