// Package quote implements quotes (devis): drafts with server-side totals, a status workflow,
// PDF rendering and conversion into a draft invoice.
package quote

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/finance/internal/access"
	"github.com/Atelier-Epita/intranet/services/finance/internal/invoice"
	"github.com/Atelier-Epita/intranet/services/finance/internal/money"
	"github.com/Atelier-Epita/intranet/services/finance/internal/store"
)

// Statuses (French slugs).
const (
	StatusDraft    = "brouillon"
	StatusSent     = "envoye"
	StatusAccepted = "accepte"
	StatusRefused  = "refuse"
	StatusExpired  = "expire"
)

var transitions = map[string][]string{
	StatusDraft:    {StatusSent},
	StatusSent:     {StatusDraft, StatusAccepted, StatusRefused, StatusExpired},
	StatusExpired:  {StatusDraft},
	StatusRefused:  {StatusDraft},
	StatusAccepted: {},
}

// ValidStatus reports whether s is a known status.
func ValidStatus(s string) bool { _, ok := transitions[s]; return ok }

// Event types published on finance.quote.v1.
const (
	EventCreated       = "finance.quote.created"
	EventUpdated       = "finance.quote.updated"
	EventStatusChanged = "finance.quote.status_changed"
	EventConverted     = "finance.quote.converted"
	EventDeleted       = "finance.quote.deleted"
)

// Quote is a quote.
type Quote struct {
	ID         string       `bson:"_id" json:"id"`
	Version    int64        `bson:"version" json:"version"`
	SiteID     string       `bson:"site_id" json:"site_id"`
	ProjectID  string       `bson:"project_id,omitempty" json:"project_id,omitempty"`
	CustomerID string       `bson:"customer_id,omitempty" json:"customer_id,omitempty"`
	Number     string       `bson:"number" json:"number"`
	Status     string       `bson:"status" json:"status"`
	Subject    string       `bson:"subject" json:"subject"`
	Lines      []money.Line `bson:"lines" json:"lines"`
	Totals     money.Totals `bson:"totals" json:"totals"`
	Notes      string       `bson:"notes,omitempty" json:"notes,omitempty"`
	ValidUntil string       `bson:"valid_until" json:"valid_until"`
	InvoiceID  string       `bson:"invoice_id,omitempty" json:"invoice_id,omitempty"`
	CreatedBy  string       `bson:"created_by" json:"created_by"`
	CreatedAt  time.Time    `bson:"created_at" json:"created_at"`
	UpdatedAt  time.Time    `bson:"updated_at" json:"updated_at"`
	DeletedAt  *time.Time   `bson:"deleted_at" json:"-"`
}

// ARN returns the identifier of q.
func (q Quote) ARN() arn.ARN { return access.ARN(access.TypeQuote, q.SiteID, q.ID) }

// Parents returns the authz parents of q.
func (q Quote) Parents() []arn.ARN { return access.Parents(q.SiteID, q.ProjectID) }

// Input holds the editable fields.
type Input struct {
	SiteID     string       `json:"site_id"`
	ProjectID  string       `json:"project_id"`
	CustomerID string       `json:"customer_id"`
	Subject    string       `json:"subject"`
	Lines      []money.Line `json:"lines"`
	Notes      string       `json:"notes"`
	ValidUntil string       `json:"valid_until"`
}

func (q *Quote) apply(in Input, today string) error {
	f := money.Validate(in.Lines, false)
	in.Subject, in.Notes = strings.TrimSpace(in.Subject), strings.TrimSpace(in.Notes)
	check := func(ok bool, key, reason string) {
		if !ok {
			f[key] = reason
		}
	}
	check(access.ValidSite(in.SiteID), "site_id", "invalid")
	check(in.ProjectID == "" || ids.Valid(in.ProjectID), "project_id", "invalid")
	check(in.CustomerID == "" || ids.Valid(in.CustomerID), "customer_id", "invalid")
	check(len([]rune(in.Subject)) <= 300, "subject", "max")
	check(len([]rune(in.Notes)) <= 2000, "notes", "max")
	check(invoice.ValidDate(in.ValidUntil) && in.ValidUntil >= today, "valid_until", "date")
	if len(f) > 0 {
		return problem.Validation(f)
	}
	q.SiteID, q.ProjectID, q.CustomerID, q.Subject = in.SiteID, in.ProjectID, in.CustomerID, in.Subject
	q.Lines, q.Notes, q.ValidUntil = in.Lines, in.Notes, in.ValidUntil
	if q.Lines == nil {
		q.Lines = []money.Line{}
	}
	q.Totals = money.Compute(q.Lines)
	return nil
}

// Service handles quotes.
type Service struct {
	Store    *store.Store
	Invoices *invoice.Service
	TZ       *time.Location
	Now      func() time.Time
}

func (s *Service) now() time.Time {
	if s.Now != nil {
		return s.Now().UTC()
	}
	return time.Now().UTC()
}

func (s *Service) today() string {
	tz := s.TZ
	if tz == nil {
		tz = time.UTC
	}
	return s.now().In(tz).Format(time.DateOnly)
}

var (
	errNotFound   = problem.NotFound("quote_not_found", "quote not found")
	errNotDraft   = problem.Conflict("quote_not_draft", "only draft quotes can be edited or deleted")
	errConcurrent = problem.Conflict("concurrent_modification", "quote was modified concurrently, retry")
)

func unavailable(err error) error {
	if errors.Is(err, store.ErrConflict) {
		return errConcurrent
	}
	if p := problem.From(err); p.Status != 500 {
		return p
	}
	return problem.Unavailable("finance store unavailable").Wrap(err)
}

