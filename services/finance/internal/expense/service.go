package expense

import (
	"context"
	"errors"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/finance/internal/access"
	"github.com/Atelier-Epita/intranet/services/finance/internal/ledger"
	"github.com/Atelier-Epita/intranet/services/finance/internal/settings"
	"github.com/Atelier-Epita/intranet/services/finance/internal/store"
)

// Service handles expense claims.
type Service struct {
	Store    *store.Store
	Settings *settings.Service
	TZ       *time.Location
	Now      func() time.Time
}

func (s *Service) now() time.Time {
	if s.Now != nil {
		return s.Now().UTC()
	}
	return time.Now().UTC()
}

func (s *Service) today() string {
	tz := s.TZ
	if tz == nil {
		tz = time.UTC
	}
	return s.now().In(tz).Format(time.DateOnly)
}

var (
	errNotFound   = problem.NotFound("expense_not_found", "expense claim not found")
	errLocked     = problem.Conflict("expense_locked", "the expense claim can no longer be changed")
	errConcurrent = problem.Conflict("concurrent_modification", "expense claim was modified concurrently, retry")
)

func unavailable(err error) error {
	if errors.Is(err, store.ErrConflict) {
		return errConcurrent
	}
	if p := problem.From(err); p.Status != 500 {
		return p
	}
	return problem.Unavailable("finance store unavailable").Wrap(err)
}

// Load returns a live claim.
func (s *Service) Load(ctx context.Context, id string) (Expense, error) {
	if !ids.Valid(id) {
		return Expense{}, errNotFound
	}
	e, found, err := store.Get[Expense](ctx, s.Store.Expenses, store.ByID(id))
	switch {
	case err != nil:
		return e, unavailable(err)
	case !found || e.DeletedAt != nil:
		return e, errNotFound
	}
	return e, nil
}

// Prepare validates in and returns a new, unsaved draft of the user in ctx.
func (s *Service) Prepare(ctx context.Context, in Input) (Expense, error) {
	uid := principal.FromContext(ctx).UserID() //nolint:forbidigo // attribution
	if uid == "" {
		return Expense{}, problem.Forbidden("a user account is required")
	}
	e := Expense{ID: ids.New(), Version: 1, Status: StatusDraft, RequesterID: uid, CreatedAt: s.now()}
	return e, e.apply(in, s.today())
}

// Create stores a prepared draft.
func (s *Service) Create(ctx context.Context, e Expense) (Expense, error) {
	return e, s.save(ctx, &e, EventCreated, "create")
}

// Update replaces the fields of a draft or submitted claim (back to draft when submitted).
func (s *Service) Update(ctx context.Context, e Expense, in Input) (Expense, error) {
	if !e.Editable() {
		return e, errLocked
	}
	in.SiteID = e.SiteID
	if err := e.apply(in, s.today()); err != nil {
		return e, err
	}
	e.Status = StatusDraft
	e.Version++
	return e, s.save(ctx, &e, EventUpdated, "update")
}

// Delete soft-deletes a draft.
func (s *Service) Delete(ctx context.Context, e Expense) error {
	if e.Status != StatusDraft && e.Status != StatusRefused {
		return errLocked
	}
	now := s.now()
	e.DeletedAt = &now
	e.Version++
	return s.save(ctx, &e, EventDeleted, "delete")
}

// Submit sends a draft to the treasurers.
func (s *Service) Submit(ctx context.Context, e Expense) (Expense, error) {
	if e.Status != StatusDraft {
		return e, errLocked
	}
	now := s.now()
	e.Status, e.SubmittedAt = StatusSubmitted, &now
	e.Version++
	return e, s.save(ctx, &e, EventSubmitted, "submit")
}

