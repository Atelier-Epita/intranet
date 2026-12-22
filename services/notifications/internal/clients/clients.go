// Package clients calls the services notifications depends on with its service identity:
// members (contacts, directory, expiring trainings) and authz (permission holders).
package clients

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"sync"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/svcclient"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/model"
)

// Contact is what notifications needs to reach a member.
type Contact struct {
	Email  string `json:"workspace_email"`
	Locale string `json:"locale"`
	Erased bool   `json:"erased"`
	// DeletedAt is set for members pending deletion (not reachable).
	DeletedAt *time.Time `json:"deleted_at"`
}

// Reachable reports whether the member may still receive notifications.
func (c Contact) Reachable() bool { return !c.Erased && c.DeletedAt == nil }

// Expiring is a training validation expiring soon.
type Expiring struct {
	ID           string    `json:"id"`
	MemberID     string    `json:"member_id"`
	TrainingName string    `json:"training_name"`
	ExpiresAt    time.Time `json:"expires_at"`
	Active       bool      `json:"active"`
}

type cached struct {
	c     Contact
	found bool
	at    time.Time
}

// Members reads the members service. Contacts are cached for a while (they hold e-mail addresses:
// memory only, never stored).
type Members struct {
	api *svcclient.Client
	ttl time.Duration

	mu    sync.Mutex
	cache map[string]cached
}

// NewMembers returns a client of the members service at baseURL caching contacts for ttl (0: never).
func NewMembers(baseURL string, signer principal.TokenSigner, ttl time.Duration) *Members {
	return &Members{api: svcclient.New("members service", baseURL, svcclient.Service(signer, model.Service)), ttl: ttl, cache: map[string]cached{}}
}

// Contact returns the contact of a member; found is false for unknown members.
func (m *Members) Contact(ctx context.Context, id string) (Contact, bool, error) {
	m.mu.Lock()
	e, ok := m.cache[id]
	m.mu.Unlock()
	if ok && time.Since(e.at) < m.ttl {
		return e.c, e.found, nil
	}
	e = cached{at: time.Now()}
	err := m.api.Call(ctx, http.MethodGet, "/v1/members/"+url.PathEscape(id), nil, &e.c)
	if err != nil && !errors.Is(err, svcclient.ErrNotFound) {
		return Contact{}, false, err
	}
	e.found = err == nil
	if m.ttl > 0 {
		m.mu.Lock()
		m.cache[id] = e
		m.mu.Unlock()
	}
	return e.c, e.found, nil
}

// Forget drops a member from the cache.
func (m *Members) Forget(id string) {
	m.mu.Lock()
	delete(m.cache, id)
	m.mu.Unlock()
}

// all reads the pages of a list until its end or limit items.
func all[T any](ctx context.Context, m *Members, path string, limit int) ([]T, error) {
	var out []T
	cursor := ""
	for {
		var p struct {
			Items      []T    `json:"items"`
			NextCursor string `json:"next_cursor"`
		}
		if err := m.api.Call(ctx, http.MethodGet, path+"&cursor="+url.QueryEscape(cursor), nil, &p); err != nil {
			return nil, err
		}
		out = append(out, p.Items...)
		if p.NextCursor == "" || len(out) >= limit {
			return out[:min(len(out), limit)], nil
		}
		cursor = p.NextCursor
	}
}

// ActiveIDs returns the IDs of every active member, at most limit.
func (m *Members) ActiveIDs(ctx context.Context, limit int) ([]string, error) {
	members, err := all[struct {
		ID string `json:"id"`
	}](ctx, m, "/v1/members/directory?limit=50", limit)
	out := make([]string, len(members))
	for i, e := range members {
		out[i] = e.ID
	}
	return out, err
}

// ExpiringTrainings returns the active training validations expiring within the duration.
func (m *Members) ExpiringTrainings(ctx context.Context, within time.Duration, limit int) ([]Expiring, error) {
	hours := strconv.FormatInt(int64(within/time.Hour), 10)
	return all[Expiring](ctx, m, "/v1/members/trainings/expiring?limit=200&within="+hours+"h", limit)
}

// SubjectLookup resolves permission holders (authzclient.Client).
type SubjectLookup interface {
	Subjects(ctx context.Context, permission string, target arn.ARN, parents ...arn.ARN) (authzclient.Holders, error)
}

// Holders resolves "holders of permission P on resource R".
type Holders struct {
	Authz  SubjectLookup
	Signer principal.TokenSigner
}

// Of returns the users explicitly holding permission on target. Holders through the default user
// role (every user) are not enumerated.
func (h *Holders) Of(ctx context.Context, permission string, target arn.ARN, parents ...arn.ARN) ([]string, error) {
	tok, err := svcclient.Service(h.Signer, model.Service)(ctx)
	if err != nil {
		return nil, err
	}
	ctx = principal.WithToken(principal.ServiceContext(ctx, model.Service), tok)
	res, err := h.Authz.Subjects(ctx, permission, target, parents...)
	return res.UserIDs, err
}
