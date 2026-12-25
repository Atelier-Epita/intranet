package invoice

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/cryptox"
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
	p := doc.Party{Name: sl.Name, SIRET: sl.SIRET, VATNumber: sl.VATNumber, Line1: sl.Address, Country: "FR", Email: sl.Email, ElectronicAddress: sl.ElectronicAddress}
	if m := postalRe.FindStringSubmatch(sl.Address); m != nil {
		p.Line1, p.PostalCode, p.City = m[1], m[2], m[3]
	}
	return p
}

func day(iso string) time.Time {
	t, _ := time.Parse(time.DateOnly, iso)
	return t
}

var errErased = problem.Conflict("customer_erased", "the customer was erased, only the archived PDF is left")

// Document returns the printable document of an issued invoice (buyer identity decrypted).
func (s *Service) Document(ctx context.Context, inv Invoice) (doc.Document, error) {
	d := doc.Document{TypeCode: doc.TypeInvoice, Title: "FACTURE", Number: inv.Number, IssueDate: day(inv.IssueDate), DueDate: day(inv.DueDate),
		ServiceDate: frDate(inv.ServiceDate), Subject: inv.Subject, Lines: inv.Lines, Totals: inv.Totals, Print: inv.Print, Notes: inv.Notes,
		VATExemptionReason: inv.VATExemptionReason, Tax: taxOf(inv), Framework: framework(inv.OperationCategory),
		Processing: processing[inv.Regime], Draft: !inv.Issued()}
	if inv.Kind == KindCreditNote {
		d.TypeCode, d.Title = doc.TypeCreditNote, "AVOIR"
		d.PrecedingNumber, d.PrecedingDate = inv.CreditedNumber, day(inv.CreditedIssueDate)
	}
	if inv.Seller != nil {
		d.Seller, d.IBAN, d.BIC = SellerParty(*inv.Seller), inv.Seller.IBAN, inv.Seller.BIC
	}
	if inv.Buyer != nil {
		b := *inv.Buyer
		if err := b.convert(ctx, s.Keys.OpenField); errors.Is(err, cryptox.ErrShredded) {
			return d, errErased.Wrap(err)
		} else if err != nil {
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
		if inv.CustomerID != "" {
			c, err := s.Customers.Load(ctx, inv.CustomerID)
			switch {
			case err == nil:
				b := BuyerOf(c)
				b.Sealed = false
				inv.Buyer, inv.Regime = &b, RegimeOf(b)
			case problem.From(err).Status != http.StatusNotFound: // a deleted customer leaves the block empty
				return nil, err
			}
		}
		inv.Mentions = mentions(inv, cfg, cfg.PaymentTermsDays)
	}
	d, err := s.Document(ctx, inv)
	if err != nil {
		return nil, err
	}
	_ = s.Media.Load(ctx, &d) // unread pictures are only named
	return pdf.Render(d)
}

// Archived returns the archived PDF of inv, nil when there is none or it cannot be read.
func (s *Service) Archived(ctx context.Context, inv Invoice) []byte {
	if inv.PDF == nil || inv.PDF.State != PDFReady {
		return nil
	}
	b, err := s.Files.Content(ctx, inv.PDF.FileID)
	if err == nil && digest(b) == inv.PDF.SHA256 {
		return b
	}
	s.Log.WarnContext(ctx, "archived invoice not readable, rendered again", "invoice", inv.ID, "err", err)
	return nil
}

// PDF returns the Factur-X PDF of an issued invoice: the archived file, or a new rendering when it
// cannot be read. The invoices of an erased customer only exist as their archived file.
func (s *Service) PDF(ctx context.Context, inv Invoice) ([]byte, error) {
	if b := s.Archived(ctx, inv); b != nil {
		return b, nil
	}
	b, _, err := s.FacturX(ctx, inv)
	return b, unreadable(err)
}

// unreadable tells that the archived file, the only copy of the invoice of an erased customer, was not read.
func unreadable(err error) error {
	if errors.Is(err, cryptox.ErrShredded) {
		return problem.Unavailable("archived invoice not readable").Wrap(err)
	}
	return err
}

// XML returns the CII XML of an issued invoice, read from the archived file like PDF.
func (s *Service) XML(ctx context.Context, inv Invoice) ([]byte, error) {
	if b := s.Archived(ctx, inv); b != nil {
		if x, err := facturx.Extract(b); err == nil {
			return x, nil
		}
	}
	d, err := s.Document(ctx, inv)
	if err != nil {
		return nil, err
	}
	return facturx.XML(d), nil
}

func digest(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

// FacturX renders the PDF with its embedded CII XML, and the XML, of an issued invoice. Pictures that
// cannot be read are only named.
func (s *Service) FacturX(ctx context.Context, inv Invoice) ([]byte, []byte, error) {
	return s.facturX(ctx, inv, false)
}

// facturX fails when complete is set and the files service cannot give the pictures.
func (s *Service) facturX(ctx context.Context, inv Invoice, complete bool) ([]byte, []byte, error) {
	d, err := s.Document(ctx, inv)
	if err != nil {
		return nil, nil, err
	}
	if err := s.Media.Load(ctx, &d); err != nil && complete {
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

// completeAttempts is how many times the archiving waits for unreadable pictures (about a day). Past
// it the PDF only names them: the legal document must not depend on a picture lost by the storage.
const completeAttempts = 8

// Archive renders the Factur-X PDF of an issued invoice, stores it through the files service
// (owner: the invoice ARN) and queues it for the approved platform.
func (s *Service) Archive(ctx context.Context, inv Invoice) (Invoice, error) {
	if !inv.Issued() || inv.PDF == nil || inv.PDF.State == PDFReady {
		return inv, nil
	}
	data, _, err := s.facturX(ctx, inv, inv.PDF.Attempts < completeAttempts)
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
	p.State, p.FileID, p.SHA256, p.FacturX, p.LastError, p.NextAttemptAt = PDFReady, id, digest(data), true, "", nil
	inv.PDF = &p
	inv.Version++
	err = s.Store.TxEffects(ctx, func(ctx context.Context) (docstore.Effects, error) {
		_, err := s.Store.Invoices.UpdateOne(ctx, mongox.ByID(inv.ID), bson.D{
			{Key: "$set", Value: bson.D{{Key: "pdf", Value: p}}}, {Key: "$inc", Value: bson.D{{Key: "version", Value: 1}}}})
		if err == nil && inv.Transmission != nil && inv.Transmission.State == TransmissionPending {
			err = s.Platform.QueueInvoice(ctx, inv)
		}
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
