// Package clients calls the services discord depends on: the public events API (no identity
// needed) and authz UserRoles (with the discord service principal).
package clients

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/pagination"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/discord/internal/eventsync"
	"github.com/Atelier-Epita/intranet/services/discord/internal/store"
)

const maxJSON = 4 << 20

// maxPages bounds the pages read from the public events list.
const maxPages = 50

// Events reads the public events API.
type Events struct {
	BaseURL string
	HTTP    *http.Client
}

var _ eventsync.Source = (*Events)(nil)

// getJSON decodes a 2xx answer into out; found is false on 404.
func (e *Events) getJSON(ctx context.Context, path string, out any) (bool, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimRight(e.BaseURL, "/")+path, nil)
	if err != nil {
		return false, problem.Internal(err)
	}
	res, err := e.HTTP.Do(req)
	if err != nil {
		return false, problem.Unavailable("events unavailable").Wrap(err)
	}
	defer func() { _ = res.Body.Close() }()
	switch s := res.StatusCode; {
	case s == http.StatusNotFound:
		return false, nil
	case s >= 500 || s == http.StatusTooManyRequests:
		return false, problem.Unavailable("events unavailable").Wrap(fmt.Errorf("status %d", s))
	case s < 200 || s >= 300:
		return false, problem.BadGateway("events answered an unexpected status").Wrap(fmt.Errorf("status %d", s))
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, maxJSON)).Decode(out); err != nil {
		return false, problem.BadGateway("events answered an invalid body").Wrap(err)
	}
	return true, nil
}

// Event implements eventsync.Source.
func (e *Events) Event(ctx context.Context, id string) (eventsync.PublicEvent, bool, error) {
	var out eventsync.PublicEvent
	found, err := e.getJSON(ctx, "/v1/public/events/"+url.PathEscape(id), &out)
	return out, found && out.ID == id, err
}

type occurrence struct {
	ID   string `json:"id"`
	Busy bool   `json:"busy"`
}

// Upcoming implements eventsync.Source: busy (private) occurrences are skipped.
func (e *Events) Upcoming(ctx context.Context, from, to time.Time) ([]string, error) {
	seen := map[string]bool{}
	var out []string
	cursor := ""
	for range maxPages {
		q := url.Values{"from": {from.UTC().Format(time.RFC3339)}, "to": {to.UTC().Format(time.RFC3339)},
			"limit": {fmt.Sprint(pagination.MaxLimit)}}
		if cursor != "" {
			q.Set("cursor", cursor)
		}
		var page pagination.Page[occurrence]
		if _, err := e.getJSON(ctx, "/v1/public/events?"+q.Encode(), &page); err != nil {
			return nil, err
		}
		for _, o := range page.Items {
			if !o.Busy && o.ID != "" && !seen[o.ID] {
				seen[o.ID] = true
				out = append(out, o.ID)
			}
		}
		if cursor = page.NextCursor; cursor == "" {
			break
		}
	}
	return out, nil
}

// Signer issues principal tokens.
type Signer interface {
	Sign(p principal.Principal) (string, error)
}

// UserRoleLookup is authzclient.Client.UserRoles.
type UserRoleLookup interface {
	UserRoles(ctx context.Context, userIDs []string) (map[string][]string, error)
}

// Roles resolves the global roles of users with the discord service identity.
type Roles struct {
	Authz  UserRoleLookup
	Signer Signer
}

// UserRoles implements rolesync.RoleSource.
func (r *Roles) UserRoles(ctx context.Context, userIDs []string) (map[string][]string, error) {
	p := principal.Principal{ID: store.Service, Kind: principal.KindService, RequestID: principal.FromContext(ctx).RequestID}
	tok, err := r.Signer.Sign(p)
	if err != nil {
		return nil, problem.Internal(err)
	}
	return r.Authz.UserRoles(principal.WithToken(principal.WithContext(ctx, p), tok), userIDs)
}
