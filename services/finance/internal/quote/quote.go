// Package quote implements quotes (devis): drafts with server-side totals, a status workflow,
// PDF rendering and conversion into a draft invoice.
package quote

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/clock"
	"github.com/Atelier-Epita/intranet/pkg/docstore"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/finance/internal/access"
	"github.com/Atelier-Epita/intranet/services/finance/internal/esign"
	"github.com/Atelier-Epita/intranet/services/finance/internal/invoice"
	"github.com/Atelier-Epita/intranet/services/finance/internal/layout"
	"github.com/Atelier-Epita/intranet/services/finance/internal/media"
	"github.com/Atelier-Epita/intranet/services/finance/internal/money"
	"github.com/Atelier-Epita/intranet/services/finance/internal/store"
	"github.com/Atelier-Epita/intranet/services/finance/internal/template"
	"github.com/Atelier-Epita/intranet/services/finance/internal/valid"
)

// Statuses.
const (
	StatusDraft   = "draft"
	StatusSent    = "sent"
	StatusSigned  = "signed" // by the customer, in Documenso only
	StatusRefused = "rejected"
	StatusExpired = "expired"
)

// transitions are the moves made by hand: a quote becomes signed through Apply only.
var transitions = map[string][]string{
	StatusDraft:   {StatusSent},
	StatusSent:    {StatusDraft, StatusRefused, StatusExpired},
	StatusExpired: {StatusDraft},
	StatusRefused: {StatusDraft},
	StatusSigned:  {},
}

// Transitions lists the statuses q may be moved to by hand.
func (q Quote) Transitions() []string { return transitions[q.Status] }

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
	OrderID    string       `bson:"order_id,omitempty" json:"order_id,omitempty"`
	Number     string       `bson:"number" json:"number"`
	Status     string       `bson:"status" json:"status"`
	Subject    string       `bson:"subject" json:"subject"`
	Lines      []money.Line `bson:"lines" json:"lines"`
	Totals     money.Totals `bson:"totals" json:"totals"`
	// Print is how the PDF shows the lines, frozen with them.
	Print      layout.Print `bson:"print" json:"print"`
	Notes      string       `bson:"notes,omitempty" json:"notes,omitempty"`
	ValidUntil string       `bson:"valid_until" json:"valid_until"`
	InvoiceID  string       `bson:"invoice_id,omitempty" json:"invoice_id,omitempty"`
	// Signing is the signature request in progress, Signature its outcome.
	Signing   *esign.Request   `bson:"signing,omitempty" json:"signing,omitempty"`
	Signature *esign.Signature `bson:"signature,omitempty" json:"signature,omitempty"`
	// TemplateID is the template version it was sent with; drafts follow the current one.
	TemplateID   string              `bson:"template_id,omitempty" json:"-"`
	SearchTerms  []string            `bson:"search_terms" json:"-"`
	CreatedBy    string              `bson:"created_by" json:"created_by"`
	CreatedAt    time.Time           `bson:"created_at" json:"created_at"`
	UpdatedAt    time.Time           `bson:"updated_at" json:"updated_at"`
	DeletedAt    *time.Time          `bson:"deleted_at" json:"-"`
	Capabilities access.Capabilities `bson:"-" json:"capabilities,omitempty"`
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
	// Print keeps its value when missing (at creation, the default one).
	Print      *layout.Print `json:"print"`
	Notes      string        `json:"notes"`
	ValidUntil string        `json:"valid_until"`
	// OrderID links a new quote to its sales order (set at creation only).
	OrderID string `json:"order_id"`
}

func (q *Quote) apply(in Input, today string) error {
	f := valid.Fields(money.Validate(in.Lines, false))
	in.Subject, in.Notes = strings.TrimSpace(in.Subject), strings.TrimSpace(in.Notes)
	f.Check(arn.ValidSlug(in.SiteID), "site_id", "invalid")
	f.Check(valid.OptionalID(in.ProjectID), "project_id", "invalid")
	f.Check(valid.OptionalID(in.CustomerID), "customer_id", "invalid")
	f.Check(valid.OptionalID(in.OrderID), "order_id", "invalid")
	f.Check(valid.Max(in.Subject, 300), "subject", "max")
	f.Check(valid.Max(in.Notes, 2000), "notes", "max")
	f.Check(in.Print == nil || in.Print.Valid(), "print.options", "oneof")
	f.Check(valid.Date(in.ValidUntil) && in.ValidUntil >= today, "valid_until", "date")
	if err := f.Err(); err != nil {
		return err
	}
	q.SiteID, q.ProjectID, q.CustomerID, q.Subject = in.SiteID, in.ProjectID, in.CustomerID, in.Subject
	q.Lines, q.Notes, q.ValidUntil = in.Lines, in.Notes, in.ValidUntil
	if q.Lines == nil {
		q.Lines = []money.Line{}
	}
	money.AssignIDs(q.Lines)
	q.Totals = money.Compute(q.Lines)
	q.Print = q.Print.OrDefault()
	if in.Print != nil {
		q.Print = in.Print.OrDefault()
	}
	return nil
}

// Service handles quotes.
type Service struct {
	Store    *store.Store
	Invoices *invoice.Service
	Esign    *esign.Service
	// Templates prints the quotes.
	Templates *template.Service
	Media     *media.Service
	TZ        *time.Location
	Clock     clock.Func
}

func (s *Service) today() string { return s.Clock.Now().In(s.TZ).Format(time.DateOnly) }

var (
	errNotFound = problem.NotFound("quote_not_found", "quote not found")
	errNotDraft = problem.Conflict("quote_not_draft", "only draft quotes can be edited or deleted")
)

