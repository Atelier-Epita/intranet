package einvoice

import (
	"cmp"
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/docstore"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/pagination"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/finance/internal/access"
	"github.com/Atelier-Epita/intranet/services/finance/internal/afnor"
	"github.com/Atelier-Epita/intranet/services/finance/internal/cdar"
	"github.com/Atelier-Epita/intranet/services/finance/internal/inbound"
	"github.com/Atelier-Epita/intranet/services/finance/internal/invoice"
	"github.com/Atelier-Epita/intranet/services/finance/internal/party"
	"github.com/Atelier-Epita/intranet/services/finance/internal/purchase"
	"github.com/Atelier-Epita/intranet/services/finance/internal/store"
	"github.com/Atelier-Epita/intranet/services/finance/internal/valid"
)

// Statuses of a received invoice.
const (
	StatusReceived = "received"
	StatusApproved = "approved"
	StatusDisputed = "disputed"
	StatusRefused  = "refused"
	// StatusRejected: refused by a platform, not by the Atelier.
	StatusRejected = "rejected"
)

// Event types published on finance.received_invoice.v1.
const (
	EventReceived = "finance.received_invoice.received"
	EventUpdated  = "finance.received_invoice.updated"
)

// Received is a supplier invoice received through the platform. It belongs to the organisation, not to
// a site, until it is attached to a purchase.
type Received struct {
	ID      string `bson:"_id" json:"id"`
	Version int64  `bson:"version" json:"version"`
	FlowID  string `bson:"flow_id" json:"-"`
	Status  string `bson:"status" json:"status"`
	// Unreadable marks an invoice whose data could not be read: only its file is available.
	Unreadable bool            `bson:"unreadable,omitempty" json:"unreadable,omitempty"`
	Invoice    inbound.Invoice `bson:"invoice" json:"invoice"`
	CreditNote bool            `bson:"credit_note" json:"credit_note"`
	// FileID is the original, ReadableID a PDF made by the platform when the original is an XML file.
	FileID     string `bson:"file_id,omitempty" json:"file_id,omitempty"`
	ReadableID string `bson:"readable_file_id,omitempty" json:"readable_file_id,omitempty"`
	// SupplierID is the supplier with the SIREN of the seller, if any.
	SupplierID   string              `bson:"supplier_id,omitempty" json:"supplier_id,omitempty"`
	PurchaseID   string              `bson:"purchase_id,omitempty" json:"purchase_id,omitempty"`
	Events       []cdar.Event        `bson:"events" json:"events"`
	Problems     []invoice.Reason    `bson:"problems,omitempty" json:"problems,omitempty"`
	SearchTerms  []string            `bson:"search_terms" json:"-"`
	ReceivedAt   time.Time           `bson:"received_at" json:"received_at"`
	UpdatedAt    time.Time           `bson:"updated_at" json:"updated_at"`
	Capabilities access.Capabilities `bson:"-" json:"capabilities,omitempty"`
}

// ARN returns the identifier of r.
func (r Received) ARN() arn.ARN { return access.ARN(access.TypeReceived, arn.Wildcard, r.ID) }

// Parents returns the authz parents of r: none, it belongs to the organisation.
func (r Received) Parents() []arn.ARN { return nil }

// Open reports whether the Atelier may still answer: approve, dispute or refuse.
func (r Received) Open() bool {
	return !r.Unreadable && (r.Status == StatusReceived || r.Status == StatusDisputed)
}

// Attachable reports whether r can become the invoice of a purchase.
func (r Received) Attachable() bool {
	return !r.Unreadable && !r.CreditNote && r.PurchaseID == "" && r.Invoice.Currency == "EUR" &&
		r.Status != StatusRefused && r.Status != StatusRejected
}

var errNotFound = problem.NotFound("received_invoice_not_found", "received invoice not found")

// Load returns a received invoice.
func (s *Service) Load(ctx context.Context, id string) (Received, error) {
	return store.Load[Received](ctx, s.Store.Received, id, errNotFound)
}

// Sorts are the sort orders of the received invoice list; an unreadable invoice has no date and counts as the most recent.
var Sorts = pagination.Sortable{
	"date":   {Key: "invoice.issue_date", Missing: "9999-12-31"},
	"number": {Key: "invoice.number"},
	"seller": {Key: "invoice.seller.name", Text: true},
	"status": {Key: "status"},
	"total":  {Key: "invoice.gross_cents"},
}

// Filter narrows a list; Query searches the number of the invoice and the name of the seller.
type Filter struct {
	Order    *pagination.Order
	Statuses []string
	Query    string
}

// List returns a page of received invoices.
func (s *Service) List(ctx context.Context, f Filter, after string, limit int) ([]Received, error) {
	q, err := s.Store.SearchFilter(ctx, f.Query, s.Store.Suppliers, "supplier_id")
	if err != nil {
		return nil, err
	}
	d := store.And(bson.D{}, store.In("status", f.Statuses), q)
	return store.PageBy[Received](ctx, s.Store.Received, d, f.Order, after, limit)
}

