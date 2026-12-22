// Package moonraker reads the status and the job history of Klipper printers through the Moonraker
// HTTP API (X-Api-Key authentication).
package moonraker

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"syscall"
	"time"
)

// Errors (their codes are stored on the device, never the answers).
var (
	ErrUnreachable  = errors.New("unreachable")
	ErrUnauthorized = errors.New("unauthorized")
	ErrInvalid      = errors.New("invalid_answer")
	ErrNotFound     = errors.New("not_found")
)

// Code returns the stored error code of err.
func Code(err error) string {
	for _, e := range []error{ErrUnauthorized, ErrInvalid, ErrNotFound} {
		if errors.Is(err, e) {
			return e.Error()
		}
	}
	return ErrUnreachable.Error()
}

const maxBody = 4 << 20

// Client calls Moonraker with timeouts and retries (network errors, 429 and 5xx).
type Client struct {
	HTTP    *http.Client
	Retries int
	Backoff time.Duration
}

// New returns a client with the given per-request timeout, 2 retries and a 500 ms base backoff. It
// never follows redirects (they would receive the printer key) and, unless allowLocal (tests only),
// refuses the addresses of this host and its link.
func New(timeout time.Duration, allowLocal bool) *Client {
	d := &net.Dialer{Timeout: timeout}
	if !allowLocal {
		d.Control = func(_, address string, _ syscall.RawConn) error {
			if ap, err := netip.ParseAddrPort(address); err != nil || local(ap.Addr()) {
				return errLocal
			}
			return nil
		}
	}
	return &Client{Retries: 2, Backoff: 500 * time.Millisecond, HTTP: &http.Client{
		Timeout: timeout, Transport: &http.Transport{DialContext: d.DialContext, IdleConnTimeout: 90 * time.Second},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}
}

var (
	errLocal = errors.New("moonraker: local address refused")
	// Linux connects to itself on 0.0.0.0/8; the other networks embed an IPv4 address reached by a gateway.
	thisNetwork = netip.MustParsePrefix("0.0.0.0/8")
	nat64       = netip.MustParsePrefix("64:ff9b::/96")
	sixToFour   = netip.MustParsePrefix("2002::/16")
)

// local reports whether a is a loopback, link-local, multicast or unspecified address. Private
// addresses are not: printers live on the workshop network.
func local(a netip.Addr) bool {
	a = a.WithZone("").Unmap()
	switch b := a.As16(); {
	case nat64.Contains(a):
		return local(netip.AddrFrom4([4]byte(b[12:16])))
	case sixToFour.Contains(a):
		return local(netip.AddrFrom4([4]byte(b[2:6])))
	}
	return !a.IsGlobalUnicast() || thisNetwork.Contains(a)
}

// get decodes the "result" of a GET answer into out.
func (c *Client) get(ctx context.Context, base, key, path, query string, out any) error {
	u := strings.TrimRight(base, "/") + path
	if query != "" {
		u += "?" + query
	}
	var err error
	for attempt := 0; ; attempt++ {
		var retry bool
		if retry, err = c.once(ctx, u, key, out); err == nil || !retry || attempt >= c.Retries {
			return err
		}
		t := time.NewTimer(c.Backoff << attempt)
		select {
		case <-ctx.Done():
			t.Stop()
			return errors.Join(err, ctx.Err())
		case <-t.C:
		}
	}
}

func (c *Client) once(ctx context.Context, u, key string, out any) (bool, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return false, fmt.Errorf("moonraker: %w", ErrInvalid)
	}
	req.Header.Set("Accept", "application/json")
	if key != "" {
		req.Header.Set("X-Api-Key", key)
	}
	res, err := c.HTTP.Do(req)
	if err != nil {
		return !errors.Is(err, errLocal), fmt.Errorf("moonraker: %w", ErrUnreachable)
	}
	defer func() { _ = res.Body.Close() }()
	switch s := res.StatusCode; {
	case s == http.StatusUnauthorized || s == http.StatusForbidden:
		return false, fmt.Errorf("moonraker: status %d: %w", s, ErrUnauthorized)
	case s == http.StatusNotFound:
		return false, fmt.Errorf("moonraker: status %d: %w", s, ErrNotFound)
	case s == http.StatusTooManyRequests || s >= 500:
		return true, fmt.Errorf("moonraker: status %d: %w", s, ErrUnreachable)
	case s < 200 || s > 299:
		return false, fmt.Errorf("moonraker: status %d: %w", s, ErrInvalid)
	}
	var env struct {
		Result json.RawMessage `json:"result"`
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, maxBody)).Decode(&env); err != nil || len(env.Result) == 0 {
		return false, fmt.Errorf("moonraker: %w", ErrInvalid)
	}
	if err := json.Unmarshal(env.Result, out); err != nil {
		return false, fmt.Errorf("moonraker: %w", ErrInvalid)
	}
	return false, nil
}

