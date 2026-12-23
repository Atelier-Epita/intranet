package order

import (
	"context"
	"errors"
	"regexp"
	"slices"
	"strconv"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/problem"
)

// errSkip tells mutate that nothing changed.
var errSkip = errors.New("order: nothing to change")

// mutate loads the order id, applies fn and stores it with w, retrying on concurrent changes.
func (s *Service) mutate(ctx context.Context, id string, w write, fn func(*Order) error) (Order, error) {
	return s.mutateWith(ctx, id, func(o *Order) (write, error) { return w, fn(o) })
}

// mutateWith is mutate for a write that depends on the change.
func (s *Service) mutateWith(ctx context.Context, id string, fn func(*Order) (write, error)) (Order, error) {
	for attempt := 0; ; attempt++ {
		o, err := s.Load(ctx, id)
		if err != nil {
			return o, err
		}
		w, err := fn(&o)
		if err != nil {
			return o, err
		}
		o.Version++
		err = s.put(ctx, &o, w)
		if attempt < 4 && problem.From(err).Code == "concurrent_modification" {
			continue
		}
		return o, err
	}
}

func (o Order) docIndex(match func(Document) bool) int { return slices.IndexFunc(o.Documents, match) }

// Title names o in the documents and the project made from it, in at most n characters.
func (o Order) Title(n int) string {
	s := "Commande " + o.Number
	if o.Subject != "" {
		s += " — " + o.Subject
	}
	return Truncate(s, n)
}

// Truncate cuts s to n characters.
func Truncate(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n])
	}
	return s
}

// GenerateQuote creates a draft quote of the whole order in finance.
func (s *Service) GenerateQuote(ctx context.Context, o Order) (Order, error) {
	switch {
	case !o.Editable():
		return o, problem.Conflict("order_locked", "closed or cancelled orders cannot be quoted")
	case len(o.Lines) == 0:
		return o, problem.Validation(map[string]string{"lines": "count"})
	}
	d := quoteDraft(o)
	doc, err := s.Finance.CreateQuote(ctx, DocInput{SiteID: o.SiteID, CustomerID: o.CustomerID, OrderID: o.ID,
		Subject: o.Title(MaxSubject), Notes: o.Notes, Lines: d.lines, ValidUntil: s.local().AddDate(0, 0, 30).Format(time.DateOnly)})
	if err != nil {
		return o, orderKeys(o, d.lines, err)
	}
	return s.mutate(ctx, o.ID, write{action: "generate_quote", event: "document_added"}, func(o *Order) error {
		o.Documents = append(o.Documents, Document{Key: ids.New(), ID: doc.ID, Kind: DocQuote, Number: doc.Number,
			Status: doc.Status, GrossCents: doc.GrossCents, Revision: o.Revision, CreatedAt: s.Clock.Now()})
		return nil
	})
}

var lineKeyRe = regexp.MustCompile(`^lines\[(\d+)\]`)

// orderKeys names the lines of the order, instead of those of the document, in the field errors of
// a refusal by finance.
func orderKeys(o Order, lines []FinanceLine, err error) error {
	var p *problem.Problem
	if !errors.As(err, &p) || len(p.Fields) == 0 {
		return err
	}
	keys, fields := o.inputKeys(), map[string]string{}
	for k, reason := range p.Fields {
		if m := lineKeyRe.FindStringSubmatch(k); m != nil {
			line := ""
			if i, err := strconv.Atoi(m[1]); err == nil && i < len(lines) {
				line = keys[lines[i].OrderLineID]
			}
			if line == "" {
				k = "lines" // a component or an adjustment
			} else {
				k = line + k[len(m[0]):]
			}
		}
		fields[k] = reason
	}
	out := *p
	out.Fields = fields
	return &out
}

func (req InvoiceRequest) check() error {
	f := map[string]string{}
	if req.ServiceDate != "" && !validDate(req.ServiceDate) {
		f["service_date"] = "date"
	}
	if len([]rune(req.Notes)) > MaxText {
		f["notes"] = "max"
	}
	if req.Mode != ModeFull && req.Mode != ModeDeposit && req.Mode != ModeDelivery {
		f["mode"] = "oneof"
	}
	if len(req.Lines) > MaxLines {
		f["lines"] = "count"
	}
	return problem.Invalid(f)
}

// GenerateInvoice creates a draft invoice in finance. The billed quantities are reserved on the
// order first so two invoices cannot bill the same units, and released if finance fails.
func (s *Service) GenerateInvoice(ctx context.Context, o Order, req InvoiceRequest) (Order, error) {
	if err := req.check(); err != nil {
		return o, err
	}
	if err := invoiceable(o); err != nil {
		return o, err
	}
	key := ids.New()
	var d draft
	o, err := s.mutate(ctx, o.ID, write{action: "generate_invoice", event: "invoice_requested"}, func(o *Order) error {
		if err := invoiceable(*o); err != nil {
			return err
		}
		var err error
		if req.Mode == ModeDeposit {
			d, err = depositDraft(*o, req.DepositBP)
		} else {
			d, err = invoiceDraft(*o, req)
		}
		if err != nil {
			return err
		}
		d.doc.Key, d.doc.Status, d.doc.Revision, d.doc.CreatedAt = key, DocPending, o.Revision, s.Clock.Now()
		o.Documents = append(o.Documents, d.doc)
		bill(o, d.doc.Lines, 1)
		return nil
	})
	if err != nil {
		return o, err
	}
	doc, err := s.Finance.CreateInvoice(ctx, DocInput{SiteID: o.SiteID, CustomerID: o.CustomerID, OrderID: o.ID,
		Subject: o.Title(MaxSubject), Notes: req.Notes, Lines: d.lines, ServiceDate: req.ServiceDate, OperationCategory: operationCategory(o)})
	byKey := func(d Document) bool { return d.Key == key }
	if err != nil {
		_, _ = s.mutate(context.WithoutCancel(ctx), o.ID, write{action: "release_invoice", event: "invoice_failed"}, func(o *Order) error {
			i := o.docIndex(byKey)
			if i < 0 {
				return errSkip
			}
			bill(o, o.Documents[i].Lines, -1)
			o.Documents = slices.Delete(o.Documents, i, i+1)
			return nil
		})
		return o, orderKeys(o, d.lines, err)
	}
	return s.mutate(context.WithoutCancel(ctx), o.ID, write{action: "add_invoice", event: "document_added"}, func(o *Order) error {
		i := o.docIndex(byKey)
		if i < 0 {
			return errSkip
		}
		dd := &o.Documents[i]
		dd.ID, dd.Number, dd.Status, dd.GrossCents = doc.ID, doc.Number, doc.Status, doc.GrossCents
		return nil
	})
}
