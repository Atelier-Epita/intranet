// Package owndata reads what the other services hold about the caller, for their GDPR export.
//
// Each service is called with the token of the caller, on routes that only answer their own data. The
// types of sections.go list the exported fields: everything about other people is left out.
package owndata

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/pkg/svcclient"
)

// Status tells how much of a section was read.
type Status string

// Section statuses.
const (
	Complete Status = "complete"
	// Partial sections stop at the page the service failed to give.
	Partial     Status = "partial"
	Unavailable Status = "unavailable"
)

const (
	// timeout bounds the whole read, below the 30 s the gateway waits for an answer.
	timeout = 20 * time.Second
	// maxPage bounds a page of 200 items.
	maxPage  = 16 << 20
	pageSize = "200"
)

// Section is the data one service holds about the caller.
type Section struct {
	Status Status `json:"status"`
	Items  []any  `json:"items"`
}

// URLs are the base URLs of the services read.
type URLs struct {
	Audit, Authz, Borrowing, Devices, Discord, Events, Files, Finance, Inventory, Notifications, Projects, Sales string
}

// Reader reads the sections.
type Reader struct {
	log     *slog.Logger
	sources []source
}

// source is a section and the function reading its items; it returns those read before an error.
type source struct {
	name string
	read func(ctx context.Context, userID string) ([]any, error)
}

func client(name, base string) *svcclient.Client {
	c := svcclient.New(name, base, svcclient.Caller)
	c.MaxBody = maxPage
	return c
}

// Read returns every section by name. The caller in ctx must be the signed-in user userID.
func (r *Reader) Read(ctx context.Context, userID string) map[string]Section {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	sections := make([]Section, len(r.sources))
	var wg sync.WaitGroup
	for i, src := range r.sources {
		wg.Go(func() {
			items, err := src.read(ctx, userID)
			s := Section{Status: Complete, Items: items}
			switch {
			case err != nil && len(items) > 0:
				s.Status = Partial
			case err != nil:
				s.Status = Unavailable
			}
			if err != nil {
				r.log.WarnContext(ctx, "section missing from a personal data export", "section", src.name, "err", err)
			}
			if s.Items == nil {
				s.Items = []any{}
			}
			sections[i] = s
		})
	}
	wg.Wait()
	out := make(map[string]Section, len(sections))
	for i, src := range r.sources {
		out[src.name] = sections[i]
	}
	return out
}

// list reads all the pages of path, where {user} stands for the caller, and keeps the items for
// which keep (optional) is true.
func list[T any](c *svcclient.Client, path string, keep func(item T, userID string) bool) func(context.Context, string) ([]any, error) {
	return func(ctx context.Context, userID string) ([]any, error) {
		target := strings.ReplaceAll(path, "{user}", url.QueryEscape(userID))
		sep := "?"
		if strings.Contains(target, "?") {
			sep = "&"
		}
		target += sep + "limit=" + pageSize
		var out []any
		for cursor := ""; ; {
			var p struct {
				Items      []T    `json:"items"`
				NextCursor string `json:"next_cursor"`
			}
			if err := c.Call(ctx, http.MethodGet, target+"&cursor="+url.QueryEscape(cursor), nil, &p); err != nil {
				return out, err
			}
			for _, item := range p.Items {
				if keep == nil || keep(item, userID) {
					out = append(out, item)
				}
			}
			if p.NextCursor == "" {
				return out, nil
			}
			if p.NextCursor == cursor {
				return out, problem.BadGateway("the same page was answered twice")
			}
			cursor = p.NextCursor
		}
	}
}

// one reads a single document; a missing one gives no item.
func one[T any](c *svcclient.Client, path string) func(context.Context, string) ([]any, error) {
	return func(ctx context.Context, _ string) ([]any, error) {
		var v T
		err := c.Call(ctx, http.MethodGet, path, nil, &v)
		if errors.Is(err, svcclient.ErrNotFound) {
			return nil, nil
		}
		if err != nil {
			return nil, err
		}
		return []any{v}, nil
	}
}
