package einvoice

import (
	"context"
	"errors"
	"math/big"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/services/finance/internal/afnor"
	"github.com/Atelier-Epita/intranet/services/finance/internal/cdar"
	"github.com/Atelier-Epita/intranet/services/finance/internal/doc"
	"github.com/Atelier-Epita/intranet/services/finance/internal/invoice"
	"github.com/Atelier-Epita/intranet/services/finance/internal/money"
)

// Kinds of messages.
const (
	// KindInvoice sends the Factur-X file of an issued invoice.
	KindInvoice = "invoice"
	// KindCollected declares a payment received on an issued invoice.
	KindCollected = "collected"
	// KindAnswer gives a status to a received invoice.
	KindAnswer = "answer"
)

// States of a message.
const (
	MessagePending  = "pending"
	MessageSent     = "sent"
	MessageAccepted = "accepted"
	MessageRejected = "rejected"
)

// Message is something to send to the platform. Its ID is the tracking ID of the flow.
type Message struct {
	ID         string `bson:"_id"`
	Kind       string `bson:"kind"`
	InvoiceID  string `bson:"invoice_id,omitempty"`
	ReceivedID string `bson:"received_id,omitempty"`
	// Event is the status given (collected, answer), Collection the payment.
	Event         *cdar.Event         `bson:"event,omitempty"`
	Collection    *invoice.Collection `bson:"collection,omitempty"`
	State         string              `bson:"state"`
	FlowID        string              `bson:"flow_id,omitempty"`
	Attempts      int                 `bson:"attempts"`
	LastError     string              `bson:"last_error,omitempty"`
	NextAttemptAt time.Time           `bson:"next_attempt_at"`
	CreatedAt     time.Time           `bson:"created_at"`
}

func (s *Service) queue(ctx context.Context, m Message) error {
	m.ID, m.State, m.CreatedAt = ids.New(), MessagePending, s.Clock.Now()
	m.NextAttemptAt = m.CreatedAt
	if m.Event != nil {
		m.Event.ID, m.Event.Outgoing = m.ID+"#"+m.Event.Code, true
	}
	_, err := s.Store.PlatformMessages.InsertOne(ctx, m)
	return err
}

// QueueInvoice implements invoice.Platform.
func (s *Service) QueueInvoice(ctx context.Context, inv invoice.Invoice) error {
	return s.queue(ctx, Message{Kind: KindInvoice, InvoiceID: inv.ID})
}

// QueueCollected implements invoice.Platform.
func (s *Service) QueueCollected(ctx context.Context, inv invoice.Invoice, c invoice.Collection) error {
	at, err := time.ParseInLocation(time.DateOnly, c.Date, s.TZ)
	if err != nil {
		return err
	}
	return s.queue(ctx, Message{Kind: KindCollected, InvoiceID: inv.ID, Collection: &c,
		Event: &cdar.Event{Code: cdar.StatusCollected, At: at.UTC()}})
}

var rules = map[string]string{invoice.RegimeB2B: afnor.RuleB2B, invoice.RegimeB2C: afnor.RuleB2C, invoice.RegimeB2BInt: afnor.RuleB2BInt}

// errArchive delays an invoice whose archived file cannot be read: only that file may be sent.
var errArchive = errors.New("einvoice: archived invoice not readable")

func (s *Service) invoiceFile(ctx context.Context, m Message, inv invoice.Invoice) (afnor.File, error) {
	data := s.Invoices.Archived(ctx, inv)
	if data == nil {
		return afnor.File{}, errArchive
	}
	return afnor.File{Name: inv.Number + ".pdf", ContentType: "application/pdf", Syntax: afnor.SyntaxFacturX, Profile: afnor.ProfileCIUS,
		Rule: rules[inv.Regime], TrackingID: m.ID, Data: data}, nil
}

func statusFile(m Message, number string, msg cdar.Message) afnor.File {
	return afnor.File{Name: number + "_" + m.Event.Code + ".xml", ContentType: "application/xml", Syntax: afnor.SyntaxCDAR,
		Profile: afnor.ProfileUndefined, Rule: afnor.RuleNotApplicable, TrackingID: m.ID, Data: cdar.XML(msg)}
}

// collectedFile writes the status "encaissée" of a payment. Only a French business receives it with the
// administration: the other buyers have no address.
func (s *Service) collectedFile(m Message, inv invoice.Invoice) afnor.File {
	seller := invoice.SellerParty(*inv.Seller)
	issued, _ := time.Parse(time.DateOnly, inv.IssueDate)
	msg := cdar.Message{ID: m.ID, Created: s.Clock.Now().In(s.TZ), State: true,
		Issuer: cdar.Party{SIREN: seller.SIRENOrSIRET(), Name: seller.Name, Role: cdar.RoleSeller},
		Number: inv.Number, TypeCode: doc.TypeInvoice, IssueDate: issued, SellerSIREN: seller.SIRENOrSIRET(),
		Event: *m.Event, Amounts: collected(inv.Totals, *m.Collection)}
	msg.Event.At = m.Event.At.In(s.TZ)
	if inv.Regime == invoice.RegimeB2B {
		b := inv.Buyer.Party()
		msg.Recipient = &cdar.Party{SIREN: b.SIRENOrSIRET(), Name: b.Name, Role: cdar.RoleBuyer, Address: b.DirectoryAddress()}
	}
	return statusFile(m, inv.Number, msg)
}

// collected shares a payment between the VAT rates of an invoice, in proportion to their amounts. The
// shares of all the payments of an invoice add up to the exact amount of each rate.
func collected(t money.Totals, c invoice.Collection) []cdar.Amount {
	out := []cdar.Amount{}
	before, after := shares(t, c.FromCents), shares(t, c.FromCents+c.AmountCents)
	for i, b := range t.Breakdown {
		if cents := after[i] - before[i]; cents != 0 {
			out = append(out, cdar.Amount{Cents: cents, RateBP: b.RateBP})
		}
	}
	return out
}

// shares splits paid between the rates, rounding the running sums so that the parts add up to paid.
func shares(t money.Totals, paid int64) []int64 {
	out := make([]int64, len(t.Breakdown))
	var gross, given int64
	for i, b := range t.Breakdown {
		gross += b.BaseCents + b.VATCents
		sum := money.RoundDiv(new(big.Int).Mul(big.NewInt(paid), big.NewInt(gross)), big.NewInt(t.GrossCents))
		out[i], given = sum-given, sum
	}
	return out
}

// answerFile writes the status given to a received invoice.
func (s *Service) answerFile(m Message, r Received) afnor.File {
	issued, _ := time.Parse(time.DateOnly, r.Invoice.IssueDate)
	msg := cdar.Message{ID: m.ID, Created: s.Clock.Now().In(s.TZ),
		State:  m.Event.Code == cdar.StatusRefused,
		Issuer: cdar.Party{SIREN: r.Invoice.Buyer.SIREN, Name: r.Invoice.Buyer.Name, Role: cdar.RoleBuyer},
		Recipient: &cdar.Party{SIREN: r.Invoice.Seller.SIREN, Name: r.Invoice.Seller.Name, Role: cdar.RoleSeller,
			Address: r.Invoice.Seller.DirectoryAddress()},
		Number: r.Invoice.Number, TypeCode: r.Invoice.TypeCode, IssueDate: issued, SellerSIREN: r.Invoice.Seller.SIREN, Event: *m.Event}
	msg.Event.At = m.Event.At.In(s.TZ)
	return statusFile(m, r.Invoice.Number, msg)
}