// Load returns a live quote.
func (s *Service) Load(ctx context.Context, id string) (Quote, error) {
	if !ids.Valid(id) {
		return Quote{}, errNotFound
	}
	q, found, err := store.Get[Quote](ctx, s.Store.Quotes, store.ByID(id))
	switch {
	case err != nil:
		return q, unavailable(err)
	case !found || q.DeletedAt != nil:
		return q, errNotFound
	}
	return q, nil
}

// Prepare validates in and returns a new, unsaved draft quote.
func (s *Service) Prepare(ctx context.Context, in Input) (Quote, error) {
	q := Quote{ID: ids.New(), Version: 1, Status: StatusDraft, CreatedBy: principal.FromContext(ctx).ID, CreatedAt: s.now()}
	return q, q.apply(in, s.today())
}

// Create numbers (D-<SITE>-<YYYY>-<NNNN>) and stores a prepared quote.
func (s *Service) Create(ctx context.Context, q Quote) (Quote, error) {
	year := s.today()[:4]
	key := "quote-" + q.SiteID + "-" + year
	if err := s.Store.EnsureCounter(ctx, key); err != nil {
		return q, unavailable(err)
	}
	q.UpdatedAt = s.now()
	err := s.Store.Tx(ctx, func(ctx context.Context) (store.Effects, error) {
		n, err := s.Store.NextSeq(ctx, key)
		if err != nil {
			return store.Effects{}, err
		}
		q.Number = fmt.Sprintf("D-%s-%s-%04d", strings.ToUpper(q.SiteID), year, n)
		return effects(ctx, q, EventCreated, "create"), store.Put(ctx, s.Store.Quotes, q.ID, q.Version, q)
	})
	if err != nil {
		return q, unavailable(err)
	}
	return q, nil
}

// Update replaces the editable fields of a draft.
func (s *Service) Update(ctx context.Context, q Quote, in Input) (Quote, error) {
	if q.Status != StatusDraft {
		return q, errNotDraft
	}
	if err := q.apply(in, s.today()); err != nil {
		return q, err
	}
	return q, s.save(ctx, &q, EventUpdated, "update")
}

// Delete soft-deletes a draft.
func (s *Service) Delete(ctx context.Context, q Quote) error {
	if q.Status != StatusDraft {
		return errNotDraft
	}
	now := s.now()
	q.DeletedAt = &now
	return s.save(ctx, &q, EventDeleted, "delete")
}

// ChangeStatus moves q to status to.
func (s *Service) ChangeStatus(ctx context.Context, q Quote, to string) (Quote, error) {
	if !ValidStatus(to) {
		return q, problem.Validation(map[string]string{"status": "invalid"})
	}
	if !slices.Contains(transitions[q.Status], to) {
		return q, problem.Conflict("invalid_transition", "the quote cannot move from "+q.Status+" to "+to)
	}
	if to == StatusSent && (q.CustomerID == "" || len(q.Lines) == 0) {
		return q, problem.Validation(map[string]string{"customer_id": "required", "lines": "required"})
	}
	q.Status = to
	return q, s.save(ctx, &q, EventStatusChanged, "status")
}

func (s *Service) save(ctx context.Context, q *Quote, typ, action string) error {
	q.Version++
	q.UpdatedAt = s.now()
	err := s.Store.Tx(ctx, func(ctx context.Context) (store.Effects, error) {
		return effects(ctx, *q, typ, action), store.Put(ctx, s.Store.Quotes, q.ID, q.Version, q)
	})
	if err != nil {
		return unavailable(err)
	}
	return nil
}

// Data is the payload of the finance.quote events.
type Data struct {
	QuoteID    string `json:"quote_id"`
	SiteID     string `json:"site_id"`
	ProjectID  string `json:"project_id,omitempty"`
	CustomerID string `json:"customer_id,omitempty"`
	Number     string `json:"number"`
	Status     string `json:"status"`
	GrossCents int64  `json:"gross_cents"`
	InvoiceID  string `json:"invoice_id,omitempty"`
}

func effects(ctx context.Context, q Quote, typ, action string) store.Effects {
	return store.Effects{
		Events: []store.Event{{Type: typ, Subject: q.ID, Site: q.SiteID, Data: Data{QuoteID: q.ID, SiteID: q.SiteID,
			ProjectID: q.ProjectID, CustomerID: q.CustomerID, Number: q.Number, Status: q.Status,
			GrossCents: q.Totals.GrossCents, InvoiceID: q.InvoiceID}}},
		Audit: []audit.Record{store.Record(ctx, "finance.quote."+action, q.ARN().String())},
	}
}

// Filter narrows a list.
type Filter struct {
	Scope    authzclient.Scope
	Site     string
	Project  string
	Customer string
	Status   string
}

// List returns a page of live quotes within the scope.
func (s *Service) List(ctx context.Context, f Filter, after string, limit int) ([]Quote, error) {
	d := mongox.NotDeleted(bson.D{})
	for _, kv := range [][2]string{{"site_id", f.Site}, {"project_id", f.Project}, {"customer_id", f.Customer}, {"status", f.Status}} {
		if kv[1] != "" {
			d = append(d, bson.E{Key: kv[0], Value: kv[1]})
		}
	}
	if sc := access.ScopeFilter(f.Scope); sc != nil {
		d = append(d, sc...)
	}
	out, err := store.Page[Quote](ctx, s.Store.Quotes, d, after, limit)
	if err != nil {
		return nil, unavailable(err)
	}
	return out, nil
}
