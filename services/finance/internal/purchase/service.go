package purchase

import (
	"cmp"
	"context"
	"slices"
	"strings"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/clock"
	"github.com/Atelier-Epita/intranet/pkg/docstore"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/finance/internal/ledger"
	"github.com/Atelier-Epita/intranet/services/finance/internal/party"
	"github.com/Atelier-Epita/intranet/services/finance/internal/settings"
	"github.com/Atelier-Epita/intranet/services/finance/internal/store"
	"github.com/Atelier-Epita/intranet/services/finance/internal/valid"
)

// Service handles purchases.
type Service struct {
	Store     *store.Store
	Suppliers *party.Service
	Settings  *settings.Service
	Clock     clock.Func
}

var errNotFound = problem.NotFound("purchase_not_found", "purchase not found")

// Load returns a live purchase.
func (s *Service) Load(ctx context.Context, id string) (Purchase, error) {
	return store.Load[Purchase](ctx, s.Store.Purchases, id, errNotFound)
}

// requester is the user behind a request, API keys included; a project key stands for itself.
func requester(p principal.Principal) string { return cmp.Or(p.UserID(), p.ID) } //nolint:forbidigo // attribution

// Prepare validates in and returns a new, unsaved request of the user in ctx.
func (s *Service) Prepare(ctx context.Context, in Input) (Purchase, error) {
	p := Purchase{ID: ids.New(), Version: 1, Status: StatusRequested, RequestedBy: requester(principal.FromContext(ctx)), CreatedAt: s.Clock.Now()}
	return p, p.apply(in)
}

// Create stores a prepared request.
func (s *Service) Create(ctx context.Context, p Purchase) (Purchase, error) {
	return p, s.save(ctx, &p, EventRequested, "request")
}

// Update replaces the editable fields of a pending request.
func (s *Service) Update(ctx context.Context, p Purchase, in Input) (Purchase, error) {
	if p.Status != StatusRequested {
		return p, problem.Conflict("purchase_locked", "only pending requests can be edited")
	}
	in.SiteID = p.SiteID
	if err := p.apply(in); err != nil {
		return p, err
	}
	p.Version++
	return p, s.save(ctx, &p, EventUpdated, "update")
}

// transitions lists the statuses reachable through user actions.
var transitions = map[string][]string{
	StatusRequested: {StatusApproved, StatusRefused, StatusCancelled},
	StatusApproved:  {StatusOrdered, StatusCancelled},
	StatusOrdered:   {StatusCancelled},
}

var eventOf = map[string]string{
	StatusApproved: EventApproved, StatusRefused: EventRefused, StatusOrdered: EventOrdered,
	StatusInvoiced: EventInvoiced, StatusCancelled: EventCancelled, StatusPaid: EventPaid,
}

var actionOf = map[string]string{StatusApproved: "approve", StatusRefused: "refuse", StatusOrdered: "order",
	StatusCancelled: "cancel"}

// Decision is the body of approve and refuse.
type Decision struct {
	Comment string `json:"comment"`
}

// Move applies a workflow action (approve, refuse, order, cancel); see Receive for receipts.
func (s *Service) Move(ctx context.Context, p Purchase, to string, d Decision) (Purchase, error) {
	if !slices.Contains(transitions[p.Status], to) {
		return p, problem.Conflict("invalid_transition", "the purchase cannot move from "+p.Status+" to "+to)
	}
	now := s.Clock.Now()
	switch to {
	case StatusApproved, StatusRefused:
		p.ApprovedBy, p.ApprovedAt = principal.FromContext(ctx).ID, &now
		p.DecisionComment = strings.TrimSpace(d.Comment)
		if !valid.Max(p.DecisionComment, 1000) {
			return p, problem.Validation(map[string]string{"comment": "max"})
		}
	case StatusOrdered:
		p.OrderedAt = &now
	}
	p.Status = to
	p.Version++
	return p, s.save(ctx, &p, eventOf[to], actionOf[to])
}

// InvoiceInput attaches the supplier invoice.
type InvoiceInput struct {
	FileID    string `json:"file_id"`
	Reference string `json:"reference"`
	Date      string `json:"date"`
}

// AttachInvoice records the supplier invoice of a received purchase and posts the purchases
// journal entry (charges, deductible VAT, supplier debt) in the same transaction.
func (s *Service) AttachInvoice(ctx context.Context, p Purchase, in InvoiceInput) (Purchase, error) {
	return s.AttachInvoiceWith(ctx, p, in)
}

