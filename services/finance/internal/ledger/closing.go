package ledger

import (
	"context"
	"strconv"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/finance/internal/access"
	"github.com/Atelier-Epita/intranet/services/finance/internal/store"
)

var (
	errClosed = problem.Conflict("fiscal_year_closed", "this fiscal year is closed and takes no more entries")
	errNotEnd = problem.Conflict("fiscal_year_not_ended", "only a fiscal year that has ended can be closed")
)

// Closing is the state of a fiscal year on a site. It is kept with the entry number sequence, so
// that closing a year and posting an entry in it conflict.
type Closing struct {
	FiscalYear int        `bson:"-" json:"fiscal_year"`
	EndDate    string     `bson:"-" json:"end_date"`
	Closable   bool       `bson:"-" json:"closable"`
	ClosedAt   *time.Time `bson:"closed_at" json:"closed_at,omitempty"`
	ClosedBy   string     `bson:"closed_by" json:"closed_by,omitempty"`
}

// ClosingOf returns the state of a fiscal year; today is in the legal time zone.
func ClosingOf(ctx context.Context, st *store.Store, site string, year, startMonth int, today string) (Closing, error) {
	c, _, err := mongox.Get[Closing](ctx, st.Counters, mongox.ByID(CounterKey(site, year)))
	if err != nil {
		return c, err
	}
	_, end := FiscalYearBounds(year, startMonth)
	c.FiscalYear, c.EndDate = year, end.Format(time.DateOnly)
	c.Closable = c.ClosedAt == nil && c.EndDate < today
	return c, nil
}

// checkOpen refuses a closed fiscal year.
func checkOpen(ctx context.Context, st *store.Store, site string, year int) error {
	c, _, err := mongox.Get[Closing](ctx, st.Counters, mongox.ByID(CounterKey(site, year)))
	if err == nil && c.ClosedAt != nil {
		err = errClosed
	}
	return err
}

// Close closes for good a fiscal year that has ended: Post refuses it from now on.
func Close(ctx context.Context, st *store.Store, site string, year, startMonth int, now time.Time) (Closing, error) {
	c, err := ClosingOf(ctx, st, site, year, startMonth, now.Format(time.DateOnly))
	switch {
	case err != nil:
		return c, store.Problem(err, "")
	case c.ClosedAt != nil:
		return c, errClosed
	case !c.Closable:
		return c, errNotEnd
	}
	key := CounterKey(site, year)
	if err := st.EnsureCounter(ctx, key); err != nil {
		return c, store.Problem(err, "")
	}
	at := now.UTC().Truncate(time.Millisecond)
	c.Closable, c.ClosedAt, c.ClosedBy = false, &at, principal.FromContext(ctx).ID
	rec := st.Record(ctx, "finance.journal.close", access.Collection(access.TypeJournal, site).String()).WithRef("fiscal_year", strconv.Itoa(year))
	err = st.Tx(ctx, []audit.Record{rec}, func(ctx context.Context) error {
		res, err := st.Counters.UpdateOne(ctx, bson.D{{Key: "_id", Value: key}, {Key: "closed_at", Value: nil}},
			bson.D{{Key: "$set", Value: bson.D{{Key: "closed_at", Value: at}, {Key: "closed_by", Value: c.ClosedBy}}}})
		if err == nil && res.MatchedCount == 0 {
			err = errClosed
		}
		return err
	})
	return c, store.Problem(err, "")
}
