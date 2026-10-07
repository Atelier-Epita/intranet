// Package wise reads balances and statements from the Wise Platform API with a read-only API token.
//
// Endpoints: GET /v2/profiles, GET /v4/profiles/{profileId}/balances?types=STANDARD and
// GET /v1/profiles/{profileId}/balance-statements/{balanceId}/statement.json. Balance statements of
// EU/UK profiles require strong customer authentication: Wise answers 403 with a one-time token in
// the x-2fa-approval header, which is signed with the private key whose public part was uploaded to
// Wise, then the call is replayed (see sca.go).
package wise

import (
	"context"
	"crypto/rsa"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/Atelier-Epita/intranet/services/bank-sync/internal/provider"
)

// Name is the provider identifier.
const Name = "wise"

// window is the statement interval requested per call (Wise allows up to 469 days).
const window = 180 * 24 * time.Hour

// Wise implements provider.Provider.
type Wise struct {
	BaseURL string
	Client  *provider.Client
	// SCAKey signs strong customer authentication challenges; nil disables SCA.
	SCAKey *rsa.PrivateKey
}

// New returns a Wise provider on baseURL (https://api.wise.com, sandbox
// https://api.sandbox.transferwise.tech).
func New(baseURL string, client *provider.Client, scaKey *rsa.PrivateKey) *Wise {
	return &Wise{BaseURL: strings.TrimRight(baseURL, "/"), Client: client, SCAKey: scaKey}
}

// Name implements provider.Provider.
func (w *Wise) Name() string { return Name }

type profile struct {
	ID   int64  `json:"id"`
	Type string `json:"type"`
}

type money struct {
	Value    json.Number `json:"value"`
	Currency string      `json:"currency"`
}

type balance struct {
	ID       int64  `json:"id"`
	Currency string `json:"currency"`
	Name     string `json:"name"`
	Amount   money  `json:"amount"`
}

func (w *Wise) get(ctx context.Context, token, path string, out any) error {
	req := provider.Request{Method: http.MethodGet, URL: w.BaseURL + path,
		Header: http.Header{"Authorization": {"Bearer " + token}}}
	err := w.Client.Do(ctx, req, out)
	if err != nil && provider.HTTPStatus(err) == http.StatusForbidden {
		err = w.approve(ctx, req, err, out)
	}
	if errors.Is(err, ErrSCA) {
		return err
	}
	switch provider.HTTPStatus(err) {
	case http.StatusUnauthorized:
		return fmt.Errorf("%w: %w", provider.ErrCredentials, err)
	case http.StatusForbidden:
		return fmt.Errorf("%w: %w", provider.ErrConsent, err)
	}
	return err
}

func (w *Wise) profiles(ctx context.Context, token string) ([]profile, error) {
	var ps []profile
	if err := w.get(ctx, token, "/v2/profiles", &ps); err != nil {
		return nil, err
	}
	return ps, nil
}

// Start validates the API token by listing its profiles; the session is ready immediately.
func (w *Wise) Start(ctx context.Context, in provider.Start) (provider.Started, error) {
	token := strings.TrimSpace(in.Token)
	if token == "" {
		return provider.Started{}, fmt.Errorf("%w: token required", provider.ErrInput)
	}
	if _, err := w.profiles(ctx, token); err != nil {
		return provider.Started{}, err
	}
	return provider.Started{Session: &provider.Session{Secret: token}}, nil
}

// Complete is not used: Wise has no redirect flow for API tokens.
func (w *Wise) Complete(context.Context, string) (provider.Session, error) {
	return provider.Session{}, provider.ErrUnsupported
}

// Revoke does nothing: API tokens are revoked by their owner in Wise.
func (w *Wise) Revoke(context.Context, provider.Session) error { return nil }

