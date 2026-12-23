package invoice

import (
	"context"
	"log/slog"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/clock"
	"github.com/Atelier-Epita/intranet/pkg/cryptox"
	"github.com/Atelier-Epita/intranet/pkg/docstore"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/finance/internal/clients"
	"github.com/Atelier-Epita/intranet/services/finance/internal/esign"
	"github.com/Atelier-Epita/intranet/services/finance/internal/media"
	"github.com/Atelier-Epita/intranet/services/finance/internal/money"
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
	EventSigned         = "finance.invoice.signed"
	EventSigningChanged = "finance.invoice.signing_changed"
)

// Organization returns the seller identity (authz organisation settings).
type Organization interface {
	Organization(ctx context.Context) (clients.Organization, error)
}

// Files archives documents.
type Files interface {
	Upload(ctx context.Context, owner string, parents []string, name, purpose string, data []byte) (string, error)
	Content(ctx context.Context, id string) ([]byte, error)
}

// Service handles invoices and credit notes.
type Service struct {
	Store     *store.Store
	Customers *party.Service
	Keys      *cryptox.Keyring
	Settings  *settings.Service
	Org       Organization
	Files     Files
	Media     *media.Service
	Esign     *esign.Service
	TZ        *time.Location
	Log       *slog.Logger
	Clock     clock.Func
}

var (
	errNotFound  = problem.NotFound("invoice_not_found", "invoice not found")
	errImmutable = problem.Conflict("invoice_issued", "issued invoices are immutable, issue a credit note")
)

// Load returns a live invoice.
func (s *Service) Load(ctx context.Context, id string) (Invoice, error) {
	return store.Load[Invoice](ctx, s.Store.Invoices, id, errNotFound)
}

// Prepare validates in and returns a new, unsaved draft invoice.
func (s *Service) Prepare(ctx context.Context, in Input) (Invoice, error) {
	return s.PrepareFrom(ctx, in, nil)
}

// PrepareFrom is Prepare for lines copied or edited from known ones: the files of known are not
// checked again.
func (s *Service) PrepareFrom(ctx context.Context, in Input, known []money.Line) (Invoice, error) {
	inv := Invoice{ID: ids.New(), Version: 1, Kind: KindInvoice, Status: StatusDraft,
		CreatedBy: principal.FromContext(ctx).ID, CreatedAt: s.Clock.Now(), OrderID: in.OrderID}
	if err := inv.apply(in); err != nil {
		return inv, err
	}
	return inv, s.Media.Resolve(ctx, inv.Lines, known)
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
	known := inv.Lines
	if err := inv.apply(in); err != nil {
		return inv, err
	}
	if err := s.Media.Resolve(ctx, inv.Lines, known); err != nil {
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
	now := s.Clock.Now()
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
	OrderID     string `json:"order_id,omitempty"`
	QuoteID     string `json:"quote_id,omitempty"`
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
	d := Data{InvoiceID: inv.ID, SiteID: inv.SiteID, ProjectID: inv.ProjectID, CustomerID: inv.CustomerID,
		OrderID: inv.OrderID, QuoteID: inv.QuoteID, Kind: inv.Kind,
		Status: inv.Status, Number: inv.Number, GrossCents: inv.Totals.GrossCents, PaidCents: inv.PaidCents,
		CreditedID: inv.CreditedInvoiceID}
	if inv.PDF != nil {
		d.FileID = inv.PDF.FileID
	}
	return d
}

// Effects returns the event and audit record of an action on inv.
func (s *Service) Effects(ctx context.Context, inv Invoice, typ, action string) docstore.Effects {
	return s.Store.Change(ctx, docstore.Event{Type: typ, Subject: inv.ID, Site: inv.SiteID, Data: dataOf(inv)},
		"finance.invoice."+action, inv.ARN())
}

func (s *Service) save(ctx context.Context, inv *Invoice, action, typ string) error {
	inv.UpdatedAt = s.Clock.Now()
	inv.SearchTerms = s.Store.Index.Terms(inv.Texts()...)
	err := s.Store.Save(ctx, s.Store.Invoices, inv.ID, inv.Version, inv, s.Effects(ctx, *inv, typ, action))
	return store.Problem(err, "invoice")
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
