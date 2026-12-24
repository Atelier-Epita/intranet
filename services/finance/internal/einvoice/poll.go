package einvoice

import (
	"context"
	"errors"
	"slices"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/services/finance/internal/afnor"
	"github.com/Atelier-Epita/intranet/services/finance/internal/cdar"
	"github.com/Atelier-Epita/intranet/services/finance/internal/invoice"
)

const (
	// overlap is read again at each run: a flow may become visible after a more recent one.
	overlap = time.Minute
	// maxPages bounds a run; the next one goes on.
	maxPages = 200
)

// start is the date of the first search: nothing was exchanged before the reform.
var start = time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)

// poll reads the flows updated since the last run: acknowledgements, lifecycle messages and supplier
// invoices. The position only moves once every flow is handled, so nothing is lost on a failure.
func (s *Service) poll(ctx context.Context, st *state) (int, error) {
	after := start
	if !st.UpdatedAfter.IsZero() {
		after = st.UpdatedAfter.Add(-overlap)
	}
	last, seen, cursor, n := st.UpdatedAfter, map[string]time.Time{}, "", 0
	for range maxPages {
		flows, next, err := s.Client.Search(ctx, afnor.Where{UpdatedAfter: &after}, cursor)
		if err != nil {
			return n, err
		}
		for _, f := range flows {
			key := f.ID + "@" + f.UpdatedAt.UTC().Format(time.RFC3339Nano)
			if !slices.Contains(st.Seen, key) {
				if err := s.read(ctx, f); err != nil {
					return n, err
				}
				n++
			}
			seen[key] = f.UpdatedAt
			if f.UpdatedAt.After(last) {
				last = f.UpdatedAt
			}
		}
		if cursor = next; cursor == "" {
			break
		}
	}
	if cursor != "" {
		// Flows may be missing: the pages are read again, those already handled change nothing.
		return n, errors.New("einvoice: too many flows")
	}
	st.UpdatedAfter, st.Seen = last, nil
	for key, at := range seen {
		if !at.Before(last.Add(-overlap)) {
			st.Seen = append(st.Seen, key)
		}
	}
	slices.Sort(st.Seen)
	return n, nil
}

// read handles one flow.
func (s *Service) read(ctx context.Context, f afnor.Flow) error {
	if f.TrackingID != "" {
		m, found, err := mongox.Get[Message](ctx, s.Store.PlatformMessages, mongox.ByID(f.TrackingID))
		if err != nil {
			return err
		}
		if found {
			return s.acknowledge(ctx, m, f)
		}
	}
	if f.Acknowledgement.Status != afnor.AckOk {
		return nil // read again once the platform has checked it
	}
	switch {
	case f.Type == afnor.TypeSupplierInvoice && f.Direction == afnor.DirectionIn:
		return s.receive(ctx, f)
	case f.Syntax == afnor.SyntaxCDAR && (f.Type == afnor.TypeCustomerInvoiceLC || f.Type == afnor.TypeSupplierInvoiceLC):
		return s.lifecycle(ctx, f)
	}
	return nil
}

// acknowledge records the outcome of the checks of the platform on a message.
func (s *Service) acknowledge(ctx context.Context, m Message, f afnor.Flow) error {
	to := map[string]string{afnor.AckOk: MessageAccepted, afnor.AckError: MessageRejected}[f.Acknowledgement.Status]
	if to == "" || to == m.State {
		return nil
	}
	var reasons []invoice.Reason
	if to == MessageRejected {
		for _, d := range f.Acknowledgement.Details {
			reasons = append(reasons, invoice.Reason{Code: d.ReasonCode, Message: d.ReasonMessage})
		}
	}
	m.FlowID = f.ID
	return s.settle(ctx, m, to, reasons)
}

// lifecycle records the statuses of a message about an invoice issued or received.
func (s *Service) lifecycle(ctx context.Context, f afnor.Flow) error {
	data, err := s.Client.Download(ctx, f.ID, afnor.DocOriginal)
	if err != nil {
		return err
	}
	statuses, err := cdar.Parse(data, s.TZ)
	if err != nil {
		s.Log.WarnContext(ctx, "unreadable lifecycle message ignored", "flow", f.ID, "err", err)
		return nil
	}
	for _, st := range statuses {
		if f.Type == afnor.TypeSupplierInvoiceLC {
			err = s.receivedStatus(ctx, st)
		} else {
			err = s.issuedStatus(ctx, st)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) issuedStatus(ctx context.Context, st cdar.Received) error {
	inv, found, err := mongox.Get[invoice.Invoice](ctx, s.Store.Invoices, bson.D{{Key: "number", Value: st.Number}})
	if err != nil || !found || inv.Transmission == nil {
		return err
	}
	var set bson.D
	if st.Event.Code == cdar.StatusRejected {
		set = bson.D{{Key: "state", Value: invoice.TransmissionRejected},
			{Key: "reasons", Value: []invoice.Reason{{Code: st.Event.Reason, Message: st.Event.Message}}}}
	}
	return s.Invoices.Track(ctx, inv, set, &st.Event)
}
