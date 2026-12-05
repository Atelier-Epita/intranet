// Package keycloak syncs role assignments and login events from the Keycloak admin API.
package keycloak

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

const pageSize = 100

// Config holds the service account settings (needs view-users and view-events, plus
// view-clients when RoleClient is set).
type Config struct {
	URL          string
	Realm        string
	ClientID     string
	ClientSecret string
	// RoleClient is the clientId owning the mapped roles; empty means realm roles.
	RoleClient string
}

// Client calls the Keycloak admin API with a client-credentials token.
type Client struct {
	cfg  Config
	http *http.Client

	mu     sync.Mutex
	token  string
	expiry time.Time

	roleClientUUID string
}

// New returns a client.
func New(cfg Config) *Client {
	cfg.URL = strings.TrimRight(cfg.URL, "/")
	return &Client{cfg: cfg, http: &http.Client{Timeout: 10 * time.Second}}
}

func (c *Client) accessToken(ctx context.Context) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.token != "" && time.Now().Before(c.expiry) {
		return c.token, nil
	}
	form := url.Values{"grant_type": {"client_credentials"}, "client_id": {c.cfg.ClientID}, "client_secret": {c.cfg.ClientSecret}}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		c.cfg.URL+"/realms/"+url.PathEscape(c.cfg.Realm)+"/protocol/openid-connect/token", strings.NewReader(form.Encode()))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	var tok struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int    `json:"expires_in"`
	}
	if err := c.do(req, &tok); err != nil {
		return "", fmt.Errorf("keycloak: token: %w", err)
	}
	c.token, c.expiry = tok.AccessToken, time.Now().Add(time.Duration(max(tok.ExpiresIn-30, 0))*time.Second)
	return c.token, nil
}

func (c *Client) do(req *http.Request, dst any) error {
	res, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("status %d", res.StatusCode)
	}
	return json.NewDecoder(res.Body).Decode(dst)
}

// get calls an admin endpoint of the realm.
func (c *Client) get(ctx context.Context, path string, q url.Values, dst any) error {
	tok, err := c.accessToken(ctx)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet,
		c.cfg.URL+"/admin/realms/"+url.PathEscape(c.cfg.Realm)+path+"?"+q.Encode(), nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+tok)
	if err := c.do(req, dst); err != nil {
		return fmt.Errorf("keycloak: GET %s: %w", path, err)
	}
	return nil
}

// rolesPath returns the admin path of the roles collection: the realm roles, or the roles of
// RoleClient (whose internal UUID is looked up once).
func (c *Client) rolesPath(ctx context.Context) (string, error) {
	if c.cfg.RoleClient == "" {
		return "/roles/", nil
	}
	c.mu.Lock()
	id := c.roleClientUUID
	c.mu.Unlock()
	if id == "" {
		var cs []struct {
			ID string `json:"id"`
		}
		if err := c.get(ctx, "/clients", url.Values{"clientId": {c.cfg.RoleClient}, "search": {"false"}}, &cs); err != nil {
			return "", err
		}
		if len(cs) != 1 {
			return "", fmt.Errorf("keycloak: client %q not found", c.cfg.RoleClient)
		}
		id = cs[0].ID
		c.mu.Lock()
		c.roleClientUUID = id
		c.mu.Unlock()
	}
	return "/clients/" + url.PathEscape(id) + "/roles/", nil
}

// RoleMembers returns the IDs of the users holding a role (a realm role, or a role of RoleClient).
func (c *Client) RoleMembers(ctx context.Context, role string) ([]string, error) {
	base, err := c.rolesPath(ctx)
	if err != nil {
		return nil, err
	}
	var out []string
	for first := 0; ; first += pageSize {
		var users []struct {
			ID string `json:"id"`
		}
		q := url.Values{"first": {strconv.Itoa(first)}, "max": {strconv.Itoa(pageSize)}, "briefRepresentation": {"true"}}
		if err := c.get(ctx, base+url.PathEscape(role)+"/users", q, &users); err != nil {
			return nil, err
		}
		for _, u := range users {
			out = append(out, u.ID)
		}
		if len(users) < pageSize {
			return out, nil
		}
	}
}

// Event is a Keycloak login event.
type Event struct {
	ID        string `json:"id"`
	Time      int64  `json:"time"`
	Type      string `json:"type"`
	UserID    string `json:"userId"`
	SessionID string `json:"sessionId"`
	IPAddress string `json:"ipAddress"`
	Error     string `json:"error"`
	Details   struct {
		UserAgent string `json:"user_agent"`
	} `json:"details"`
}

// LoginEvents returns the LOGIN and LOGIN_ERROR events since the given time, newest first.
func (c *Client) LoginEvents(ctx context.Context, since time.Time) ([]Event, error) {
	var out []Event
	for first := 0; ; first += pageSize {
		var evs []Event
		q := url.Values{"type": {"LOGIN", "LOGIN_ERROR"}, "dateFrom": {since.UTC().Format(time.DateOnly)},
			"first": {strconv.Itoa(first)}, "max": {strconv.Itoa(pageSize)}}
		if err := c.get(ctx, "/events", q, &evs); err != nil {
			return nil, err
		}
		for _, e := range evs {
			if time.UnixMilli(e.Time).After(since) {
				out = append(out, e)
			}
		}
		if len(evs) < pageSize {
			return out, nil
		}
	}
}