// Accounts lists the standard balances of every profile; the reference is "profile/balance/currency".
func (w *Wise) Accounts(ctx context.Context, s provider.Session) ([]provider.Account, error) {
	ps, err := w.profiles(ctx, s.Secret)
	if err != nil {
		return nil, err
	}
	var out []provider.Account
	now := time.Now().UTC()
	for _, p := range ps {
		var bs []balance
		if err := w.get(ctx, s.Secret, fmt.Sprintf("/v4/profiles/%d/balances?types=STANDARD", p.ID), &bs); err != nil {
			return nil, err
		}
		for _, b := range bs {
			cents, err := provider.ParseCents(b.Amount.Value.String())
			if err != nil {
				return nil, err
			}
			name := b.Name
			if name == "" {
				name = "Wise " + strings.ToLower(p.Type) + " " + b.Currency
			}
			out = append(out, provider.Account{
				Ref: fmt.Sprintf("%d/%d/%s", p.ID, b.ID, b.Currency), Name: name, Currency: b.Currency,
				Balance: &provider.Balance{AmountCents: cents, Currency: b.Amount.Currency, Type: "available", At: now},
			})
		}
	}
	return out, nil
}

type statement struct {
	Transactions []struct {
		Type            string `json:"type"`
		Date            string `json:"date"`
		Amount          money  `json:"amount"`
		ReferenceNumber string `json:"referenceNumber"`
		Details         struct {
			Type             string `json:"type"`
			Description      string `json:"description"`
			SenderName       string `json:"senderName"`
			PaymentReference string `json:"paymentReference"`
			Recipient        struct {
				Name string `json:"name"`
			} `json:"recipient"`
			Merchant struct {
				Name string `json:"name"`
			} `json:"merchant"`
		} `json:"details"`
	} `json:"transactions"`
}

func parseRef(ref string) (profileID, balanceID, currency string, err error) {
	parts := strings.Split(ref, "/")
	if len(parts) != 3 {
		return "", "", "", fmt.Errorf("%w: account reference %q", provider.ErrInput, ref)
	}
	for _, id := range parts[:2] {
		if _, err := strconv.ParseInt(id, 10, 64); err != nil {
			return "", "", "", fmt.Errorf("%w: account reference %q", provider.ErrInput, ref)
		}
	}
	return parts[0], parts[1], parts[2], nil
}

// Transactions reads the balance statement between from and to in windows of 180 days.
func (w *Wise) Transactions(ctx context.Context, s provider.Session, ref string, from, to time.Time) ([]provider.Transaction, error) {
	pid, bid, cur, err := parseRef(ref)
	if err != nil {
		return nil, err
	}
	var out []provider.Transaction
	end := provider.Day(to).Add(24*time.Hour - time.Millisecond)
	for start := provider.Day(from); start.Before(end); start = start.Add(window) {
		stop := start.Add(window - time.Millisecond)
		if stop.After(end) {
			stop = end
		}
		q := url.Values{"currency": {cur}, "type": {"COMPACT"},
			"intervalStart": {start.Format(time.RFC3339Nano)}, "intervalEnd": {stop.Format(time.RFC3339Nano)}}
		var st statement
		path := fmt.Sprintf("/v1/profiles/%s/balance-statements/%s/statement.json?%s", pid, bid, q.Encode())
		if err := w.get(ctx, s.Secret, path, &st); err != nil {
			return nil, err
		}
		for _, t := range st.Transactions {
			tx, err := convert(t.ReferenceNumber, t.Date, t.Amount, t.Details.Type)
			if err != nil {
				return nil, err
			}
			tx.Counterparty = first(t.Details.SenderName, t.Details.Recipient.Name, t.Details.Merchant.Name)
			tx.Remittance = first(t.Details.PaymentReference, t.Details.Description)
			out = append(out, tx)
		}
	}
	return out, nil
}

func convert(ref, date string, amount money, category string) (provider.Transaction, error) {
	if ref == "" {
		return provider.Transaction{}, errors.New("wise: transaction without reference number")
	}
	at, err := time.Parse(time.RFC3339Nano, date)
	if err != nil {
		return provider.Transaction{}, fmt.Errorf("wise: transaction date: %w", err)
	}
	cents, err := provider.ParseCents(amount.Value.String())
	if err != nil {
		return provider.Transaction{}, err
	}
	return provider.Transaction{ID: ref, BookingDate: provider.Day(at), AmountCents: cents,
		Currency: amount.Currency, Category: category}, nil
}

func first(vs ...string) string {
	for _, v := range vs {
		if v = strings.TrimSpace(v); v != "" {
			return v
		}
	}
	return ""
}
