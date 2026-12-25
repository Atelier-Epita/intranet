package party

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/cryptox"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/services/finance/internal/ledger"
	"github.com/Atelier-Epita/intranet/services/finance/internal/store"
)

const purgeBatch = 100

// PurgeDeleted erases the deleted individuals whose documents need not be kept any more: at once
// without any accounting document nor signed quote, otherwise s.Retention years after the end of the
// fiscal year of the last one. Destroying their key makes every sealed copy of their identity
// unreadable; the issued invoices and their archived PDF stay.
func (s *Service) PurgeDeleted(ctx context.Context) (int, error) {
	n, after := 0, ""
	for {
		ps, err := mongox.Find[Party](ctx, s.coll(), bson.D{{Key: "_id", Value: bson.D{{Key: "$gt", Value: after}}}, {Key: "sealed", Value: true},
			{Key: "deleted_at", Value: bson.D{{Key: "$ne", Value: nil}}}, {Key: "erased_at", Value: nil}},
			options.Find().SetSort(bson.D{{Key: "_id", Value: 1}}).SetLimit(purgeBatch))
		if err != nil || len(ps) == 0 {
			return n, err
		}
		for _, p := range ps {
			after = p.ID
			keep, err := s.retained(ctx, p.ID)
			if err != nil {
				return n, err
			}
			if keep {
				continue
			}
			if err := s.erase(ctx, p); err != nil {
				return n, err
			}
			n++
		}
	}
}

// retained reports whether a document of the party must still be kept.
func (s *Service) retained(ctx context.Context, id string) (bool, error) {
	cfg, err := s.Settings.Get(ctx)
	if err != nil {
		return false, err
	}
	type source struct {
		coll   *mongo.Collection
		filter bson.D
	}
	nonDraft := bson.D{{Key: "$ne", Value: "draft"}}
	sources := []source{
		{s.Store.Invoices, bson.D{{Key: "customer_id", Value: id}, {Key: "status", Value: nonDraft}}},
		{s.Store.Quotes, bson.D{{Key: "customer_id", Value: id}, {Key: "status", Value: "signed"}}},
	}
	if s.Role == RoleSupplier {
		sources = []source{{s.Store.Purchases, bson.D{{Key: "supplier_id", Value: id}, {Key: "status", Value: bson.D{{Key: "$in", Value: bson.A{"ordered", "received", "invoiced", "paid"}}}}}}}
	}
	for _, src := range sources {
		// The archived PDF replaces the sealed identity: an invoice not archived yet still needs it.
		docs, err := mongox.Find[struct {
			CreatedAt time.Time `bson:"created_at"`
			UpdatedAt time.Time `bson:"updated_at"`
			PDF       *struct {
				State string `bson:"state"`
			} `bson:"pdf"`
		}](ctx, src.coll, src.filter, options.Find().SetProjection(bson.D{{Key: "created_at", Value: 1}, {Key: "updated_at", Value: 1}, {Key: "pdf.state", Value: 1}}))
		if err != nil {
			return false, err
		}
		for _, d := range docs {
			last := d.UpdatedAt
			if d.CreatedAt.After(last) {
				last = d.CreatedAt
			}
			if d.PDF != nil && d.PDF.State != "ready" || !s.expired(last, cfg.FiscalYearStartMonth) {
				return true, nil
			}
		}
	}
	return false, nil
}

// expired reports whether a document last changed at t is past the retention period.
func (s *Service) expired(t time.Time, startMonth int) bool {
	_, end := ledger.FiscalYearBounds(ledger.FiscalYear(t, startMonth), startMonth)
	return s.Clock.Now().After(end.AddDate(s.Retention, 0, 1))
}

// erase destroys the key of p, then what is left in clear. The key goes first: a failure after it is
// retried by the next run.
func (s *Service) erase(ctx context.Context, p Party) error {
	if err := s.Keys.Shred(ctx, p.ID); err != nil {
		return err
	}
	rec := s.Store.Record(ctx, "finance."+s.Role+".erase", s.ARN(p.ID).String())
	return s.Store.Tx(ctx, []audit.Record{rec}, func(ctx context.Context) error {
		empty := Party{Kind: p.Kind, Emails: []string{}, SearchTerms: []string{}}
		_, err := s.coll().UpdateOne(ctx, mongox.ByID(p.ID), bson.D{
			{Key: "$set", Value: bson.D{{Key: "name", Value: ""}, {Key: "address", Value: empty.Address}, {Key: "emails", Value: empty.Emails},
				{Key: "search_terms", Value: empty.SearchTerms}, {Key: "erased_at", Value: s.Clock.Now()}}},
			{Key: "$unset", Value: bson.D{{Key: "phone", Value: ""}, {Key: "user_id", Value: ""}, {Key: "notes", Value: ""},
				{Key: "siren", Value: ""}, {Key: "siret", Value: ""}, {Key: "vat_number", Value: ""}}},
			{Key: "$inc", Value: bson.D{{Key: "version", Value: 1}}}})
		return err
	})
}

// SealNotes seals the notes on individuals stored in clear by older versions.
func (s *Service) SealNotes(ctx context.Context) (int, error) {
	ps, err := mongox.Find[Party](ctx, s.coll(), bson.D{{Key: "sealed", Value: true}, {Key: "erased_at", Value: nil},
		{Key: "notes", Value: bson.D{{Key: "$regex", Value: cryptox.ClearPattern}, {Key: "$options", Value: "s"}}}})
	if err != nil {
		return 0, err
	}
	for i, p := range ps {
		v, err := s.Keys.SealField(ctx, p.ID, notesField, p.Notes)
		if err == nil {
			_, err = s.coll().UpdateOne(ctx, bson.D{{Key: "_id", Value: p.ID}, {Key: "notes", Value: p.Notes}},
				bson.D{{Key: "$set", Value: bson.D{{Key: "notes", Value: v}}}})
		}
		if err != nil {
			return i, store.Problem(err, s.Role)
		}
	}
	return len(ps), nil
}
