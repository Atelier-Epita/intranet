// Package kv holds the Valkey connection used by the gateway.
//
// The gateway must start and degrade gracefully when Valkey is down, so the
// connection is (re)established in the background and callers get
// ErrUnavailable until it is ready.
package kv

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"sync/atomic"
	"time"

	"github.com/valkey-io/valkey-go"
)

// Prefix namespaces every gateway key in the shared Valkey.
const Prefix = "gw:"

// ErrUnavailable is returned while Valkey is not connected.
var ErrUnavailable = errors.New("kv: valkey unavailable")

// Options holds Valkey connection settings.
type Options struct {
	Addr     string
	Password string
}

// Client is a lazily connected Valkey client.
type Client struct {
	c   atomic.Pointer[valkey.Client]
	opt valkey.ClientOption
	log *slog.Logger
}

// RetryInterval is the delay between connection attempts.
var RetryInterval = 2 * time.Second

// Connect tries to connect now and keeps retrying in the background until ctx ends.
func Connect(ctx context.Context, o Options, log *slog.Logger) *Client {
	k := &Client{log: log, opt: ClientOption(o)}
	if k.dial() == nil {
		return k
	}
	go func() {
		t := time.NewTicker(RetryInterval)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				if k.dial() == nil {
					return
				}
			}
		}
	}()
	return k
}

// ClientOption returns fail-fast client options: no client-side cache, no retries
// and short timeouts, so that a Valkey outage never blocks requests.
func ClientOption(o Options) valkey.ClientOption {
	return valkey.ClientOption{
		InitAddress: []string{o.Addr}, Password: o.Password, DisableCache: true, DisableRetry: true,
		Dialer: net.Dialer{Timeout: time.Second}, ConnWriteTimeout: 2 * time.Second,
	}
}

// New wraps an existing client (tests).
func New(c valkey.Client) *Client {
	k := &Client{}
	k.c.Store(&c)
	return k
}

func (k *Client) dial() error {
	c, err := valkey.NewClient(k.opt)
	if err != nil {
		k.log.Warn("valkey unavailable, retrying", "err", err)
		return err
	}
	k.c.Store(&c)
	k.log.Info("valkey connected")
	return nil
}

// Get returns the connected client or ErrUnavailable.
func (k *Client) Get() (valkey.Client, error) {
	if p := k.c.Load(); p != nil {
		return *p, nil
	}
	return nil, ErrUnavailable
}

// Ping checks connectivity (readiness probe).
func (k *Client) Ping(ctx context.Context) error {
	c, err := k.Get()
	if err != nil {
		return err
	}
	return c.Do(ctx, c.B().Ping().Build()).Error()
}

// Close closes the underlying client.
func (k *Client) Close() {
	if p := k.c.Load(); p != nil {
		(*p).Close()
	}
}
