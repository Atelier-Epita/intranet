// Package enablebanking reads accounts and transactions through the Enable Banking PSD2 AIS API
// (covers LCL). Calls are authenticated with an application JWT signed with the application private
// key; the user grants access through a redirect flow (POST /auth, then POST /sessions with the
// returned code), valid until the consent end.
package enablebanking

import (
	"context"
	"crypto/rsa"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/clock"
	"github.com/Atelier-Epita/intranet/services/bank-sync/internal/provider"
)

// Name is the provider identifier.
const Name = "enablebanking"

// maxPages bounds continuation loops.
const maxPages = 500

// EnableBanking implements provider.Provider.
type EnableBanking struct {
	BaseURL string
	AppID   string
	Key     *rsa.PrivateKey
	// PSUType is "business" or "personal".
	PSUType string
	Client  *provider.Client
	Clock   clock.Func
}

// New returns an Enable Banking provider on baseURL (https://api.enablebanking.com).
func New(baseURL, appID string, key *rsa.PrivateKey, psuType string, client *provider.Client) *EnableBanking {
	return &EnableBanking{BaseURL: strings.TrimRight(baseURL, "/"), AppID: appID, Key: key, PSUType: psuType, Client: client}
}

// Name implements provider.Provider.
func (e *EnableBanking) Name() string { return Name }

func (e *EnableBanking) call(ctx context.Context, method, path string, in, out any) error {
	jwt, err := token(e.AppID, e.Key, e.Clock.Now())
	if err != nil {
		return err
	}
	err = e.Client.Do(ctx, provider.Request{Method: method, URL: e.BaseURL + path, Body: in,
		Header: http.Header{"Authorization": {"Bearer " + jwt}}}, out)
	switch provider.HTTPStatus(err) {
	case http.StatusUnauthorized:
		return fmt.Errorf("%w: %w", provider.ErrCredentials, err)
	case http.StatusForbidden, http.StatusNotFound:
		return fmt.Errorf("%w: %w", provider.ErrConsent, err)
	}
	return err
}

// Start asks for an authorisation URL for the given bank (ASPSP).
func (e *EnableBanking) Start(ctx context.Context, in provider.Start) (provider.Started, error) {
	if in.Institution.Name == "" || in.Institution.Country == "" || in.RedirectURL == "" || in.State == "" {
		return provider.Started{}, fmt.Errorf("%w: institution, redirect URL and state required", provider.ErrInput)
	}
	body := map[string]any{
		"access":       map[string]string{"valid_until": in.ValidUntil.UTC().Format(time.RFC3339)},
		"aspsp":        map[string]string{"name": in.Institution.Name, "country": in.Institution.Country},
		"state":        in.State,
		"redirect_url": in.RedirectURL,
		"psu_type":     e.PSUType,
	}
	var out struct {
		URL string `json:"url"`
	}
	if err := e.call(ctx, http.MethodPost, "/auth", body, &out); err != nil {
		return provider.Started{}, err
	}
	if out.URL == "" {
		return provider.Started{}, fmt.Errorf("enablebanking: no authorisation URL")
	}
	return provider.Started{AuthURL: out.URL}, nil
}

type access struct {
	ValidUntil time.Time `json:"valid_until"`
}

// Complete creates the session from the authorisation code.
func (e *EnableBanking) Complete(ctx context.Context, code string) (provider.Session, error) {
	if code == "" {
		return provider.Session{}, fmt.Errorf("%w: code required", provider.ErrInput)
	}
	var out struct {
		SessionID string `json:"session_id"`
		Access    access `json:"access"`
	}
	if err := e.call(ctx, http.MethodPost, "/sessions", map[string]string{"code": code}, &out); err != nil {
		return provider.Session{}, err
	}
	if out.SessionID == "" {
		return provider.Session{}, fmt.Errorf("enablebanking: no session ID")
	}
	s := provider.Session{Secret: out.SessionID}
	if !out.Access.ValidUntil.IsZero() {
		v := out.Access.ValidUntil.UTC()
		s.ExpiresAt = &v
	}
	return s, nil
}

// Revoke deletes the session.
func (e *EnableBanking) Revoke(ctx context.Context, s provider.Session) error {
	return e.call(ctx, http.MethodDelete, "/sessions/"+url.PathEscape(s.Secret), nil, nil)
}

// uid decodes an account entry given as a string or as an object with a uid.
type uid string

func (u *uid) UnmarshalJSON(b []byte) error {
	var s string
	if json.Unmarshal(b, &s) == nil {
		*u = uid(s)
		return nil
	}
	var o struct {
		UID string `json:"uid"`
	}
	if err := json.Unmarshal(b, &o); err != nil {
		return err
	}
	*u = uid(o.UID)
	return nil
}

type amount struct {
	Amount   string `json:"amount"`
	Currency string `json:"currency"`
}

// Accounts reads the session accounts with their details and balances.
func (e *EnableBanking) Accounts(ctx context.Context, s provider.Session) ([]provider.Account, error) {
	var sess struct {
		Status   string `json:"status"`
		Accounts []uid  `json:"accounts"`
	}
	if err := e.call(ctx, http.MethodGet, "/sessions/"+url.PathEscape(s.Secret), nil, &sess); err != nil {
		return nil, err
	}
	if sess.Status != "" && sess.Status != "AUTHORIZED" {
		return nil, fmt.Errorf("%w: session %s", provider.ErrConsent, strings.ToLower(sess.Status))
	}
	out := make([]provider.Account, 0, len(sess.Accounts))
	for _, id := range sess.Accounts {
		a, err := e.account(ctx, string(id))
		if err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, nil
}

func (e *EnableBanking) account(ctx context.Context, id string) (provider.Account, error) {
	base := "/accounts/" + url.PathEscape(id)
	var det struct {
		Name      string `json:"name"`
		Currency  string `json:"currency"`
		AccountID struct {
			IBAN string `json:"iban"`
		} `json:"account_id"`
	}
	if err := e.call(ctx, http.MethodGet, base+"/details", nil, &det); err != nil {
		return provider.Account{}, err
	}
	var bal struct {
		Balances []struct {
			Amount        amount `json:"balance_amount"`
			Type          string `json:"balance_type"`
			ReferenceDate string `json:"reference_date"`
		} `json:"balances"`
	}
	if err := e.call(ctx, http.MethodGet, base+"/balances", nil, &bal); err != nil {
		return provider.Account{}, err
	}
	a := provider.Account{Ref: id, Name: det.Name, IBAN: det.AccountID.IBAN, Currency: det.Currency}
	best := len(balancePriority)
	for _, b := range bal.Balances {
		rank := rankOf(b.Type)
		if rank >= best {
			continue
		}
		cents, err := provider.ParseCents(b.Amount.Amount)
		if err != nil {
			return a, err
		}
		at := e.Clock.Now()
		if d, err := time.Parse(time.DateOnly, b.ReferenceDate); err == nil {
			at = d
		}
		best = rank
		a.Balance = &provider.Balance{AmountCents: cents, Currency: b.Amount.Currency, Type: b.Type, At: at}
	}
	return a, nil
}

// balancePriority orders the balance types (booked first); unknown types rank last but are kept.
var balancePriority = []string{"CLBD", "ITBD", "XPCD", "ITAV", "CLAV", "OPBD"}

func rankOf(typ string) int {
	if i := slices.Index(balancePriority, typ); i >= 0 {
		return i
	}
	return len(balancePriority) - 1
}
