// Package webhooks manages the Discord and generic webhooks of users and of the organisation.
// URLs and signing secrets are sealed with the keyring (subject = webhook ID; deletion shreds it).
package webhooks

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/clock"
	"github.com/Atelier-Epita/intranet/pkg/cryptox"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/model"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/store"
)

// Service manages webhooks.
type Service struct {
	Store     *store.Store
	Keys      *cryptox.Keyring
	Clock     clock.Func
	AllowHTTP bool
}

// Input describes a webhook to create.
type Input struct {
	Scope  string   `json:"scope"`
	Kind   string   `json:"kind"`
	Name   string   `json:"name"`
	URL    string   `json:"url"`
	Types  []string `json:"types"`
	Locale string   `json:"locale"`
}

// Patch is a partial update; nil fields are unchanged.
type Patch struct {
	Name         *string   `json:"name"`
	URL          *string   `json:"url"`
	Active       *bool     `json:"active"`
	Types        *[]string `json:"types"`
	Locale       *string   `json:"locale"`
	RotateSecret bool      `json:"rotate_secret"`
}

// View is the API representation of a webhook (never the URL nor the secret, except the secret
// right after creation or rotation).
type View struct {
	ID            string     `json:"id"`
	Scope         string     `json:"scope"`
	OwnerID       string     `json:"owner_id,omitempty"`
	Kind          string     `json:"kind"`
	Name          string     `json:"name"`
	URLHint       string     `json:"url_hint"`
	Types         []string   `json:"types"`
	Locale        string     `json:"locale"`
	Active        bool       `json:"active"`
	Version       int64      `json:"version"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
	LastStatus    string     `json:"last_status,omitempty"`
	LastAttemptAt *time.Time `json:"last_attempt_at,omitempty"`
	FailureCount  int        `json:"failure_count"`
	Secret        string     `json:"secret,omitempty"`
}

// ViewOf returns the view of w.
func ViewOf(w model.Webhook) View {
	return View{ID: w.ID, Scope: w.Scope, OwnerID: w.OwnerID, Kind: w.Kind, Name: w.Name, URLHint: w.URLHint,
		Types: w.Types, Locale: w.Locale, Active: w.Active, Version: w.Version, CreatedAt: w.CreatedAt, UpdatedAt: w.UpdatedAt,
		LastStatus: w.LastStatus, LastAttemptAt: w.LastAttemptAt, FailureCount: w.FailureCount}
}

// ErrNotFound is returned for an unknown webhook.
var ErrNotFound = problem.NotFound("webhook_not_found", "webhook not found")

func (s *Service) record(ctx context.Context, action string, w model.Webhook) audit.Record {
	return s.Store.Record(ctx, "notifications.webhook."+action, w.ARN().String()).WithRef("scope", w.Scope)
}

// Create stores a new webhook owned by owner (empty for the organisation).
func (s *Service) Create(ctx context.Context, in Input, owner string) (View, error) {
	fields := map[string]string{}
	hint, okURL := checkURL(in.Kind, in.URL, s.AllowHTTP)
	for f, bad := range map[string]bool{
		"scope": !validScope(in.Scope), "kind": !validKind(in.Kind), "name": !validName(in.Name), "url": !okURL,
		"locale": !validLocale(in.Locale), "types": !checkTypes(in.Types) || (in.Scope == model.ScopeUser && len(in.Types) > 0),
	} {
		if bad {
			fields[f] = "invalid"
		}
	}
	if err := problem.Invalid(fields); err != nil {
		return View{}, err
	}
	now := s.Clock.Now()
	by := principal.FromContext(ctx).UserID() //nolint:forbidigo // attribution
	w := model.Webhook{ID: ids.NewAt(now), Scope: in.Scope, OwnerID: owner, Kind: in.Kind, Name: in.Name, URLHint: hint,
		Types: uniq(in.Types), Locale: in.Locale, Active: true, Version: 1, CreatedBy: by, CreatedAt: now, UpdatedAt: now}
	if w.Locale == "" {
		w.Locale = "fr"
	}
	secret := ""
	if w.Kind == model.KindWebhook {
		secret = newSecret()
	}
	if err := s.seal(ctx, &w, in.URL, secret); err != nil {
		return View{}, err
	}
	err := s.Store.Tx(ctx, []audit.Record{s.record(ctx, "create", w)}, func(ctx context.Context) error {
		_, err := s.Store.Webhooks.InsertOne(ctx, w)
		return err
	})
	v := ViewOf(w)
	v.Secret = secret
	return v, err
}

// Names the values are sealed with; they must not change.
const (
	fieldURL    = "url"
	fieldSecret = "secret"
)

func (s *Service) seal(ctx context.Context, w *model.Webhook, url, secret string) error {
	var err error
	if url != "" {
		if w.URL, err = s.Keys.SealField(ctx, w.ID, fieldURL, url); err != nil {
			return problem.Unavailable("keyring unavailable").Wrap(err)
		}
	}
	if secret != "" {
		if w.Secret, err = s.Keys.SealField(ctx, w.ID, fieldSecret, secret); err != nil {
			return problem.Unavailable("keyring unavailable").Wrap(err)
		}
	}
	return nil
}

// Get returns a webhook.
func (s *Service) Get(ctx context.Context, id string) (model.Webhook, error) {
	w, found, err := mongox.Get[model.Webhook](ctx, s.Store.Webhooks, mongox.ByID(id))
	if err == nil && !found {
		err = ErrNotFound
	}
	return w, err
}

// List returns a page of webhooks of a scope (and owner for user webhooks), newest first.
func (s *Service) List(ctx context.Context, scope, owner, before string, limit int) ([]View, error) {
	f := bson.D{{Key: "scope", Value: scope}}
	if scope == model.ScopeUser {
		f = append(f, bson.E{Key: "owner_id", Value: owner})
	}
	ws, err := mongox.PageDesc[model.Webhook](ctx, s.Store.Webhooks, f, before, limit)
	out := make([]View, len(ws))
	for i, w := range ws {
		out[i] = ViewOf(w)
	}
	return out, err
}

// Open returns the clear URL and secret of w.
func (s *Service) Open(ctx context.Context, w model.Webhook) (url, secret string, err error) {
	if url, err = s.Keys.OpenField(ctx, w.ID, fieldURL, w.URL); err != nil {
		return "", "", err
	}
	if w.Secret != "" {
		secret, err = s.Keys.OpenField(ctx, w.ID, fieldSecret, w.Secret)
	}
	return url, secret, err
}
