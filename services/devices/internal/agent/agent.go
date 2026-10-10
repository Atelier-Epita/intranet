package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"sync"
	"time"
)

// Driver executes jobs on the hardware.
type Driver interface {
	// PrintLabel prints copies of a label SVG.
	PrintLabel(ctx context.Context, job Job, svg []byte) error
	// Run executes a generic job and returns its result.
	Run(ctx context.Context, job Job) (map[string]any, error)
}

// Mock writes every job as a JSON line instead of driving hardware.
type Mock struct {
	mu  sync.Mutex
	Out io.Writer
}

func (m *Mock) write(v map[string]any) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(m.Out, string(b))
	return err
}

// PrintLabel implements Driver.
func (m *Mock) PrintLabel(_ context.Context, j Job, svg []byte) error {
	return m.write(map[string]any{"job": j.ID, "type": "label", "short_code": j.Payload["short_code"],
		"copies": j.Payload["copies"], "template": j.Payload["template"], "svg": string(svg)})
}

// Run implements Driver.
func (m *Mock) Run(_ context.Context, j Job) (map[string]any, error) {
	return map[string]any{"driver": "mock"}, m.write(map[string]any{"job": j.ID, "type": j.Type, "payload": j.Payload})
}

// Agent runs the heartbeat and job loops.
type Agent struct {
	Client    *Client
	Driver    Driver
	Wait      time.Duration
	Heartbeat time.Duration
	// Retry is the pause after a failed call.
	Retry   time.Duration
	Version string
	Log     *slog.Logger
}

func sleep(ctx context.Context, d time.Duration) {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
	case <-t.C:
	}
}

// Run blocks until ctx ends.
func (a *Agent) Run(ctx context.Context) {
	var wg sync.WaitGroup
	wg.Go(func() {
		for ctx.Err() == nil {
			if err := a.Client.Heartbeat(ctx, "online", map[string]string{"agent_version": a.Version}); err != nil && ctx.Err() == nil {
				a.Log.Warn("heartbeat failed", "err", err)
			}
			sleep(ctx, a.Heartbeat)
		}
	})
	for ctx.Err() == nil {
		if err := a.Poll(ctx); err != nil && ctx.Err() == nil {
			a.Log.Warn("job poll failed", "err", err)
			sleep(ctx, a.Retry)
		}
	}
	wg.Wait()
}

// Poll fetches and handles one batch of jobs.
func (a *Agent) Poll(ctx context.Context) error {
	jobs, err := a.Client.Jobs(ctx, a.Wait)
	if err != nil {
		return err
	}
	for _, j := range jobs {
		if err := a.handle(ctx, j); err != nil {
			return err
		}
	}
	return nil
}

// handle acknowledges, executes and reports one job; driver errors fail the job.
func (a *Agent) handle(ctx context.Context, j Job) error {
	if err := a.Client.Ack(ctx, j.ID); err != nil {
		return err
	}
	result, err := a.execute(ctx, j)
	if err != nil {
		a.Log.Warn("job failed", "job", j.ID, "err", err)
		return a.Client.Fail(ctx, j.ID, err.Error())
	}
	return a.Client.Done(ctx, j.ID, result)
}

func (a *Agent) execute(ctx context.Context, j Job) (map[string]any, error) {
	if j.Type != "label" {
		return a.Driver.Run(ctx, j)
	}
	url, _ := j.Payload["label_url"].(string)
	if url == "" {
		return nil, fmt.Errorf("label job without label_url")
	}
	svg, err := a.Client.Get(ctx, url)
	if err != nil {
		return nil, fmt.Errorf("label download: %w", err)
	}
	return map[string]any{"printed": true}, a.Driver.PrintLabel(ctx, j, svg)
}
