// Package clients calls the services discord depends on: the public events API (no identity
// needed) and authz UserRoles (with the discord service principal).
package clients

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/pagination"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/svcclient"
	"github.com/Atelier-Epita/intranet/services/discord/internal/eventsync"
	"github.com/Atelier-Epita/intranet/services/discord/internal/store"
)

// maxPages bounds the pages read from the public events list.
const maxPages = 50

// Events reads the public events API.
type Events struct{ api *svcclient.Client }

var _ eventsync.Source = (*Events)(nil)

// NewEvents returns a client of the events service at baseURL, called without identity.
func NewEvents(baseURL string) *Events {
	api := svcclient.New("events", baseURL, func(context.Context) (string, error) { return "", nil })
	api.HTTP.Timeout = 15 * time.Second
	api.MaxBody = 4 << 20
	return &Events{api: api}
}

// Event implements eventsync.Source.
func (e *Events) Event(ctx context.Context, id string) (eventsync.PublicEvent, bool, error) {
	var out eventsync.PublicEvent
	err := e.api.Call(ctx, http.MethodGet, "/v1/public/events/"+url.PathEscape(id), nil, &out)
	if errors.Is(err, svcclient.ErrNotFound) {
		return out, false, nil
	}
	return out, err == nil && out.ID == id, err
}

type occurrence struct {
	ID   string `json:"id"`
	Busy bool   `json:"busy"`
}

// Upcoming implements eventsync.Source: busy (private) occurrences are skipped.
func (e *Events) Upcoming(ctx context.Context, from, to time.Time) ([]string, error) {
	seen := map[string]bool{}
	var out []string
	q := url.Values{"from": {from.UTC().Format(time.RFC3339)}, "to": {to.UTC().Format(time.RFC3339)},
		"limit": {strconv.Itoa(pagination.MaxLimit)}}
	for range maxPages {
		var page pagination.Page[occurrence]
		if err := e.api.Call(ctx, http.MethodGet, "/v1/public/events?"+q.Encode(), nil, &page); err != nil {
			return nil, err
		}
		for _, o := range page.Items {
			if !o.Busy && o.ID != "" && !seen[o.ID] {
				seen[o.ID] = true
				out = append(out, o.ID)
			}
		}
		if page.NextCursor == "" {
			break
		}
		q.Set("cursor", page.NextCursor)
	}
	return out, nil
}

// UserRoleLookup is authzclient.Client.UserRoles.
type UserRoleLookup interface {
	UserRoles(ctx context.Context, userIDs []string) (map[string][]string, error)
}

// Roles resolves the global roles of users with the discord service identity.
type Roles struct {
	Authz  UserRoleLookup
	Signer principal.TokenSigner
}

// UserRoles implements rolesync.RoleSource.
func (r *Roles) UserRoles(ctx context.Context, userIDs []string) (map[string][]string, error) {
	tok, err := svcclient.Service(r.Signer, store.Service)(ctx)
	if err != nil {
		return nil, err
	}
	return r.Authz.UserRoles(principal.WithToken(principal.ServiceContext(ctx, store.Service), tok), userIDs)
}
