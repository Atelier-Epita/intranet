package invoice

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/finance/internal/access"
	"github.com/Atelier-Epita/intranet/services/finance/internal/clients"
	"github.com/Atelier-Epita/intranet/services/finance/internal/party"
	"github.com/Atelier-Epita/intranet/services/finance/internal/settings"
	"github.com/Atelier-Epita/intranet/services/finance/internal/store"
)

// Event types published on finance.invoice.v1.
const (
	EventCreated        = "finance.invoice.created"
	EventUpdated        = "finance.invoice.updated"
	EventDeleted        = "finance.invoice.deleted"
	EventIssued         = "finance.invoice.issued"
	EventPaymentApplied = "finance.invoice.payment_applied"
	EventCredited       = "finance.invoice.credited"
	EventArchived       = "finance.invoice.archived"
)

// Organization returns the seller identity (authz organisation settings).
type Organization interface {
	Organization(ctx context.Context) (clients.Organization, error)
}

// Files archives documents.
type Files interface {
	Upload(ctx context.Context, owner string, parents []string, name, purpose string, data []byte) (string, error)
}

// Platform is the e-invoicing platform (PA/PDP) adapter.
type Platform interface {
	// Submit transmits an issued invoice; it returns the platform state and reference.
	Submit(ctx context.Context, inv Invoice, facturX []byte) (state, ref string, err error)
}

// Service handles invoices and credit notes.
type Service struct {
	Store     *store.Store
	Customers *party.Service
	Keys      party.Keyring
	Settings  *settings.Service
	Org       Organization
	Files     Files
	Platform  Platform
	TZ        *time.Location
	Log       *slog.Logger
	Now       func() time.Time
}

func (s *Service) now() time.Time {
	if s.Now != nil {
		return s.Now().UTC()
	}
	return time.Now().UTC()
}

func (s *Service) tz() *time.Location {
	if s.TZ != nil {
		return s.TZ
	}
	return time.UTC
}

