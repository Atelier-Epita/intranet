package order

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/sales/internal/catalog"
	"github.com/Atelier-Epita/intranet/services/sales/internal/promotion"
	"github.com/Atelier-Epita/intranet/services/sales/internal/store"
	"github.com/Atelier-Epita/intranet/services/sales/internal/text"
)

// Service handles orders.
type Service struct {
	Store      *store.Store
	Catalog    *catalog.Service
	Promotions *promotion.Service
	Finance    Finance
	// Location is the time zone of order numbers, promotion validity and document dates.
	Location *time.Location
	Now      func() time.Time
}

func (s *Service) now() time.Time {
	if s.Now != nil {
		return s.Now().UTC()
	}
	return time.Now().UTC()
}

func (s *Service) local() time.Time {
	if s.Location == nil {
		return s.now()
	}
	return s.now().In(s.Location)
}

// Today returns the current date in the service time zone (YYYY-MM-DD).
func (s *Service) Today() string { return s.local().Format(time.DateOnly) }

func notFound() error { return problem.NotFound("order_not_found", "order not found") }

// Data is the payload of the sales.order.* events.
type Data struct {
	OrderID    string `json:"order_id"`
	SiteID     string `json:"site_id"`
	Number     string `json:"number"`
	Status     string `json:"status"`
	CustomerID string `json:"customer_id,omitempty"`
	Revision   int    `json:"revision"`
	GrossCents int64  `json:"gross_cents"`
	ProjectID  string `json:"project_id,omitempty"`
}

// EventData returns the payload of the events of o.
func (o Order) EventData() Data {
	return Data{OrderID: o.ID, SiteID: o.SiteID, Number: o.Number, Status: o.Status, CustomerID: o.CustomerID,
		Revision: o.Revision, GrossCents: o.Totals.GrossCents, ProjectID: o.ProjectID}
}

// Persist writes o (its version already incremented) within the transaction in ctx, for the
// callers that store related documents with the order.
func (s *Service) Persist(ctx context.Context, o *Order) error {
	o.UpdatedAt = s.now()
	return store.Put(ctx, s.Store.Orders, o.ID, o.Version, o)
}

// write is an order write: the event (sales.order.<event>), audit action and optional extras.
type write struct {
	action, event string
	revision      *Revision
	audit         []audit.Record
}

func (s *Service) put(ctx context.Context, o *Order, w write) error {
	o.UpdatedAt = s.now()
	o.SearchTerms = text.Terms(o.Number, o.Subject)
	err := s.Store.Tx(ctx, func(ctx context.Context) (store.Effects, error) {
		if err := store.Put(ctx, s.Store.Orders, o.ID, o.Version, o); err != nil {
			return store.Effects{}, err
		}
		if w.revision != nil {
			if _, err := s.Store.Revisions.InsertOne(ctx, w.revision); err != nil {
				return store.Effects{}, fmt.Errorf("store: insert revision: %w", err)
			}
		}
		rec := store.Record(ctx, "sales.order."+w.action, o.ARN().String())
		return store.Effects{
			Events: []store.Event{{Type: "sales.order." + w.event, Subject: o.ID, Site: o.SiteID, Data: o.EventData()}},
			Audit:  append([]audit.Record{rec}, w.audit...),
		}, nil
	})
	return store.WriteError(Type, err)
}

// Prepare validates in and returns a new draft order (not stored, no number yet).
func (s *Service) Prepare(ctx context.Context, in Input) (Order, error) {
	o := Order{ID: ids.New(), Version: 1, Status: StatusDraft, SiteID: in.SiteID, Promotions: []promotion.Applied{},
		Documents: []Document{}, CreatedBy: principal.FromContext(ctx).ID, CreatedAt: s.now()}
	return o, s.apply(ctx, &o, in)
}

// Create numbers and stores a prepared draft.
func (s *Service) Create(ctx context.Context, o Order) (Order, error) {
	year := s.local().Year()
	seq, err := s.Store.Next(ctx, fmt.Sprintf("order:%s:%d", o.SiteID, year))
	if err != nil {
		return o, store.Unavailable(err)
	}
	o.Number = fmt.Sprintf("C-%s-%d-%04d", strings.ToUpper(o.SiteID), year, seq)
	recs := s.applyRecords(ctx, &o, nil)
	return o, s.put(ctx, &o, write{action: "create", event: "created", audit: recs})
}

// Update replaces the editable fields of o. A confirmed order is amended: the previous version is
// kept as a revision and a reason is required.
func (s *Service) Update(ctx context.Context, o Order, in Input) (Order, error) {
	if !o.Editable() {
		return o, problem.Conflict("order_locked", "closed or cancelled orders cannot change")
	}
	prev := o
	in.SiteID, in.Reason = o.SiteID, strings.TrimSpace(in.Reason)
	if o.Status != StatusDraft && in.Reason == "" {
		return o, problem.Validation(map[string]string{"reason": "required"})
	}
	if o.HasInvoices() && in.CustomerID != o.CustomerID {
		return o, problem.Validation(map[string]string{"customer_id": "invoiced"})
	}
	if err := s.apply(ctx, &o, in); err != nil {
		return prev, err
	}
	recs := s.applyRecords(ctx, &o, prev.Promotions)
	o.Version++
	if o.Status == StatusDraft {
		return o, s.put(ctx, &o, write{action: "update", event: "updated", audit: recs})
	}
	rev := &Revision{ID: ids.New(), OrderID: o.ID, Revision: prev.Revision, Reason: in.Reason, Order: prev,
		CreatedBy: principal.FromContext(ctx).ID, CreatedAt: s.now()}
	o.Revision++
	return o, s.put(ctx, &o, write{action: "amend", event: "amended", revision: rev, audit: recs})
}

// applyRecords returns the audit records of the promotions newly applied to o.
func (s *Service) applyRecords(ctx context.Context, o *Order, before []promotion.Applied) []audit.Record {
	had := map[string]bool{}
	for _, a := range before {
		had[a.PromotionID] = true
	}
	var out []audit.Record
	for _, a := range o.Promotions {
		if !had[a.PromotionID] {
			out = append(out, store.Record(ctx, "sales.promotion.apply", promotion.ARN(a.PromotionID).String()).
				WithRef("order_id", o.ID))
		}
	}
	return out
}

// apply validates in against the catalogue and copies it onto o, repricing it.
func (s *Service) apply(ctx context.Context, o *Order, in Input) error {
	f := map[string]string{}
	in.normalize(f)
	if in.CustomerID != "" && in.CustomerID != o.CustomerID && f["customer_id"] == "" {
		if err := s.Finance.CheckCustomer(ctx, in.CustomerID); problem.From(err).Status == 404 {
			f["customer_id"] = "not_found"
		} else if err != nil {
			return err
		}
	}
	b := newBuilder(s.Catalog, o.Lines, f)
	lines, err := b.build(ctx, in.Lines)
	if err != nil {
		return err
	}
	applied, err := s.resolvePromotions(ctx, o.Promotions, in.Promotions, b.inputIDs, f)
	if err != nil {
		return err
	}
	o.Lines, o.Promotions = lines, applied
	price(o, f)
	if len(f) > 0 {
		return problem.Validation(f)
	}
	o.CustomerID, o.Subject, o.Notes, o.DeliveryDate = in.CustomerID, in.Subject, in.Notes, in.DeliveryDate
	return nil
}