// AttachInvoiceWith is AttachInvoice with extra writes in the same transaction.
func (s *Service) AttachInvoiceWith(ctx context.Context, p Purchase, in InvoiceInput, extra ...func(context.Context) error) (Purchase, error) {
	in.Reference = strings.TrimSpace(in.Reference)
	f := valid.Fields{}
	f.Check(p.SupplierID != "", "supplier_id", "required")
	f.Check(valid.OptionalID(in.FileID), "file_id", "invalid")
	f.Check(in.Reference != "" && len(in.Reference) <= 100, "reference", "required")
	f.Check(valid.Date(in.Date), "date", "date")
	if err := f.Err(); err != nil {
		return p, err
	}
	if p.Status != StatusReceived {
		return p, problem.Conflict("invalid_transition", "the purchase cannot move from "+p.Status+" to "+StatusInvoiced)
	}
	sup, err := s.Suppliers.Load(ctx, p.SupplierID)
	if err != nil {
		return p, err
	}
	cfg, err := s.Settings.Get(ctx)
	if err != nil {
		return p, err
	}
	date, _ := time.Parse(time.DateOnly, in.Date)
	fy, err := ledger.OpenYear(ctx, s.Store, p.SiteID, date, cfg.FiscalYearStartMonth)
	if err != nil {
		return p, err
	}
	p.SupplierInvoiceFile, p.SupplierInvoiceRef, p.SupplierInvoiceDate = in.FileID, in.Reference, in.Date
	p.SupplierCode, p.Status = sup.AccountCode, StatusInvoiced
	p.Version++
	label := sup.Name
	if sup.Sealed {
		label = "Fournisseur particulier " + sup.AccountCode
	}
	entry := ledger.Purchase(ledger.Piece{Site: p.SiteID, Date: in.Date, Year: fy, Ref: in.Reference, Label: "Achat " + p.Title,
		Source: ledger.Source{Kind: "purchase", ID: p.ID}, Settings: cfg}, ledger.Aux{Code: sup.AccountCode, Label: label}, p.Totals, p.Account)
	post := func(ctx context.Context) error { return ledger.Post(ctx, s.Store, entry) }
	return p, s.save(ctx, &p, EventInvoiced, "invoice", append(extra, post)...)
}

// save stores p with its event and audit record; extra writes run in the same transaction.
func (s *Service) save(ctx context.Context, p *Purchase, typ, action string, extra ...func(context.Context) error) error {
	p.UpdatedAt = s.Clock.Now()
	p.SearchTerms = s.Store.Index.Terms(p.Title, p.SupplierInvoiceRef)
	var data any = dataOf(*p)
	if typ == EventReceived {
		data = p.Received()
	}
	eff := s.Store.Change(ctx, docstore.Event{Type: typ, Subject: p.ID, Site: p.SiteID, Data: data}, "finance.purchase."+action, p.ARN())
	return store.Problem(s.Store.Save(ctx, s.Store.Purchases, p.ID, p.Version, p, eff, extra...), "purchase")
}

// Settle implements payment.Settler for invoiced purchases (outgoing payments).
func (s *Service) Settle(ctx context.Context, cfg settings.Settings, id, site string, amountCents int64, _ string, incoming bool) (ledger.Settlement, docstore.Effects, error) {
	p, err := store.Live[Purchase](ctx, s.Store.Purchases, id, errNotFound)
	if err != nil {
		return ledger.Settlement{}, docstore.Effects{}, err
	}
	if p.SiteID != site || incoming || p.Status != StatusInvoiced || amountCents > p.GrossCents-p.PaidCents {
		return ledger.Settlement{}, docstore.Effects{}, problem.Conflict("allocation_mismatch", "the purchase "+p.Title+" cannot take this payment")
	}
	p.PaidCents += amountCents
	if p.PaidCents == p.GrossCents {
		p.Status = StatusPaid
	}
	p.Version++
	p.UpdatedAt = s.Clock.Now()
	if err := store.Put(ctx, s.Store.Purchases, p.ID, p.Version, p); err != nil {
		return ledger.Settlement{}, docstore.Effects{}, err
	}
	return ledger.Settlement{Account: cfg.Accounts.Suppliers, Aux: ledger.Aux{Code: p.SupplierCode}, Label: p.SupplierInvoiceRef,
			AmountCents: amountCents, Project: p.ProjectID},
		docstore.Effects{Events: []docstore.Event{{Type: EventPaid, Subject: p.ID, Site: p.SiteID, Data: dataOf(p)}}}, nil
}