var (
	errNotFound   = problem.NotFound("invoice_not_found", "invoice not found")
	errImmutable  = problem.Conflict("invoice_issued", "issued invoices are immutable, issue a credit note")
	errConcurrent = problem.Conflict("concurrent_modification", "invoice was modified concurrently, retry")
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

// Load returns a live invoice.
func (s *Service) Load(ctx context.Context, id string) (Invoice, error) {
	if !ids.Valid(id) {
		return Invoice{}, errNotFound
	}
	inv, found, err := store.Get[Invoice](ctx, s.Store.Invoices, store.ByID(id))
	switch {
	case err != nil:
		return inv, unavailable(err)
	case !found || inv.DeletedAt != nil:
		return inv, errNotFound
	}
	return inv, nil
}

// Prepare validates in and returns a new, unsaved draft invoice.
func (s *Service) Prepare(ctx context.Context, in Input) (Invoice, error) {
	now := s.now()
	inv := Invoice{ID: ids.New(), Version: 1, Kind: KindInvoice, Status: StatusDraft,
		CreatedBy: principal.FromContext(ctx).ID, CreatedAt: now}
	return inv, inv.apply(in)
}

// Create stores a prepared draft.
func (s *Service) Create(ctx context.Context, inv Invoice) (Invoice, error) {
	return inv, s.save(ctx, &inv, "create", EventCreated)
}

// Update replaces the editable fields of a draft.
func (s *Service) Update(ctx context.Context, inv Invoice, in Input) (Invoice, error) {
	if inv.Issued() {
		return inv, errImmutable
	}
	if inv.Kind == KindCreditNote {
		in.SiteID, in.ProjectID, in.CustomerID = inv.SiteID, inv.ProjectID, inv.CustomerID
	}
	if err := inv.apply(in); err != nil {
		return inv, err
	}
	inv.Version++
	return inv, s.save(ctx, &inv, "update", EventUpdated)
}

// Delete soft-deletes a draft; issued invoices are never deleted (10-year archive).
func (s *Service) Delete(ctx context.Context, inv Invoice) error {
	if inv.Issued() {
		return errImmutable
	}
	now := s.now()
	inv.DeletedAt = &now
	inv.Version++
	return s.save(ctx, &inv, "delete", EventDeleted)
}

// Data is the payload of the finance.invoice events (no personal data).
type Data struct {
	InvoiceID   string `json:"invoice_id"`
	SiteID      string `json:"site_id"`
	ProjectID   string `json:"project_id,omitempty"`
	CustomerID  string `json:"customer_id,omitempty"`
	Kind        string `json:"kind"`
	Status      string `json:"status"`
	Number      string `json:"number,omitempty"`
	GrossCents  int64  `json:"gross_cents"`
	PaidCents   int64  `json:"paid_cents"`
	CreditedID  string `json:"credited_invoice_id,omitempty"`
	FileID      string `json:"file_id,omitempty"`
	AmountCents int64  `json:"amount_cents,omitempty"`
}

func dataOf(inv Invoice) Data {
	d := Data{InvoiceID: inv.ID, SiteID: inv.SiteID, ProjectID: inv.ProjectID, CustomerID: inv.CustomerID, Kind: inv.Kind,
		Status: inv.Status, Number: inv.Number, GrossCents: inv.Totals.GrossCents, PaidCents: inv.PaidCents,
		CreditedID: inv.CreditedInvoiceID}
	if inv.PDF != nil {
		d.FileID = inv.PDF.FileID
	}
	return d
}

// event returns the event and audit effects of an action on inv.
func event(ctx context.Context, inv Invoice, typ, action string) store.Effects {
	return store.Effects{
		Events: []store.Event{{Type: typ, Subject: inv.ID, Site: inv.SiteID, Data: dataOf(inv)}},
		Audit:  []audit.Record{store.Record(ctx, "finance.invoice."+action, inv.ARN().String())},
	}
}

func (s *Service) save(ctx context.Context, inv *Invoice, action, typ string) error {
	inv.UpdatedAt = s.now()
	err := s.Store.Tx(ctx, func(ctx context.Context) (store.Effects, error) {
		return event(ctx, *inv, typ, action), store.Put(ctx, s.Store.Invoices, inv.ID, inv.Version, inv)
	})
	if err != nil {
		return unavailable(err)
	}
	return nil
}

// Filter narrows a list.
type Filter struct {
	Scope    authzclient.Scope
	Site     string
	Project  string
	Customer string
	Status   string
	Kind     string
}

// List returns a page of live invoices within the scope.
func (s *Service) List(ctx context.Context, f Filter, after string, limit int) ([]Invoice, error) {
	d := mongox.NotDeleted(bson.D{})
	for _, kv := range [][2]string{{"site_id", f.Site}, {"project_id", f.Project}, {"customer_id", f.Customer},
		{"status", f.Status}, {"kind", f.Kind}} {
		if kv[1] != "" {
			d = append(d, bson.E{Key: kv[0], Value: kv[1]})
		}
	}
	if sc := access.ScopeFilter(f.Scope); sc != nil {
		d = append(d, sc...)
	}
	out, err := store.Page[Invoice](ctx, s.Store.Invoices, d, after, limit)
	if err != nil {
		return nil, unavailable(err)
	}
	return out, nil
}

// CreatedEffects returns the effects of creating the draft inv in another transaction (quote
// conversion).
func CreatedEffects(ctx context.Context, inv Invoice) store.Effects {
	return event(ctx, inv, EventCreated, "create")
}

// SellerOf returns the current seller identity (empty name when the organisation is not set up).
func (s *Service) SellerOf(ctx context.Context) (Seller, settings.Settings) {
	cfg, err := s.Settings.Get(ctx)
	if err != nil {
		return Seller{}, settings.Defaults()
	}
	sl, _ := s.seller(ctx, cfg)
	return sl, cfg
}