func (s *Service) effects(ctx context.Context, r Received, typ, action string) docstore.Effects {
	data := map[string]any{"received_invoice_id": r.ID, "status": r.Status, "gross_cents": r.Invoice.GrossCents,
		"supplier_id": r.SupplierID, "purchase_id": r.PurchaseID}
	return s.Store.Change(ctx, docstore.Event{Type: typ, Subject: r.ID, Data: data}, "finance.received_invoice."+action, r.ARN())
}

func (s *Service) save(ctx context.Context, r *Received, typ, action string, extra ...func(context.Context) error) error {
	r.UpdatedAt = s.Clock.Now()
	r.Version++
	err := s.Store.Save(ctx, s.Store.Received, r.ID, r.Version, r, s.effects(ctx, *r, typ, action), extra...)
	return store.Problem(err, "received invoice")
}

// receive stores the supplier invoice of a flow, once.
func (s *Service) receive(ctx context.Context, f afnor.Flow) error {
	_, known, err := mongox.Get[Received](ctx, s.Store.Received, bson.D{{Key: "flow_id", Value: f.ID}})
	if err != nil || known {
		return err
	}
	data, err := s.Client.Download(ctx, f.ID, afnor.DocOriginal)
	if errors.Is(err, afnor.ErrNotFound) {
		s.Log.WarnContext(ctx, "received invoice without file ignored", "flow", f.ID)
		return nil
	}
	if err != nil {
		return err
	}
	r := Received{ID: ids.New(), FlowID: f.ID, Status: StatusReceived, Events: []cdar.Event{}, ReceivedAt: s.Clock.Now(),
		Invoice: inbound.Invoice{Number: cmp.Or(f.Name, f.ID), Lines: []inbound.Line{}}}
	if inv, err := inbound.Parse(data); err == nil {
		r.Invoice, r.CreditNote = inv, inv.CreditNote()
	} else {
		s.Log.WarnContext(ctx, "received invoice not readable", "flow", f.ID, "err", err)
		r.Unreadable = true
	}
	if siren := r.Invoice.Seller.SIREN; siren != "" {
		sup, found, err := mongox.Get[party.Party](ctx, s.Store.Suppliers, mongox.NotDeleted(bson.D{{Key: "siren", Value: siren}}))
		if err != nil {
			return err
		}
		if found {
			r.SupplierID = sup.ID
		}
	}
	if r.FileID, err = s.upload(ctx, r, data); err != nil {
		return err
	}
	if !inbound.IsPDF(data) {
		// The readable version is optional: the platform may not have it.
		if view, err := s.Client.Download(ctx, f.ID, afnor.DocReadable); err == nil && inbound.IsPDF(view) {
			if r.ReadableID, err = s.upload(ctx, r, view); err != nil {
				return err
			}
		}
	}
	r.SearchTerms = s.Store.Index.Terms(r.Invoice.Number, r.Invoice.Seller.Name)
	return s.save(ctx, &r, EventReceived, "receive")
}

// upload stores a file of r. A file refused by the files service (type, size) is given up: it stays on
// the platform, and must not block the next invoices.
func (s *Service) upload(ctx context.Context, r Received, data []byte) (string, error) {
	name := fileName(r.Invoice.Number, data)
	id, err := s.Files.Upload(ctx, r.ARN().String(), nil, name, "supplier_invoice", data)
	switch problem.From(err).Status {
	case http.StatusRequestEntityTooLarge, http.StatusUnsupportedMediaType, http.StatusUnprocessableEntity:
		if err != nil {
			s.Log.WarnContext(ctx, "file of a received invoice refused", "received_invoice", r.ID, "err", err)
			return "", nil
		}
	}
	return id, err
}

func fileName(number string, data []byte) string {
	safe := strings.Map(func(c rune) rune {
		if strings.ContainsRune(`/\:*?"<>|`, c) || c < ' ' {
			return '-'
		}
		return c
	}, number)
	if inbound.IsPDF(data) {
		return safe + ".pdf"
	}
	return safe + ".xml"
}

// Decision is the answer to a received invoice.
type Decision struct {
	// Status is approved, disputed or refused.
	Status string `json:"status"`
	// Reason is a code of XP Z12-012, required to dispute or refuse.
	Reason  string `json:"reason"`
	Message string `json:"message"`
}

var codes = map[string]string{StatusApproved: cdar.StatusApproved, StatusDisputed: cdar.StatusDisputed, StatusRefused: cdar.StatusRefused}