// Status is the printer state read from printer.objects.query.
type Status struct {
	State          string
	Filename       string
	Progress       float64
	ExtruderTemp   float64
	ExtruderTarget float64
	BedTemp        float64
	BedTarget      float64
}

type heater struct {
	Temperature float64 `json:"temperature"`
	Target      float64 `json:"target"`
}

// Status queries print_stats, display_status, extruder and heater_bed.
func (c *Client) Status(ctx context.Context, base, key string) (Status, error) {
	var res struct {
		Status struct {
			PrintStats struct {
				State    string `json:"state"`
				Filename string `json:"filename"`
			} `json:"print_stats"`
			DisplayStatus struct {
				Progress float64 `json:"progress"`
			} `json:"display_status"`
			Extruder  heater `json:"extruder"`
			HeaterBed heater `json:"heater_bed"`
		} `json:"status"`
	}
	q := "print_stats=state,filename&display_status=progress&extruder=temperature,target&heater_bed=temperature,target"
	if err := c.get(ctx, base, key, "/printer/objects/query", q, &res); err != nil {
		return Status{}, err
	}
	st := res.Status
	if st.PrintStats.State == "" {
		return Status{}, fmt.Errorf("moonraker: no print_stats: %w", ErrInvalid)
	}
	return Status{State: st.PrintStats.State, Filename: st.PrintStats.Filename, Progress: st.DisplayStatus.Progress,
		ExtruderTemp: st.Extruder.Temperature, ExtruderTarget: st.Extruder.Target,
		BedTemp: st.HeaterBed.Temperature, BedTarget: st.HeaterBed.Target}, nil
}

// Job is an entry of the Moonraker job history.
type Job struct {
	JobID         string   `json:"job_id"`
	Filename      string   `json:"filename"`
	Status        string   `json:"status"`
	StartTime     float64  `json:"start_time"`
	EndTime       *float64 `json:"end_time"`
	PrintDuration float64  `json:"print_duration"`
	FilamentUsed  float64  `json:"filament_used"`
}

// History returns the latest jobs, newest first.
func (c *Client) History(ctx context.Context, base, key string, limit int) ([]Job, error) {
	var res struct {
		Jobs []Job `json:"jobs"`
	}
	q := url.Values{"limit": {fmt.Sprint(limit)}, "order": {"desc"}}.Encode()
	if err := c.get(ctx, base, key, "/server/history/list", q, &res); err != nil {
		return nil, err
	}
	return res.Jobs, nil
}

// Job returns one history job.
func (c *Client) Job(ctx context.Context, base, key, uid string) (Job, error) {
	var res struct {
		Job Job `json:"job"`
	}
	err := c.get(ctx, base, key, "/server/history/job", url.Values{"uid": {uid}}.Encode(), &res)
	return res.Job, err
}

// Time converts a Moonraker timestamp (Unix seconds) to a UTC time; nil for 0.
func Time(v float64) *time.Time {
	if v <= 0 {
		return nil
	}
	t := time.Unix(0, int64(v*float64(time.Second))).UTC().Truncate(time.Millisecond)
	return &t
}