// Load returns a live quote.
func (s *Service) Load(ctx context.Context, id string) (Quote, error) {
	return store.Load[Quote](ctx, s.Store.Quotes, id, errNotFound)
}

// Prepare validates in and returns a new, unsaved draft quote.
func (s *Service) Prepare(ctx context.Context, in Input) (Quote, error) {
	return s.PrepareFrom(ctx, in, nil)
}

// PrepareFrom is Prepare for lines edited from known ones: the files of known are not checked again.
func (s *Service) PrepareFrom(ctx context.Context, in Input, known []money.Line) (Quote, error) {
	q := Quote{ID: ids.New(), Version: 1, Status: StatusDraft, CreatedBy: principal.FromContext(ctx).ID, CreatedAt: s.Clock.Now(),
		OrderID: in.OrderID}
	if err := q.apply(in, s.today()); err != nil {
		return q, err
	}
	return q, s.Media.Resolve(ctx, q.Lines, known)
}

// Create numbers (D-<SITE>-<YYYY>-<NNNN>) and stores a prepared quote.
func (s *Service) Create(ctx context.Context, q Quote) (Quote, error) {
	year := s.today()[:4]
	key := "quote-" + q.SiteID + "-" + year
	if err := s.Store.EnsureCounter(ctx, key); err != nil {
		return q, store.Problem(err, "quote")
	}
	q.UpdatedAt = s.Clock.Now()
	err := s.Store.TxEffects(ctx, func(ctx context.Context) (docstore.Effects, error) {
		n, err := s.Store.NextSeq(ctx, key)
		if err != nil {
			return docstore.Effects{}, err
		}
		q.Number = fmt.Sprintf("D-%s-%s-%04d", strings.ToUpper(q.SiteID), year, n)
		q.SearchTerms = s.Store.Index.Terms(q.Number, q.Subject)
		return s.effects(ctx, q, EventCreated, "create"), store.Put(ctx, s.Store.Quotes, q.ID, q.Version, q)
	})
	return q, store.Problem(err, "quote")
}

// Update replaces the editable fields of a draft.
func (s *Service) Update(ctx context.Context, q Quote, in Input) (Quote, error) {
	if q.Status != StatusDraft {
		return q, errNotDraft
	}
	known := q.Lines
	if err := q.apply(in, s.today()); err != nil {
		return q, err
	}
	if err := s.Media.Resolve(ctx, q.Lines, known); err != nil {
		return q, err
	}
	return q, s.save(ctx, &q, EventUpdated, "update")
}

// Delete soft-deletes a draft.
func (s *Service) Delete(ctx context.Context, q Quote) error {
	if q.Status != StatusDraft {
		return errNotDraft
	}
	now := s.Clock.Now()
	q.DeletedAt = &now
	return s.save(ctx, &q, EventDeleted, "delete")
}

// ChangeStatus moves q to status to.
func (s *Service) ChangeStatus(ctx context.Context, q Quote, to string) (Quote, error) {
	if _, ok := transitions[to]; !ok {
		return q, problem.Validation(map[string]string{"status": "invalid"})
	}
	if to == StatusSigned {
		return q, problem.Conflict("signature_required", "a quote is signed by its customer through a signature request")
	}
	if q.Signing != nil {
		var err error
		if q, err = s.closeRequest(ctx, q); err != nil {
			return q, err
		}
	}
	if !slices.Contains(transitions[q.Status], to) {
		return q, problem.Conflict("invalid_transition", "the quote cannot move from "+q.Status+" to "+to)
	}
	if to == StatusSent && (q.CustomerID == "" || len(q.Lines) == 0) {
		return q, problem.Validation(map[string]string{"customer_id": "required", "lines": "required"})
	}
	switch to {
	case StatusSent:
		v, err := s.Templates.Current(ctx)
		if err != nil {
			return q, err
		}
		q.TemplateID = v.ID
	case StatusDraft:
		q.TemplateID = ""
	}
	q.Status = to
	return q, s.save(ctx, &q, EventStatusChanged, "status")
}

func (s *Service) save(ctx context.Context, q *Quote, typ, action string) error {
	q.Version++
	q.UpdatedAt = s.Clock.Now()
	q.SearchTerms = s.Store.Index.Terms(q.Number, q.Subject)
	err := s.Store.Save(ctx, s.Store.Quotes, q.ID, q.Version, q, s.effects(ctx, *q, typ, action))
	return store.Problem(err, "quote")
}

// Data is the payload of the finance.quote events.
type Data struct {
	QuoteID    string `json:"quote_id"`
	SiteID     string `json:"site_id"`
	ProjectID  string `json:"project_id,omitempty"`
	CustomerID string `json:"customer_id,omitempty"`
	OrderID    string `json:"order_id,omitempty"`
	Number     string `json:"number"`
	Status     string `json:"status"`
	GrossCents int64  `json:"gross_cents"`
	InvoiceID  string `json:"invoice_id,omitempty"`
}

func (s *Service) effects(ctx context.Context, q Quote, typ, action string) docstore.Effects {
	return s.Store.Change(ctx, docstore.Event{Type: typ, Subject: q.ID, Site: q.SiteID, Data: Data{QuoteID: q.ID, SiteID: q.SiteID,
		ProjectID: q.ProjectID, CustomerID: q.CustomerID, OrderID: q.OrderID, Number: q.Number, Status: q.Status,
		GrossCents: q.Totals.GrossCents, InvoiceID: q.InvoiceID}}, "finance.quote."+action, q.ARN())
}
