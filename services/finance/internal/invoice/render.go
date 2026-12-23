package invoice

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"regexp"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/docstore"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/finance/internal/doc"
	"github.com/Atelier-Epita/intranet/services/finance/internal/facturx"
	"github.com/Atelier-Epita/intranet/services/finance/internal/pdf"
)

var postalRe = regexp.MustCompile(`^(.*?)[,\s]+(\d{5})\s+(.+)$`)

// SellerParty converts a seller to a printable party (the postal code and city are extracted
// from the single-line organisation address when possible).
func SellerParty(sl Seller) doc.Party {
	p := doc.Party{Name: sl.Name, SIRET: sl.SIRET, VATNumber: sl.VATNumber, Line1: sl.Address, Country: "FR", Email: sl.Email}
	if m := postalRe.FindStringSubmatch(sl.Address); m != nil {
		p.Line1, p.PostalCode, p.City = m[1], m[2], m[3]
	}
	return p
}

// platformNotConfigured is the platform state of every invoice until an approved e-invoicing
// platform (plateforme agréée) is chosen: nothing is transmitted.
const platformNotConfigured = "not_configured"

func day(iso string) time.Time {
	t, _ := time.Parse(time.DateOnly, iso)
	return t
}

// Document returns the printable document of an issued invoice (buyer identity decrypted).
func (s *Service) Document(ctx context.Context, inv Invoice) (doc.Document, error) {
	d := doc.Document{TypeCode: doc.TypeInvoice, Title: "FACTURE", Number: inv.Number, IssueDate: day(inv.IssueDate), DueDate: day(inv.DueDate),
		ServiceDate: frDate(inv.ServiceDate), Subject: inv.Subject, Lines: inv.Lines, Totals: inv.Totals, Notes: inv.Notes,
		VATExemptionReason: inv.VATExemptionReason, Draft: !inv.Issued()}
	if inv.Kind == KindCreditNote {
		d.TypeCode, d.Title = doc.TypeCreditNote, "AVOIR"
		d.PrecedingNumber, d.PrecedingDate = inv.CreditedNumber, day(inv.CreditedIssueDate)
	}
	if inv.Seller != nil {
		d.Seller, d.IBAN, d.BIC = SellerParty(*inv.Seller), inv.Seller.IBAN, inv.Seller.BIC
	}
	if inv.Buyer != nil {
		b := *inv.Buyer
		if err := b.convert(ctx, s.Keys.OpenString); err != nil {
			return d, fmt.Errorf("invoice: open buyer: %w", err)
		}
		d.Buyer = b.Party()
	}
	for _, m := range inv.Mentions {
		d.Mentions = append(d.Mentions, doc.Note(m))
	}
	return d, nil
}

// Preview renders a draft (watermarked) with the current customer and seller details.
func (s *Service) Preview(ctx context.Context, inv Invoice) ([]byte, error) {
	if !inv.Issued() {
		seller, cfg := s.SellerOf(ctx)
		if seller.Name != "" {
			inv.Seller = &seller
		}
		inv.Mentions = mentions(inv, cfg, cfg.PaymentTermsDays)
		if inv.CustomerID != "" {
			c, err := s.Customers.Load(ctx, inv.CustomerID)
			switch {
			case err == nil:
				b := BuyerOf(c)
				b.Sealed = false
				inv.Buyer = &b
			case problem.From(err).Status != http.StatusNotFound: // a deleted customer leaves the block empty
				return nil, err
			}
		}
	}
	d, err := s.Document(ctx, inv)
	if err != nil {
		return nil, err
	}
	return pdf.Render(d)
}

// FacturX returns the PDF with its embedded CII XML, and the XML, of an issued invoice.
func (s *Service) FacturX(ctx context.Context, inv Invoice) ([]byte, []byte, error) {
	d, err := s.Document(ctx, inv)
	if err != nil {
		return nil, nil, err
	}
	base, err := pdf.Render(d)
	if err != nil {
		return nil, nil, err
	}
	x := facturx.XML(d)
	out, err := facturx.Embed(base, x, facturx.Meta{Title: d.Title + " " + d.Number, Author: d.Seller.Name,
		Producer: pdf.Producer, Date: d.IssueDate})
	return out, x, err
}

// Archive renders the Factur-X PDF of an issued invoice, stores it through the files service
// (owner: the invoice ARN) and records its e-invoicing platform state (not for imported invoices,
// which were already transmitted by their original system).
func (s *Service) Archive(ctx context.Context, inv Invoice) (Invoice, error) {
	if !inv.Issued() || inv.PDF == nil || inv.PDF.State == PDFReady {
		return inv, nil
	}
	data, _, err := s.FacturX(ctx, inv)
	var id string
	if err == nil {
		parents := []string{}
		for _, p := range inv.Parents() {
			parents = append(parents, p.String())
		}
		id, err = s.Files.Upload(ctx, inv.ARN().String(), parents, inv.Number+".pdf", "invoice", data)
	}
	p := *inv.PDF
	p.Attempts++
	if err != nil {
		next := s.Clock.Now().Add(time.Duration(min(p.Attempts*p.Attempts, 144)) * 10 * time.Minute)
		p.LastError, p.NextAttemptAt = err.Error(), &next
		_, uerr := s.Store.Invoices.UpdateOne(ctx, mongox.ByID(inv.ID), bson.D{{Key: "$set", Value: bson.D{{Key: "pdf", Value: p}}}})
		if uerr != nil {
			return inv, uerr
		}
		inv.PDF = &p
		return inv, err
	}
	sum := sha256.Sum256(data)
	p.State, p.FileID, p.SHA256, p.FacturX, p.LastError, p.NextAttemptAt = PDFReady, id, hex.EncodeToString(sum[:]), true, "", nil
	if !inv.Imported {
		p.PlatformState = platformNotConfigured
	}
	inv.PDF = &p
	inv.Version++
	err = s.Store.TxEffects(ctx, func(ctx context.Context) (docstore.Effects, error) {
		_, err := s.Store.Invoices.UpdateOne(ctx, mongox.ByID(inv.ID), bson.D{
			{Key: "$set", Value: bson.D{{Key: "pdf", Value: p}}}, {Key: "$inc", Value: bson.D{{Key: "version", Value: 1}}}})
		return s.Effects(ctx, inv, EventArchived, "archive"), err
	})
	return inv, err
}

// archiveNew archives an invoice just issued; ArchivePending retries failures.
func (s *Service) archiveNew(ctx context.Context, inv Invoice) Invoice {
	out, err := s.Archive(ctx, inv)
	if err != nil {
		s.Log.WarnContext(ctx, "invoice archiving deferred", "invoice", inv.ID, "err", err)
	}
	return out
}

// ArchivePending retries the archiving of issued invoices whose PDF is not stored yet.
func (s *Service) ArchivePending(ctx context.Context) (int, error) {
	due, err := mongox.Find[Invoice](ctx, s.Store.Invoices, bson.D{{Key: "pdf.state", Value: PDFPending},
		{Key: "pdf.next_attempt_at", Value: bson.D{{Key: "$lte", Value: s.Clock.Now()}}}}, options.Find().SetLimit(20))
	if err != nil {
		return 0, err
	}
	n := 0
	for _, inv := range due {
		if _, err := s.Archive(ctx, inv); err == nil {
			n++
		} else {
			s.Log.WarnContext(ctx, "invoice archiving failed", "invoice", inv.ID, "err", err)
		}
	}
	return n, nil
}
