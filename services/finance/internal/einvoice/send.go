package einvoice

import (
	"context"
	"errors"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/services/finance/internal/afnor"
	"github.com/Atelier-Epita/intranet/services/finance/internal/invoice"
)

const (
	// batch bounds the messages sent by a run: the platforms limit the calls.
	batch = 50
	// waitInvoice is how long a payment waits for its invoice to be accepted before it is looked at again.
	waitInvoice = 10 * time.Minute
)

// errWait delays a message without counting an attempt.
var errWait = errors.New("einvoice: invoice not accepted yet")

// send submits the queued messages that are due, oldest first.
func (s *Service) send(ctx context.Context) (int, error) {
	due, err := mongox.Find[Message](ctx, s.Store.PlatformMessages, bson.D{{Key: "state", Value: MessagePending},
		{Key: "next_attempt_at", Value: bson.D{{Key: "$lte", Value: s.Clock.Now()}}}},
		options.Find().SetSort(bson.D{{Key: "_id", Value: 1}}).SetLimit(batch))
	if err != nil {
		return 0, err
	}
	n := 0
	var errs error
	for _, m := range due {
		err := s.submit(ctx, m)
		switch {
		case errors.Is(err, errWait):
		case err != nil:
			s.Log.WarnContext(ctx, "e-invoicing message not sent", "message", m.ID, "kind", m.Kind, "err", err)
			errs = errors.Join(errs, err)
		default:
			n++
		}
		if ctx.Err() != nil {
			break
		}
	}
	return n, errs
}

func (s *Service) submit(ctx context.Context, m Message) error {
	file, err := s.file(ctx, m)
	if errors.Is(err, errWait) {
		uerr := s.set(ctx, m, bson.D{{Key: "next_attempt_at", Value: s.Clock.Now().Add(waitInvoice)}})
		return errors.Join(err, uerr)
	}
	// The attempt is recorded first: should the answer be lost, the next one looks for the flow.
	retry := m.Attempts > 0
	m.Attempts++
	next := s.Clock.Now().Add(time.Duration(min(m.Attempts*m.Attempts, 72)) * 5 * time.Minute)
	if uerr := s.set(ctx, m, bson.D{{Key: "attempts", Value: m.Attempts}, {Key: "next_attempt_at", Value: next}}); uerr != nil {
		return uerr
	}
	var flow string
	if err == nil && retry {
		flow, err = s.submitted(ctx, m)
	}
	if err == nil && flow == "" {
		flow, err = s.Client.Submit(ctx, file)
	}
	if e, refused := afnor.Refused(err); refused {
		return s.settle(ctx, m, MessageRejected, []invoice.Reason{{Code: e.Code, Message: e.Message}})
	}
	if err != nil {
		uerr := s.set(ctx, m, bson.D{{Key: "last_error", Value: err.Error()}})
		return errors.Join(err, uerr)
	}
	m.FlowID = flow
	return s.settle(ctx, m, MessageSent, nil)
}

// submitted returns the flow of a message sent by an attempt whose answer was lost, "" without any.
func (s *Service) submitted(ctx context.Context, m Message) (string, error) {
	flows, _, err := s.Client.Search(ctx, afnor.Where{TrackingID: m.ID}, "")
	if err != nil {
		return "", err
	}
	for _, f := range flows {
		if f.TrackingID == m.ID {
			return f.ID, nil
		}
	}
	return "", nil
}

func (s *Service) file(ctx context.Context, m Message) (afnor.File, error) {
	if m.Kind == KindAnswer {
		r, err := s.Load(ctx, m.ReceivedID)
		if err != nil {
			return afnor.File{}, err
		}
		return s.answerFile(m, r), nil
	}
	inv, err := s.Invoices.Load(ctx, m.InvoiceID)
	if err != nil {
		return afnor.File{}, err
	}
	if m.Kind == KindInvoice {
		return s.invoiceFile(ctx, m, inv)
	}
	if inv.Transmission == nil || inv.Transmission.State != invoice.TransmissionAccepted {
		return afnor.File{}, errWait
	}
	return s.collectedFile(m, inv), nil
}

func (s *Service) set(ctx context.Context, m Message, fields bson.D) error {
	_, err := s.Store.PlatformMessages.UpdateOne(ctx, mongox.ByID(m.ID), bson.D{{Key: "$set", Value: fields}})
	return err
}

var transmissions = map[string]string{MessageSent: invoice.TransmissionSent, MessageAccepted: invoice.TransmissionAccepted,
	MessageRejected: invoice.TransmissionRejected}

// settle records the new state of a message, first on its document: a failure in between is repeated.
func (s *Service) settle(ctx context.Context, m Message, to string, reasons []invoice.Reason) error {
	event := m.Event
	if to == MessageRejected {
		event = nil
	}
	switch m.Kind {
	case KindAnswer:
		if err := s.answered(ctx, m, to, reasons); err != nil {
			return err
		}
	case KindCollected:
		if inv, err := s.Invoices.Load(ctx, m.InvoiceID); err != nil {
			return err
		} else if event != nil {
			if err := s.Invoices.Track(ctx, inv, nil, event); err != nil {
				return err
			}
		}
	case KindInvoice:
		inv, err := s.Invoices.Load(ctx, m.InvoiceID)
		if err != nil {
			return err
		}
		set := bson.D{{Key: "state", Value: transmissions[to]}, {Key: "reasons", Value: reasons}, {Key: "flow_id", Value: m.FlowID}}
		if m.State == MessagePending && to != MessageRejected {
			set = append(set, bson.E{Key: "sent_at", Value: s.Clock.Now()})
		}
		if err := s.Invoices.Track(ctx, inv, set, nil); err != nil {
			return err
		}
	}
	fields := bson.D{{Key: "state", Value: to}, {Key: "flow_id", Value: m.FlowID}, {Key: "last_error", Value: ""}}
	if len(reasons) > 0 {
		fields = append(fields, bson.E{Key: "reasons", Value: reasons})
	}
	return s.set(ctx, m, fields)
}