// Decide approves (posting the journal entry owed to the member) or refuses a submitted claim.
func (s *Service) Decide(ctx context.Context, e Expense, approve bool, comment string) (Expense, error) {
	if e.Status != StatusSubmitted {
		return e, errLocked
	}
	comment = strings.TrimSpace(comment)
	if len([]rune(comment)) > 1000 {
		return e, problem.Validation(map[string]string{"comment": "max"})
	}
	now := s.now()
	e.ApprovedBy, e.DecidedAt, e.DecisionComment = principal.FromContext(ctx).ID, &now, comment
	e.Version++
	if !approve {
		e.Status = StatusRefused
		return e, s.save(ctx, &e, EventRefused, "refuse")
	}
	e.Status = StatusApproved
	cfg, err := s.Settings.Get(ctx)
	if err != nil {
		return e, err
	}
	date, _ := time.Parse(time.DateOnly, e.Date)
	fy := ledger.FiscalYear(date, cfg.FiscalYearStartMonth)
	if err := s.Store.EnsureCounter(ctx, ledger.CounterKey(e.SiteID, fy)); err != nil {
		return e, unavailable(err)
	}
	code := MemberCode(e.RequesterID)
	entry := ledger.Expense(ledger.Piece{Site: e.SiteID, Date: e.Date, Year: fy, Ref: "NDF-" + e.ID[len(e.ID)-8:],
		Label: "Note de frais " + e.Title, Source: ledger.Source{Kind: "expense", ID: e.ID}, Settings: cfg},
		ledger.Aux{Code: code, Label: "Membre " + code}, e.Category, e.AmountCents, e.VATCents)
	return e, s.save(ctx, &e, EventApproved, "approve", func(ctx context.Context) error {
		_, err := ledger.Post(ctx, s.Store, entry)
		return err
	})
}

func (s *Service) save(ctx context.Context, e *Expense, typ, action string, extra ...func(context.Context) error) error {
	e.UpdatedAt = s.now()
	err := s.Store.Tx(ctx, func(ctx context.Context) (store.Effects, error) {
		if err := store.Put(ctx, s.Store.Expenses, e.ID, e.Version, e); err != nil {
			return store.Effects{}, err
		}
		for _, fn := range extra {
			if err := fn(ctx); err != nil {
				return store.Effects{}, err
			}
		}
		return store.Effects{
			Events: []store.Event{{Type: typ, Subject: e.ID, Site: e.SiteID, Data: dataOf(*e)}},
			Audit:  []audit.Record{store.Record(ctx, "finance.expense."+action, e.ARN().String())},
		}, nil
	})
	if err != nil {
		return unavailable(err)
	}
	return nil
}

// Settle implements payment.Settler for approved claims (outgoing reimbursements).
func (s *Service) Settle(ctx context.Context, cfg settings.Settings, id, site string, amountCents int64, incoming bool) (ledger.Settlement, store.Effects, error) {
	e, found, err := store.Get[Expense](ctx, s.Store.Expenses, store.ByID(id))
	switch {
	case err != nil:
		return ledger.Settlement{}, store.Effects{}, err
	case !found || e.DeletedAt != nil:
		return ledger.Settlement{}, store.Effects{}, errNotFound
	case e.SiteID != site || incoming || e.Status != StatusApproved || amountCents > e.AmountCents-e.PaidCents:
		return ledger.Settlement{}, store.Effects{}, problem.Conflict("allocation_mismatch", "the expense claim "+e.Title+" cannot take this payment")
	}
	e.PaidCents += amountCents
	if e.PaidCents == e.AmountCents {
		e.Status = StatusReimbursed
	}
	e.Version++
	e.UpdatedAt = s.now()
	if err := store.Put(ctx, s.Store.Expenses, e.ID, e.Version, e); err != nil {
		return ledger.Settlement{}, store.Effects{}, err
	}
	code := MemberCode(e.RequesterID)
	return ledger.Settlement{Account: cfg.Accounts.Members, Aux: ledger.Aux{Code: code, Label: "Membre " + code}, Label: e.Title,
			AmountCents: amountCents},
		store.Effects{Events: []store.Event{{Type: EventReimbursed, Subject: e.ID, Site: e.SiteID, Data: dataOf(e)}}}, nil
}

// Filter narrows a list; requesters always see their own claims.
type Filter struct {
	Scope   authzclient.Scope
	UserID  string
	Mine    bool
	Site    string
	Project string
	Status  string
	Budget  string
}

// List returns a page of claims.
func (s *Service) List(ctx context.Context, f Filter, after string, limit int) ([]Expense, error) {
	d := mongox.NotDeleted(bson.D{})
	for _, kv := range [][2]string{{"site_id", f.Site}, {"project_id", f.Project}, {"status", f.Status}, {"budget_id", f.Budget}} {
		if kv[1] != "" {
			d = append(d, bson.E{Key: kv[0], Value: kv[1]})
		}
	}
	if f.Mine {
		d = append(d, bson.E{Key: "requester_id", Value: f.UserID})
	} else {
		var own []bson.D
		if f.UserID != "" {
			own = append(own, bson.D{{Key: "requester_id", Value: f.UserID}})
		}
		if sc := access.ScopeFilter(f.Scope, own...); sc != nil {
			d = append(d, sc...)
		}
	}
	out, err := store.Page[Expense](ctx, s.Store.Expenses, d, after, limit)
	if err != nil {
		return nil, unavailable(err)
	}
	return out, nil
}
