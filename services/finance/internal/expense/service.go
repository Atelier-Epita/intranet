package expense

import (
	"context"
	"strings"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/clock"
	"github.com/Atelier-Epita/intranet/pkg/docstore"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/pagination"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/finance/internal/access"
	"github.com/Atelier-Epita/intranet/services/finance/internal/ledger"
	"github.com/Atelier-Epita/intranet/services/finance/internal/settings"
	"github.com/Atelier-Epita/intranet/services/finance/internal/store"
	"github.com/Atelier-Epita/intranet/services/finance/internal/valid"
)

// Service handles expense claims.
type Service struct {
	Store    *store.Store
	Settings *settings.Service
	TZ       *time.Location
	Clock    clock.Func
}

func (s *Service) today() string { return s.Clock.Now().In(s.TZ).Format(time.DateOnly) }

var (
	errNotFound = problem.NotFound("expense_not_found", "expense claim not found")
	errLocked   = problem.Conflict("expense_locked", "the expense claim can no longer be changed")
)

// Load returns a live claim.
func (s *Service) Load(ctx context.Context, id string) (Expense, error) {
	return store.Load[Expense](ctx, s.Store.Expenses, id, errNotFound)
}

// Prepare validates in and returns a new, unsaved draft of the user in ctx.
func (s *Service) Prepare(ctx context.Context, in Input) (Expense, error) {
	uid := principal.FromContext(ctx).UserID() //nolint:forbidigo // attribution
	if uid == "" {
		return Expense{}, problem.Forbidden("a user account is required")
	}
	e := Expense{ID: ids.New(), Version: 1, Status: StatusDraft, RequesterID: uid, CreatedAt: s.Clock.Now()}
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
	now := s.Clock.Now()
	e.DeletedAt = &now
	e.Version++
	return s.save(ctx, &e, EventDeleted, "delete")
}

// Submit sends a draft to the treasurers.
func (s *Service) Submit(ctx context.Context, e Expense) (Expense, error) {
	if e.Status != StatusDraft {
		return e, errLocked
	}
	now := s.Clock.Now()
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
	if !valid.Max(comment, 1000) {
		return e, problem.Validation(map[string]string{"comment": "max"})
	}
	now := s.Clock.Now()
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
	fy, err := ledger.OpenYear(ctx, s.Store, e.SiteID, date, cfg.FiscalYearStartMonth)
	if err != nil {
		return e, err
	}
	code := MemberCode(e.RequesterID)
	entry := ledger.Expense(ledger.Piece{Site: e.SiteID, Date: e.Date, Year: fy, Ref: "NDF-" + e.ID[len(e.ID)-8:],
		Label: "Note de frais " + e.Title, Source: ledger.Source{Kind: "expense", ID: e.ID}, Settings: cfg},
		ledger.Aux{Code: code, Label: "Membre " + code}, e.Category, e.AmountCents, e.VATCents)
	return e, s.save(ctx, &e, EventApproved, "approve", func(ctx context.Context) error {
		return ledger.Post(ctx, s.Store, entry)
	})
}

func (s *Service) save(ctx context.Context, e *Expense, typ, action string, extra ...func(context.Context) error) error {
	e.UpdatedAt = s.Clock.Now()
	eff := s.Store.Change(ctx, docstore.Event{Type: typ, Subject: e.ID, Site: e.SiteID, Data: dataOf(*e)}, "finance.expense."+action, e.ARN())
	return store.Problem(s.Store.Save(ctx, s.Store.Expenses, e.ID, e.Version, e, eff, extra...), "expense claim")
}

// Settle implements payment.Settler for approved claims (outgoing reimbursements).
func (s *Service) Settle(ctx context.Context, cfg settings.Settings, id, site string, amountCents int64, _ string, incoming bool) (ledger.Settlement, docstore.Effects, error) {
	e, err := store.Live[Expense](ctx, s.Store.Expenses, id, errNotFound)
	if err != nil {
		return ledger.Settlement{}, docstore.Effects{}, err
	}
	if e.SiteID != site || incoming || e.Status != StatusApproved || amountCents > e.AmountCents-e.PaidCents {
		return ledger.Settlement{}, docstore.Effects{}, problem.Conflict("allocation_mismatch", "the expense claim "+e.Title+" cannot take this payment")
	}
	e.PaidCents += amountCents
	if e.PaidCents == e.AmountCents {
		e.Status = StatusReimbursed
	}
	e.Version++
	e.UpdatedAt = s.Clock.Now()
	if err := store.Put(ctx, s.Store.Expenses, e.ID, e.Version, e); err != nil {
		return ledger.Settlement{}, docstore.Effects{}, err
	}
	code := MemberCode(e.RequesterID)
	return ledger.Settlement{Account: cfg.Accounts.Members, Aux: ledger.Aux{Code: code, Label: "Membre " + code}, Label: e.Title,
			AmountCents: amountCents},
		docstore.Effects{Events: []docstore.Event{{Type: EventReimbursed, Subject: e.ID, Site: e.SiteID, Data: dataOf(e)}}}, nil
}

// Sorts are the sort orders of the expense claim list.
var Sorts = pagination.Sortable{
	"amount":   {Key: "amount_cents"},
	"category": {Key: "category"},
	"date":     {Key: "date"},
	"status":   {Key: "status"},
	"title":    {Key: "title", Text: true},
}

// Filter narrows a list; requesters always see their own claims.
type Filter struct {
	Order   *pagination.Order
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
	d := store.Where([2]string{"site_id", f.Site}, [2]string{"project_id", f.Project}, [2]string{"status", f.Status},
		[2]string{"budget_id", f.Budget})
	d = store.And(mongox.NotDeleted(d), access.OwnFilter(f.Scope, "requester_id", f.UserID, f.Mine))
	return store.PageBy[Expense](ctx, s.Store.Expenses, d, f.Order, after, limit)
}