// Decide answers a received invoice and queues the status for its seller.
func (s *Service) Decide(ctx context.Context, r Received, in Decision) (Received, error) {
	in.Message = strings.TrimSpace(in.Message)
	code := codes[in.Status]
	f := valid.Fields{}
	f.Check(code != "", "status", "oneof")
	f.Check(code == "" || cdar.ValidReason(code, in.Reason), "reason", "oneof")
	f.Check(valid.Max(in.Message, 500), "message", "max")
	f.Check(in.Message != "" || in.Reason != "AUTRE", "message", "required")
	if err := f.Err(); err != nil {
		return r, err
	}
	if !r.Open() || r.Status == in.Status || (in.Status == StatusRefused && r.PurchaseID != "") {
		return r, problem.Conflict("invalid_transition", "the received invoice cannot move from "+r.Status+" to "+in.Status)
	}
	r.Status, r.Problems = in.Status, nil
	event := cdar.Event{Code: code, At: s.Clock.Now(), Reason: in.Reason, Message: in.Message}
	return r, s.save(ctx, &r, EventUpdated, strings.TrimSuffix(in.Status, "d"), func(ctx context.Context) error {
		return s.queue(ctx, Message{Kind: KindAnswer, ReceivedID: r.ID, Event: &event})
	})
}

// Attach makes r the supplier invoice of a received purchase, with a copy of its file.
func (s *Service) Attach(ctx context.Context, r Received, p purchase.Purchase) (Received, error) {
	if !r.Attachable() {
		return r, problem.Conflict("not_attachable", "this invoice cannot be attached to a purchase")
	}
	switch { // before the file is copied
	case p.Status != purchase.StatusReceived || p.SupplierID == "":
		return r, problem.Conflict("purchase_not_ready", "the purchase must be received and have a supplier")
	case r.SupplierID != "" && r.SupplierID != p.SupplierID:
		return r, problem.Conflict("supplier_mismatch", "the purchase has another supplier")
	}
	// The readers of the purchase may not read the received invoices.
	source := cmp.Or(r.ReadableID, r.FileID)
	in := purchase.InvoiceInput{Reference: r.Invoice.Number, Date: r.Invoice.IssueDate}
	if source != "" {
		data, err := s.Files.Content(ctx, source)
		if err != nil {
			return r, err
		}
		parents := []string{}
		for _, a := range p.Parents() {
			parents = append(parents, a.String())
		}
		if in.FileID, err = s.Files.Upload(ctx, p.ARN().String(), parents, fileName(r.Invoice.Number, data), "supplier_invoice", data); err != nil {
			return r, err
		}
	}
	r.PurchaseID, r.SupplierID = p.ID, cmp.Or(r.SupplierID, p.SupplierID)
	r.UpdatedAt = s.Clock.Now()
	r.Version++
	_, err := s.Purchases.AttachInvoiceWith(ctx, p, in, func(ctx context.Context) error {
		if err := store.Put(ctx, s.Store.Received, r.ID, r.Version, r); err != nil {
			return err
		}
		return s.Store.Enqueue(ctx, s.effects(ctx, r, EventUpdated, "attach"))
	})
	return r, err
}

// track adds a status to the history of a received invoice, once, and sets fields.
func (s *Service) track(ctx context.Context, r Received, set bson.D, event *cdar.Event) error {
	filter := mongox.ByID(r.ID)
	update := bson.D{{Key: "$inc", Value: bson.D{{Key: "version", Value: 1}}},
		{Key: "$set", Value: append(set, bson.E{Key: "updated_at", Value: s.Clock.Now()})}}
	if event != nil {
		filter = append(filter, bson.E{Key: "events.id", Value: bson.D{{Key: "$ne", Value: event.ID}}})
		update = append(update, bson.E{Key: "$push", Value: bson.D{{Key: "events", Value: event}}})
	}
	err := s.Store.TxEffects(ctx, func(ctx context.Context) (docstore.Effects, error) {
		res, err := s.Store.Received.UpdateOne(ctx, filter, update)
		if err != nil || res.MatchedCount == 0 {
			return docstore.Effects{}, err
		}
		return s.effects(ctx, r, EventUpdated, "track"), nil
	})
	return store.Problem(err, "received invoice")
}

// answered records what became of an answer: sent, or refused by the platform.
func (s *Service) answered(ctx context.Context, m Message, to string, reasons []invoice.Reason) error {
	r, err := s.Load(ctx, m.ReceivedID)
	if err != nil {
		return err
	}
	switch to {
	case MessageSent, MessageAccepted:
		return s.track(ctx, r, nil, m.Event)
	case MessageRejected:
		return s.track(ctx, r, bson.D{{Key: "problems", Value: reasons}}, nil)
	}
	return nil
}

// receivedStatus records a status given by the seller or a platform on a received invoice.
func (s *Service) receivedStatus(ctx context.Context, st cdar.Received) error {
	r, found, err := mongox.Get[Received](ctx, s.Store.Received, bson.D{{Key: "invoice.number", Value: st.Number},
		{Key: "invoice.seller.siren", Value: st.SellerSIREN}})
	if err != nil || !found {
		return err
	}
	var set bson.D
	if st.Event.Code == cdar.StatusRejected {
		set = bson.D{{Key: "status", Value: StatusRejected}}
	}
	return s.track(ctx, r, set, &st.Event)
}
