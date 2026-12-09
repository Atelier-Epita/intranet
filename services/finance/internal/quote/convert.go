package quote

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/finance/internal/doc"
	"github.com/Atelier-Epita/intranet/services/finance/internal/invoice"
	"github.com/Atelier-Epita/intranet/services/finance/internal/money"
	"github.com/Atelier-Epita/intranet/services/finance/internal/pdf"
	"github.com/Atelier-Epita/intranet/services/finance/internal/store"
)

// Convert creates a draft invoice from an accepted quote (once) in one transaction.
func (s *Service) Convert(ctx context.Context, q Quote) (Quote, invoice.Invoice, error) {
	if q.Status != StatusAccepted {
		return q, invoice.Invoice{}, problem.Conflict("quote_not_accepted", "only accepted quotes can be converted")
	}
	if q.InvoiceID != "" {
		return q, invoice.Invoice{}, problem.Conflict("quote_converted", "the quote was already converted")
	}
	inv, err := s.Invoices.Prepare(ctx, invoice.Input{SiteID: q.SiteID, ProjectID: q.ProjectID, CustomerID: q.CustomerID,
		Subject: q.Subject, Lines: append([]money.Line{}, q.Lines...), Notes: q.Notes, OrderID: q.OrderID})
	if err != nil {
		return q, inv, err
	}
	inv.QuoteID, inv.UpdatedAt = q.ID, s.now()
	inv.SearchTerms = s.Store.Terms(inv.Texts()...)
	q.InvoiceID = inv.ID
	q.Version++
	q.UpdatedAt = s.now()
	err = s.Store.Tx(ctx, func(ctx context.Context) (store.Effects, error) {
		if err := store.Put(ctx, s.Store.Invoices, inv.ID, inv.Version, inv); err != nil {
			return store.Effects{}, err
		}
		eff := invoice.CreatedEffects(ctx, inv)
		eff.Add(effects(ctx, q, EventConverted, "convert"))
		return eff, store.Put(ctx, s.Store.Quotes, q.ID, q.Version, q)
	})
	if err != nil {
		return q, inv, unavailable(err)
	}
	return q, inv, nil
}

// Render returns the PDF of q with the current seller and customer details.
func (s *Service) Render(ctx context.Context, q Quote) ([]byte, error) {
	created, _ := time.Parse(time.DateOnly, q.CreatedAt.Format(time.DateOnly))
	until, _ := time.Parse(time.DateOnly, q.ValidUntil)
	d := doc.Document{TypeCode: doc.TypeQuote, Title: "DEVIS", Number: q.Number, IssueDate: created, DueDate: until,
		Subject: q.Subject, Lines: q.Lines, Totals: q.Totals, Notes: q.Notes, Draft: q.Status == StatusDraft,
		Mentions: []doc.Note{{Code: doc.NoteGeneral, Text: "Devis valable jusqu'au " + until.Format("02/01/2006") +
			". Bon pour accord : date, signature et mention « lu et approuvé »."}}}
	seller, cfg := s.Invoices.SellerOf(ctx)
	d.Seller, d.IBAN = invoice.SellerParty(seller), cfg.IBAN
	if q.CustomerID != "" {
		c, err := s.Invoices.Customers.Load(ctx, q.CustomerID)
		if err != nil {
			return nil, err
		}
		d.Buyer = doc.Party{Name: c.Name, SIREN: c.SIREN, SIRET: c.SIRET, VATNumber: c.VATNumber, Line1: c.Address.Line1,
			Line2: c.Address.Line2, PostalCode: c.Address.PostalCode, City: c.Address.City, Country: c.Address.Country}
	}
	return pdf.Render(d)
}

// ExpireDue marks sent quotes past their validity date as expired.
func (s *Service) ExpireDue(ctx context.Context) (int, error) {
	due, err := store.Find[Quote](ctx, s.Store.Quotes, bson.D{{Key: "status", Value: StatusSent},
		{Key: "valid_until", Value: bson.D{{Key: "$lt", Value: s.today()}}}, {Key: "deleted_at", Value: nil}},
		options.Find().SetLimit(200))
	if err != nil {
		return 0, err
	}
	n := 0
	for _, q := range due {
		if _, err := s.ChangeStatus(ctx, q, StatusExpired); err == nil {
			n++
		}
	}
	return n, nil
}
