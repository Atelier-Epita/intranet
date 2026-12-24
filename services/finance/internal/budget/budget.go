// Package budget implements site and project budgets per fiscal year and computes their
// consumption from committed purchases, approved expense claims and issued invoices.
package budget

import (
	"context"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/clock"
	"github.com/Atelier-Epita/intranet/pkg/docstore"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/pagination"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/finance/internal/access"
	"github.com/Atelier-Epita/intranet/services/finance/internal/settings"
	"github.com/Atelier-Epita/intranet/services/finance/internal/store"
	"github.com/Atelier-Epita/intranet/services/finance/internal/valid"
)

// Event types published on finance.budget.v1.
const (
	EventCreated = "finance.budget.created"
	EventUpdated = "finance.budget.updated"
	EventDeleted = "finance.budget.deleted"
)

// Consumption is computed on read (amounts excluding VAT, the association recovers it).
type Consumption struct {
	CommittedCents int64 `json:"committed_cents"`
	PaidCents      int64 `json:"paid_cents"`
	RevenueCents   int64 `json:"revenue_cents"`
	RemainingCents int64 `json:"remaining_cents"`
}

// Budget is a spending envelope of a site or project for a fiscal year.
type Budget struct {
	ID           string              `bson:"_id" json:"id"`
	Version      int64               `bson:"version" json:"version"`
	SiteID       string              `bson:"site_id" json:"site_id"`
	ProjectID    string              `bson:"project_id,omitempty" json:"project_id,omitempty"`
	Name         string              `bson:"name" json:"name"`
	FiscalYear   int                 `bson:"fiscal_year" json:"fiscal_year"`
	AmountCents  int64               `bson:"amount_cents" json:"amount_cents"`
	Notes        string              `bson:"notes,omitempty" json:"notes,omitempty"`
	CreatedBy    string              `bson:"created_by" json:"created_by"`
	CreatedAt    time.Time           `bson:"created_at" json:"created_at"`
	UpdatedAt    time.Time           `bson:"updated_at" json:"updated_at"`
	DeletedAt    *time.Time          `bson:"deleted_at" json:"-"`
	Capabilities access.Capabilities `bson:"-" json:"capabilities,omitempty"`
	Consumption  *Consumption        `bson:"-" json:"consumption,omitempty"`
}

// ARN returns the identifier of b.
func (b Budget) ARN() arn.ARN { return access.ARN(access.TypeBudget, b.SiteID, b.ID) }

// Parents returns the authz parents of b.
func (b Budget) Parents() []arn.ARN { return access.Parents(b.SiteID, b.ProjectID) }

// Input holds the editable fields.
type Input struct {
	SiteID      string `json:"site_id"`
	ProjectID   string `json:"project_id"`
	Name        string `json:"name"`
	FiscalYear  int    `json:"fiscal_year"`
	AmountCents int64  `json:"amount_cents"`
	Notes       string `json:"notes"`
}

func (b *Budget) apply(in Input) error {
	f := valid.Fields{}
	in.Name, in.Notes = strings.TrimSpace(in.Name), strings.TrimSpace(in.Notes)
	f.Check(arn.ValidSlug(in.SiteID), "site_id", "invalid")
	f.Check(valid.OptionalID(in.ProjectID), "project_id", "invalid")
	f.Check(valid.Required(in.Name, 200), "name", "required")
	f.Check(in.FiscalYear >= 2000 && in.FiscalYear <= 2200, "fiscal_year", "range")
	f.Check(in.AmountCents >= 0 && in.AmountCents <= 1e12, "amount_cents", "range")
	f.Check(valid.Max(in.Notes, 2000), "notes", "max")
	if err := f.Err(); err != nil {
		return err
	}
	b.SiteID, b.ProjectID, b.Name, b.FiscalYear, b.AmountCents, b.Notes = in.SiteID, in.ProjectID, in.Name, in.FiscalYear, in.AmountCents, in.Notes
	return nil
}

// Service handles budgets.
type Service struct {
	Store    *store.Store
	Settings *settings.Service
	Clock    clock.Func
}

var errNotFound = problem.NotFound("budget_not_found", "budget not found")

// Load returns a live budget with its consumption.
func (s *Service) Load(ctx context.Context, id string) (Budget, error) {
	b, err := store.Load[Budget](ctx, s.Store.Budgets, id, errNotFound)
	if err != nil {
		return b, err
	}
	return b, s.consume(ctx, &b, s.startMonth(ctx))
}

// Prepare validates in and returns a new, unsaved budget.
func (s *Service) Prepare(ctx context.Context, in Input) (Budget, error) {
	b := Budget{ID: ids.New(), Version: 1, CreatedBy: principal.FromContext(ctx).ID, CreatedAt: s.Clock.Now()}
	return b, b.apply(in)
}

// Create stores a prepared budget.
func (s *Service) Create(ctx context.Context, b Budget) (Budget, error) {
	return b, s.save(ctx, &b, EventCreated, "create")
}

// Update replaces the editable fields (site and project are kept).
func (s *Service) Update(ctx context.Context, b Budget, in Input) (Budget, error) {
	in.SiteID, in.ProjectID = b.SiteID, b.ProjectID
	if err := b.apply(in); err != nil {
		return b, err
	}
	b.Version++
	return b, s.save(ctx, &b, EventUpdated, "update")
}

// Delete soft-deletes b.
func (s *Service) Delete(ctx context.Context, b Budget) error {
	now := s.Clock.Now()
	b.DeletedAt = &now
	b.Version++
	return s.save(ctx, &b, EventDeleted, "delete")
}

func (s *Service) save(ctx context.Context, b *Budget, typ, action string) error {
	b.UpdatedAt = s.Clock.Now()
	ev := docstore.Event{Type: typ, Subject: b.ID, Site: b.SiteID, Data: map[string]any{"budget_id": b.ID,
		"site_id": b.SiteID, "project_id": b.ProjectID, "fiscal_year": b.FiscalYear, "amount_cents": b.AmountCents}}
	eff := s.Store.Change(ctx, ev, "finance.budget."+action, b.ARN())
	return store.Problem(s.Store.Save(ctx, s.Store.Budgets, b.ID, b.Version, b, eff), "budget")
}

// Sorts are the sort orders of the budget list.
var Sorts = pagination.Sortable{
	"name": {Key: "name", Text: true},
	"year": {Key: "fiscal_year"},
}

// Filter narrows a list.
type Filter struct {
	Order   *pagination.Order
	Scope   authzclient.Scope
	Site    string
	Project string
	Year    int
}

// List returns a page of budgets with their consumption.
func (s *Service) List(ctx context.Context, f Filter, after string, limit int) ([]Budget, error) {
	d := mongox.NotDeleted(store.Where([2]string{"site_id", f.Site}, [2]string{"project_id", f.Project}))
	if f.Year != 0 {
		d = append(d, bson.E{Key: "fiscal_year", Value: f.Year})
	}
	out, err := store.PageBy[Budget](ctx, s.Store.Budgets, store.And(d, access.ScopeFilter(f.Scope)), f.Order, after, limit)
	if err != nil || len(out) == 0 {
		return out, err
	}
	month := s.startMonth(ctx)
	for i := range out {
		if err := s.consume(ctx, &out[i], month); err != nil {
			return nil, err
		}
	}
	return out, nil
}
