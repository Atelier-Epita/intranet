package bank

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/docstore"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/lease"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/bank-sync/internal/provider"
)

const (
	// syncLease bounds one connection sync.
	syncLease = 30 * time.Minute
	// batch is the number of transactions imported per database transaction.
	batch = 500
	// periodDays is the longest date range asked from a provider in one call.
	periodDays = 90
	// maxBackfill is how far back a history import may start.
	maxBackfill = 3650 * 24 * time.Hour
)

// SyncResult summarises a synchronisation.
type SyncResult struct {
	Accounts int `json:"accounts"`
	Imported int `json:"imported"`
}

var errProviderDisabled = errors.New("bank: provider disabled")

// Sync imports the accounts, balances and new transactions of an active connection. Only one sync
// per connection runs at a time (lease).
func (s *Service) Sync(ctx context.Context, c Connection) (SyncResult, error) {
	return s.sync(ctx, c, nil)
}

// Backfill imports the transactions booked since from (at most ten years back) that are not known
// yet, in provider calls of at most periodDays. Banks may limit how far back they answer.
func (s *Service) Backfill(ctx context.Context, c Connection, from time.Time) (SyncResult, error) {
	from, today := provider.Day(from), provider.Day(s.Clock.Now())
	if from.After(today) || from.Before(today.Add(-maxBackfill)) {
		return SyncResult{}, problem.Validation(map[string]string{"from": "range"})
	}
	return s.sync(ctx, c, &from)
}

func (s *Service) sync(ctx context.Context, c Connection, backfillFrom *time.Time) (SyncResult, error) {
	if c.Status != StatusActive {
		return SyncResult{}, problem.Conflict("not_active", "only active connections can be synchronised")
	}
	l := lease.New(s.Store.DB, "bank-sync-connection-"+c.ID, syncLease)
	ok, err := l.Acquire(ctx)
	if err != nil {
		return SyncResult{}, unavailable(err)
	}
	if !ok {
		return SyncResult{}, problem.Conflict("sync_in_progress", "a synchronisation of this connection is running")
	}
	defer func() { _ = l.Release(context.WithoutCancel(ctx)) }()
	res, serr := s.syncAccounts(ctx, c, backfillFrom)
	if err := s.finish(ctx, c, serr); err != nil {
		return res, err
	}
	return res, syncProblem(serr)
}

func syncProblem(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, provider.ErrConsent):
		return problem.Conflict("consent_expired", "the bank consent expired or was revoked").Wrap(err)
	case errors.Is(err, provider.ErrCredentials):
		return problem.Conflict("credentials_rejected", "the provider rejected the stored credentials").Wrap(err)
	case errors.Is(err, errProviderDisabled):
		return problem.Conflict("provider_disabled", "the provider of this connection is disabled").Wrap(err)
	case problem.From(err).Status == 503:
		return err
	}
	return problem.BadGateway("bank provider unavailable").Wrap(err)
}

func (s *Service) syncAccounts(ctx context.Context, c Connection, backfillFrom *time.Time) (SyncResult, error) {
	var res SyncResult
	p, ok := s.Providers[c.Provider]
	if !ok {
		return res, errProviderDisabled
	}
	sess, err := s.session(ctx, c)
	if err != nil {
		return res, unavailable(err)
	}
	accs, err := p.Accounts(ctx, sess)
	if err != nil {
		return res, err
	}
	for _, pa := range accs {
		a, err := s.upsertAccount(ctx, c, pa)
		if err != nil {
			return res, err
		}
		n, err := s.importAccount(ctx, p, sess, a, backfillFrom)
		res.Imported += n
		if err != nil {
			return res, err
		}
		res.Accounts++
	}
	return res, nil
}

// relink points the account a renewed session knows under a new reference at its existing record:
// aggregators issue new account references per session, so the masked IBAN and currency identify it.
func (s *Service) relink(ctx context.Context, c Connection, pa provider.Account) error {
	masked := provider.MaskIBAN(pa.IBAN)
	if masked == "" {
		return nil
	}
	n, err := s.Store.Accounts.CountDocuments(ctx, bson.D{{Key: "connection_id", Value: c.ID}, {Key: "ref", Value: pa.Ref}})
	if err != nil || n > 0 {
		return err
	}
	_, err = s.Store.Accounts.UpdateOne(ctx, bson.D{{Key: "connection_id", Value: c.ID}, {Key: "iban_masked", Value: masked},
		{Key: "currency", Value: pa.Currency}}, bson.D{{Key: "$set", Value: bson.D{{Key: "ref", Value: pa.Ref}}}})
	return err
}

func (s *Service) upsertAccount(ctx context.Context, c Connection, pa provider.Account) (Account, error) {
	now := s.Clock.Now()
	if err := s.relink(ctx, c, pa); err != nil {
		return Account{}, unavailable(err)
	}
	set := bson.D{
		{Key: "site_id", Value: c.SiteID}, {Key: "provider", Value: c.Provider}, {Key: "name", Value: pa.Name},
		{Key: "iban_masked", Value: provider.MaskIBAN(pa.IBAN)}, {Key: "currency", Value: pa.Currency},
		{Key: "status", Value: AccountActive}, {Key: "updated_at", Value: now},
	}
	if b := pa.Balance; b != nil {
		set = append(set, bson.E{Key: "balance", Value: Balance{AmountCents: b.AmountCents, Currency: b.Currency, Type: b.Type, At: b.At.UTC()}})
	}
	var a Account
	err := s.Store.Accounts.FindOneAndUpdate(ctx,
		bson.D{{Key: "connection_id", Value: c.ID}, {Key: "ref", Value: pa.Ref}},
		bson.D{{Key: "$set", Value: set}, {Key: "$setOnInsert", Value: bson.D{{Key: "_id", Value: ids.New()}, {Key: "created_at", Value: now}}}},
		options.FindOneAndUpdate().SetUpsert(true).SetReturnDocument(options.After)).Decode(&a)
	if err != nil {
		return a, unavailable(err)
	}
	return a, nil
}

