package provision

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
	"strings"
	"sync"
	"time"
)

// Keycloak implements Directory with the Keycloak Admin REST API (client credentials grant).
type Keycloak struct {
	base, realm, clientID, secret, idp string
	hc                                 *http.Client

	mu      sync.Mutex
	token   string
	expires time.Time
}

// NewKeycloak returns a client; idpAlias is the Google identity provider alias.
func NewKeycloak(baseURL, realm, clientID, secret, idpAlias string) *Keycloak {
	return &Keycloak{
		base: strings.TrimRight(baseURL, "/"), realm: realm, clientID: clientID, secret: secret, idp: idpAlias,
		hc: &http.Client{Timeout: 10 * time.Second},
	}
}

func (k *Keycloak) accessToken(ctx context.Context) (string, error) {
	k.mu.Lock()
	defer k.mu.Unlock()
	if k.token != "" && time.Now().Before(k.expires) {
		return k.token, nil
	}
	form := url.Values{"grant_type": {"client_credentials"}, "client_id": {k.clientID}, "client_secret": {k.secret}}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		k.base+"/realms/"+url.PathEscape(k.realm)+"/protocol/openid-connect/token", strings.NewReader(form.Encode()))
	if err != nil {
		return "", withoutURL(err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res, err := k.hc.Do(req)
	if err != nil {
		return "", fmt.Errorf("provision: keycloak token: %w", withoutURL(err))
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusOK {
		return "", fmt.Errorf("provision: keycloak token: status %d", res.StatusCode)
	}
	var tok struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int    `json:"expires_in"`
	}
	if err := json.NewDecoder(res.Body).Decode(&tok); err != nil {
		return "", fmt.Errorf("provision: keycloak token: %w", err)
	}
	k.token, k.expires = tok.AccessToken, time.Now().Add(time.Duration(tok.ExpiresIn)*time.Second-10*time.Second)
	return k.token, nil
}

// do calls the admin API; out may be nil. It returns the response status and Location header.
func (k *Keycloak) do(ctx context.Context, method, p string, body, out any) (int, string, error) {
	tok, err := k.accessToken(ctx)
	if err != nil {
		return 0, "", err
	}
	var rd io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rd = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, k.base+"/admin/realms/"+url.PathEscape(k.realm)+p, rd)
	if err != nil {
		return 0, "", withoutURL(err)
	}
	req.Header.Set("Authorization", "Bearer "+tok)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	res, err := k.hc.Do(req)
	if err != nil {
		return 0, "", fmt.Errorf("provision: keycloak %s: %w", method, withoutURL(err))
	}
	defer func() { _ = res.Body.Close() }()
	if out != nil && res.StatusCode == http.StatusOK {
		if err := json.NewDecoder(res.Body).Decode(out); err != nil {
			return res.StatusCode, "", fmt.Errorf("provision: keycloak decode: %w", err)
		}
	}
	return res.StatusCode, res.Header.Get("Location"), nil
}

func unexpected(op string, status int) error {
	return fmt.Errorf("provision: keycloak %s: unexpected status %d", op, status)
}

type kcUser struct {
	ID            string `json:"id,omitempty"`
	Username      string `json:"username,omitempty"`
	Email         string `json:"email,omitempty"`
	FirstName     string `json:"firstName,omitempty"`
	LastName      string `json:"lastName,omitempty"`
	Enabled       *bool  `json:"enabled,omitempty"`
	EmailVerified bool   `json:"emailVerified,omitempty"`
}

// CreateUser implements Directory.
func (k *Keycloak) CreateUser(ctx context.Context, u NewUser) (string, error) {
	enabled := true
	status, loc, err := k.do(ctx, http.MethodPost, "/users", kcUser{
		Username: u.Email, Email: u.Email, FirstName: u.FirstName, LastName: u.LastName, Enabled: &enabled, EmailVerified: true,
	}, nil)
	switch {
	case err != nil:
		return "", err
	case status == http.StatusCreated && loc != "":
		return path.Base(loc), nil
	case status != http.StatusConflict:
		return "", unexpected("create user", status)
	}
	var found []kcUser
	status, _, err = k.do(ctx, http.MethodGet, "/users?exact=true&username="+url.QueryEscape(u.Email), nil, &found)
	if err != nil {
		return "", err
	}
	if status != http.StatusOK || len(found) == 0 {
		return "", unexpected("find user", status)
	}
	return found[0].ID, nil
}

// LinkGoogle implements Directory.
func (k *Keycloak) LinkGoogle(ctx context.Context, id, googleUserID, email string) error {
	body := map[string]string{"identityProvider": k.idp, "userId": googleUserID, "userName": email}
	status, _, err := k.do(ctx, http.MethodPost,
		"/users/"+url.PathEscape(id)+"/federated-identity/"+url.PathEscape(k.idp), body, nil)
	if err != nil {
		return err
	}
	if status != http.StatusNoContent && status != http.StatusCreated && status != http.StatusConflict {
		return unexpected("link identity", status)
	}
	return nil
}

// SetEnabled implements Directory.
func (k *Keycloak) SetEnabled(ctx context.Context, id string, enabled bool) error {
	status, _, err := k.do(ctx, http.MethodPut, "/users/"+url.PathEscape(id), kcUser{Enabled: &enabled}, nil)
	if err != nil {
		return err
	}
	if status != http.StatusNoContent {
		return unexpected("update user", status)
	}
	return nil
}

// DeleteUser implements Directory.
func (k *Keycloak) DeleteUser(ctx context.Context, id string) error {
	status, _, err := k.do(ctx, http.MethodDelete, "/users/"+url.PathEscape(id), nil, nil)
	if err != nil {
		return err
	}
	if status != http.StatusNoContent && status != http.StatusNotFound {
		return unexpected("delete user", status)
	}
	return nil
}

// GetUser implements Directory.
func (k *Keycloak) GetUser(ctx context.Context, id string) (User, error) {
	var u kcUser
	status, _, err := k.do(ctx, http.MethodGet, "/users/"+url.PathEscape(id), nil, &u)
	switch {
	case err != nil:
		return User{}, err
	case status == http.StatusNotFound:
		return User{}, ErrNotFound
	case status != http.StatusOK:
		return User{}, unexpected("get user", status)
	}
	return User{ID: u.ID, Email: u.Email, FirstName: u.FirstName, LastName: u.LastName}, nil
}
