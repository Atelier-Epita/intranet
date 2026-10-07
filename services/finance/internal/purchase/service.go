package purchase

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/finance/internal/access"
	"github.com/Atelier-Epita/intranet/services/finance/internal/invoice"
	"github.com/Atelier-Epita/intranet/services/finance/internal/ledger"
	"github.com/Atelier-Epita/intranet/services/finance/internal/party"
	"github.com/Atelier-Epita/intranet/services/finance/internal/settings"
	"github.com/Atelier-Epita/intranet/services/finance/internal/store"
)

// Service handles purchases.
type Service struct {
	Store     *store.Store
	Suppliers *party.Service
	Settings  *settings.Service
	Now       func() time.Time
}

func (s *Service) now() time.Time {
	if s.Now != nil {
		return s.Now().UTC()
	}
	return time.Now().UTC()
}

var (
	errNotFound   = problem.NotFound("purchase_not_found", "purchase not found")
	errConcurrent = problem.Conflict("concurrent_modification", "purchase was modified concurrently, retry")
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

// Load returns a live purchase.
func (s *Service) Load(ctx context.Context, id string) (Purchase, error) {
	if !ids.Valid(id) {
		return Purchase{}, errNotFound
	}
	p, found, err := store.Get[Purchase](ctx, s.Store.Purchases, store.ByID(id))
	switch {
	case err != nil:
		return p, unavailable(err)
	case !found || p.DeletedAt != nil:
		return p, errNotFound
	}
	return p, nil
}

// Prepare validates in and returns a new, unsaved request of the user in ctx.
func (s *Service) Prepare(ctx context.Context, in Input) (Purchase, error) {
	p := Purchase{ID: ids.New(), Version: 1, Status: StatusRequested, RequestedBy: principal.FromContext(ctx).ID, CreatedAt: s.now()}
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
	StatusApproved:  {StatusOrdered, StatusReceived, StatusCancelled},
	StatusOrdered:   {StatusReceived, StatusCancelled},
	StatusReceived:  {StatusInvoiced},
}

var eventOf = map[string]string{
	StatusApproved: EventApproved, StatusRefused: EventRefused, StatusOrdered: EventOrdered, StatusReceived: EventReceived,
	StatusInvoiced: EventInvoiced, StatusCancelled: EventCancelled, StatusPaid: EventPaid,
}

var actionOf = map[string]string{StatusApproved: "approve", StatusRefused: "refuse", StatusOrdered: "order",
	StatusReceived: "receive", StatusCancelled: "cancel"}

// Decision is the body of approve and refuse.
type Decision struct {
	Comment string `json:"comment"`
}

// Move applies a workflow action (approve, refuse, order, receive, cancel).
func (s *Service) Move(ctx context.Context, p Purchase, to string, d Decision) (Purchase, error) {
	if !slices.Contains(transitions[p.Status], to) || to == StatusInvoiced {
		return p, problem.Conflict("invalid_transition", "the purchase cannot move from "+p.Status+" to "+to)
	}
	now := s.now()
	switch to {
	case StatusApproved, StatusRefused:
		p.ApprovedBy, p.ApprovedAt = principal.FromContext(ctx).ID, &now
		p.DecisionComment = strings.TrimSpace(d.Comment)
		if len([]rune(p.DecisionComment)) > 1000 {
			return p, problem.Validation(map[string]string{"comment": "max"})
		}
	case StatusOrdered:
		p.OrderedAt = &now
	case StatusReceived:
		p.ReceivedAt = &now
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
	in.Reference = strings.TrimSpace(in.Reference)
	f := map[string]string{}
	if p.SupplierID == "" {
		f["supplier_id"] = "required"
	}
	if in.FileID != "" && !ids.Valid(in.FileID) {
		f["file_id"] = "invalid"
	}
	if in.Reference == "" || len(in.Reference) > 100 {
		f["reference"] = "required"
	}
	if !invoice.ValidDate(in.Date) {
		f["date"] = "date"
	}
	if len(f) > 0 {
		return p, problem.Validation(f)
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
	fy := ledger.FiscalYear(date, cfg.FiscalYearStartMonth)
	if err := s.Store.EnsureCounter(ctx, ledger.CounterKey(p.SiteID, fy)); err != nil {
		return p, unavailable(err)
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
	return p, s.save(ctx, &p, EventInvoiced, "invoice", func(ctx context.Context) error {
		_, err := ledger.Post(ctx, s.Store, entry)
		return err
	})
}

// save stores p with its event and audit record; extra writes run in the same transaction.
func (s *Service) save(ctx context.Context, p *Purchase, typ, action string, extra ...func(context.Context) error) error {
	p.UpdatedAt = s.now()
	err := s.Store.Tx(ctx, func(ctx context.Context) (store.Effects, error) {
		if err := store.Put(ctx, s.Store.Purchases, p.ID, p.Version, p); err != nil {
			return store.Effects{}, err
		}
		for _, fn := range extra {
			if err := fn(ctx); err != nil {
				return store.Effects{}, err
			}
		}
		return effects(ctx, *p, typ, action), nil
	})
	if err != nil {
		return unavailable(err)
	}
	return nil
}

func effects(ctx context.Context, p Purchase, typ, action string) store.Effects {
	var data any = dataOf(p)
	if typ == EventReceived {
		data = p.Received()
	}
	return store.Effects{
		Events: []store.Event{{Type: typ, Subject: p.ID, Site: p.SiteID, Data: data}},
		Audit:  []audit.Record{store.Record(ctx, "finance.purchase."+action, p.ARN().String())},
	}
}

// Settle implements payment.Settler for invoiced purchases (outgoing payments).
func (s *Service) Settle(ctx context.Context, cfg settings.Settings, id, site string, amountCents int64, incoming bool) (ledger.Settlement, store.Effects, error) {
	p, found, err := store.Get[Purchase](ctx, s.Store.Purchases, store.ByID(id))
	switch {
	case err != nil:
		return ledger.Settlement{}, store.Effects{}, err
	case !found || p.DeletedAt != nil:
		return ledger.Settlement{}, store.Effects{}, errNotFound
	case p.SiteID != site || incoming || p.Status != StatusInvoiced || amountCents > p.GrossCents-p.PaidCents:
		return ledger.Settlement{}, store.Effects{}, problem.Conflict("allocation_mismatch", "the purchase "+p.Title+" cannot take this payment")
	}
	p.PaidCents += amountCents
	if p.PaidCents == p.GrossCents {
		p.Status = StatusPaid
	}
	p.Version++
	p.UpdatedAt = s.now()
	if err := store.Put(ctx, s.Store.Purchases, p.ID, p.Version, p); err != nil {
		return ledger.Settlement{}, store.Effects{}, err
	}
	return ledger.Settlement{Account: cfg.Accounts.Suppliers, Aux: ledger.Aux{Code: p.SupplierCode}, Label: p.SupplierInvoiceRef,
			AmountCents: amountCents, Project: p.ProjectID},
		store.Effects{Events: []store.Event{{Type: EventPaid, Subject: p.ID, Site: p.SiteID, Data: dataOf(p)}}}, nil
}

// Filter narrows a list; the requester always sees their own requests.
type Filter struct {
	Scope     authzclient.Scope
	UserID    string
	Mine      bool
	Site      string
	Project   string
	Status    string
	Budget    string
	Requester string
}

// List returns a page of purchases.
func (s *Service) List(ctx context.Context, f Filter, after string, limit int) ([]Purchase, error) {
	d := mongox.NotDeleted(bson.D{})
	for _, kv := range [][2]string{{"site_id", f.Site}, {"project_id", f.Project}, {"status", f.Status}, {"budget_id", f.Budget}} {
		if kv[1] != "" {
			d = append(d, bson.E{Key: kv[0], Value: kv[1]})
		}
	}
	if f.Mine {
		d = append(d, bson.E{Key: "requested_by", Value: f.UserID})
	} else {
		var own []bson.D
		if f.UserID != "" {
			own = append(own, bson.D{{Key: "requested_by", Value: f.UserID}})
		}
		if sc := access.ScopeFilter(f.Scope, own...); sc != nil {
			d = append(d, sc...)
		}
	}
	out, err := store.Page[Purchase](ctx, s.Store.Purchases, d, after, limit)
	if err != nil {
		return nil, unavailable(err)
	}
	return out, nil
}