// window returns the dates to read: from backfillFrom when set, else from the last synced date
// minus the overlap, else the lookback.
func (s *Service) window(a Account, backfillFrom *time.Time) (from, to time.Time) {
	to = provider.Day(s.Clock.Now())
	switch {
	case backfillFrom != nil:
		from = *backfillFrom
	case a.SyncedUntil != nil:
		from = provider.Day(a.SyncedUntil.Add(-s.Settings.Overlap))
	default:
		from = to.Add(-s.Settings.Lookback)
	}
	return from, to
}

// periods splits [from, to] into consecutive date ranges of at most periodDays days.
func periods(from, to time.Time) [][2]time.Time {
	var out [][2]time.Time
	for start := from; !start.After(to); {
		end := start.AddDate(0, 0, periodDays-1)
		if end.After(to) {
			end = to
		}
		out = append(out, [2]time.Time{start, end})
		start = end.AddDate(0, 0, 1)
	}
	if len(out) == 0 {
		out = append(out, [2]time.Time{from, to})
	}
	return out
}

// importAccount reads the transactions of a and imports the unknown ones with their events.
func (s *Service) importAccount(ctx context.Context, p provider.Provider, sess provider.Session, a Account, backfillFrom *time.Time) (int, error) {
	from, to := s.window(a, backfillFrom)
	ranges := periods(from, to)
	imported := 0
	for n, r := range ranges {
		txs, err := p.Transactions(ctx, sess, a.Ref, r[0], r[1])
		if err != nil {
			return imported, err
		}
		fresh, err := s.unknown(ctx, a, txs)
		if err != nil {
			return imported, err
		}
		for i := 0; i == 0 || i < len(fresh); i += batch {
			chunk := fresh[i:min(i+batch, len(fresh))]
			last := n == len(ranges)-1 && i+batch >= len(fresh)
			if len(chunk) == 0 && !last {
				continue
			}
			if err := s.importBatch(ctx, a, chunk, last, to); err != nil {
				return imported, err
			}
			imported += len(chunk)
		}
	}
	return imported, nil
}

// unknown converts the transactions not imported yet, oldest first.
func (s *Service) unknown(ctx context.Context, a Account, txs []provider.Transaction) ([]Transaction, error) {
	refs := make([]string, 0, len(txs))
	for _, t := range txs {
		refs = append(refs, t.ID)
	}
	known, err := mongox.Find[struct {
		ProviderID string `bson:"provider_id"`
	}](ctx, s.Store.Transactions, bson.D{{Key: "account_id", Value: a.ID}, {Key: "provider_id", Value: bson.D{{Key: "$in", Value: refs}}}},
		options.Find().SetProjection(bson.D{{Key: "provider_id", Value: 1}}))
	if err != nil {
		return nil, unavailable(err)
	}
	seen := map[string]bool{}
	for _, k := range known {
		seen[k.ProviderID] = true
	}
	now := s.Clock.Now()
	var out []Transaction
	for _, t := range txs {
		if seen[t.ID] || t.ID == "" {
			continue
		}
		seen[t.ID] = true
		tx := Transaction{
			ID: ids.New(), SiteID: a.SiteID, AccountID: a.ID, ConnectionID: a.ConnectionID, ProviderID: t.ID,
			BookingDate: t.BookingDate.Format(time.DateOnly), AmountCents: t.AmountCents, Currency: t.Currency,
			Counterparty: t.Counterparty, Remittance: t.Remittance, Category: t.Category, ImportedAt: now,
		}
		if t.ValueDate != nil {
			tx.ValueDate = t.ValueDate.Format(time.DateOnly)
		}
		out = append(out, tx)
	}
	slices.SortStableFunc(out, func(x, y Transaction) int { return strings.Compare(x.BookingDate, y.BookingDate) })
	return out, nil
}

// importBatch inserts txs with their events; the last batch also advances the account sync date.
func (s *Service) importBatch(ctx context.Context, a Account, txs []Transaction, last bool, until time.Time) error {
	eff := docstore.Effects{Audit: []audit.Record{
		s.Store.Record(ctx, "bank.account.sync", a.ARN().String()).WithRef("connection", a.ConnectionID)}}
	stored := make([]Transaction, len(txs))
	for i, t := range txs {
		texts, err := s.eventTexts(t)
		if err == nil {
			stored[i], err = s.sealTexts(ctx, t)
		}
		if err != nil {
			return unavailable(err)
		}
		eff.Events = append(eff.Events, docstore.Event{Type: EventTxImported, Subject: t.ID, Site: t.SiteID, Data: imported(t, texts)})
	}
	err := s.Store.TxEffects(ctx, func(ctx context.Context) (docstore.Effects, error) {
		if len(txs) > 0 {
			if _, err := s.Store.Transactions.InsertMany(ctx, stored); err != nil {
				return eff, err
			}
		}
		if !last {
			return eff, nil
		}
		_, err := s.Store.Accounts.UpdateOne(ctx, mongox.ByID(a.ID), bson.D{{Key: "$set", Value: bson.D{
			{Key: "synced_until", Value: until}, {Key: "last_sync_at", Value: s.Clock.Now()}}}})
		return eff, err
	})
	if err != nil {
		return unavailable(fmt.Errorf("bank: import account %s: %w", a.ID, err))
	}
	return nil
}
