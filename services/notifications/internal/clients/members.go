package clients

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"sync"
	"time"
)

// Contact is what notifications needs to reach a member.
type Contact struct {
	ID          string `json:"id"`
	DisplayName string `json:"display_name"`
	Email       string `json:"workspace_email"`
	Locale      string `json:"locale"`
	Erased      bool   `json:"erased"`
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

type page[T any] struct {
	Items      []T    `json:"items"`
	NextCursor string `json:"next_cursor"`
}

type cached struct {
	c     Contact
	found bool
	at    time.Time
}

// Members reads the members service with the notifications service principal. Contacts are
// cached for TTL (they hold e-mail addresses: memory only, never stored).
type Members struct {
	BaseURL string
	HTTP    *http.Client
	Signer  Signer
	TTL     time.Duration

	mu    sync.Mutex
	cache map[string]cached
}

// Contact returns the contact of a member; found is false for unknown members.
func (m *Members) Contact(ctx context.Context, id string) (Contact, bool, error) {
	m.mu.Lock()
	if e, ok := m.cache[id]; ok && time.Since(e.at) < m.TTL {
		m.mu.Unlock()
		return e.c, e.found, nil
	}
	m.mu.Unlock()
	var c Contact
	err := getJSON(ctx, m.HTTP, m.Signer, "members service", join(m.BaseURL, "/v1/members/"+url.PathEscape(id)), &c)
	found := err == nil
	if err != nil && !errors.Is(err, ErrNotFound) {
		return c, false, err
	}
	m.mu.Lock()
	if m.cache == nil {
		m.cache = map[string]cached{}
	}
	m.cache[id] = cached{c: c, found: found, at: time.Now()}
	m.mu.Unlock()
	return c, found, nil
}

// Forget drops a member from the cache (erasure).
func (m *Members) Forget(id string) {
	m.mu.Lock()
	delete(m.cache, id)
	m.mu.Unlock()
}

// ActiveIDs returns the IDs of every active member (directory, 50 per page, at most max).
func (m *Members) ActiveIDs(ctx context.Context, maxIDs int) ([]string, error) {
	var out []string
	cursor := ""
	for len(out) < maxIDs {
		var p page[struct {
			ID string `json:"id"`
		}]
		u := join(m.BaseURL, "/v1/members/directory?limit=50&cursor="+url.QueryEscape(cursor))
		if err := getJSON(ctx, m.HTTP, m.Signer, "members service", u, &p); err != nil {
			return nil, err
		}
		for _, e := range p.Items {
			out = append(out, e.ID)
		}
		if p.NextCursor == "" {
			break
		}
		cursor = p.NextCursor
	}
	return out[:min(len(out), maxIDs)], nil
}

// ExpiringTrainings returns the active training validations expiring within the duration.
func (m *Members) ExpiringTrainings(ctx context.Context, within time.Duration, maxItems int) ([]Expiring, error) {
	var out []Expiring
	cursor := ""
	for len(out) < maxItems {
		var p page[Expiring]
		u := join(m.BaseURL, "/v1/members/trainings/expiring?limit=200&within="+
			strconv.FormatInt(int64(within/time.Hour), 10)+"h&cursor="+url.QueryEscape(cursor))
		if err := getJSON(ctx, m.HTTP, m.Signer, "members service", u, &p); err != nil {
			return nil, err
		}
		out = append(out, p.Items...)
		if p.NextCursor == "" {
			break
		}
		cursor = p.NextCursor
	}
	return out, nil
}
