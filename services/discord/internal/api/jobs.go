package api

import (
	"context"
	"sync"
)

// coalescer bounds the background jobs of a key (a guild): at most one runs and one waits.
// A job requested while another one already waits is dropped: the waiting job has not started
// yet, so it will see the change that triggered the dropped one.
type coalescer struct {
	mu      sync.Mutex
	cond    *sync.Cond
	running map[string]bool
	pending map[string]bool
}

// claim reserves the pending slot of key; false when it is taken.
func (c *coalescer) claim(key string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.cond == nil {
		c.cond = sync.NewCond(&c.mu)
		c.running, c.pending = map[string]bool{}, map[string]bool{}
	}
	if c.pending[key] {
		return false
	}
	c.pending[key] = true
	return true
}

// start waits for the running job of key to end, then turns the pending job into the running one.
func (c *coalescer) start(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for c.running[key] {
		c.cond.Wait()
	}
	c.running[key] = true
	delete(c.pending, key)
}

// done ends the running job of key.
func (c *coalescer) done(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.running, key)
	c.cond.Broadcast()
}

// coalesced runs fn in the background, coalesced with the other jobs of key.
func (h *Handler) coalesced(ctx context.Context, key, name string, fn func(context.Context) error) {
	if !h.jobs.claim(key) {
		return
	}
	h.background(ctx, name, func(ctx context.Context) error {
		h.jobs.start(key)
		defer h.jobs.done(key)
		return fn(ctx)
	})
}
