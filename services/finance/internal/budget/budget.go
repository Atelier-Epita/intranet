// Package budget implements site and project budgets per fiscal year and computes their
// consumption from committed purchases, approved expense claims and issued invoices.
package budget

import (
	"context"
	"errors"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/finance/internal/access"
	"github.com/Atelier-Epita/intranet/services/finance/internal/store"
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
	f := map[string]string{}
	in.Name, in.Notes = strings.TrimSpace(in.Name), strings.TrimSpace(in.Notes)
	if !access.ValidSite(in.SiteID) {
		f["site_id"] = "invalid"
	}
	if in.ProjectID != "" && !ids.Valid(in.ProjectID) {
		f["project_id"] = "invalid"
	}
	if in.Name == "" || len([]rune(in.Name)) > 200 {
		f["name"] = "required"
	}
	if in.FiscalYear < 2000 || in.FiscalYear > 2200 {
		f["fiscal_year"] = "range"
	}
	if in.AmountCents < 0 || in.AmountCents > 1e12 {
		f["amount_cents"] = "range"
	}
	if len([]rune(in.Notes)) > 2000 {
		f["notes"] = "max"
	}
	if len(f) > 0 {
		return problem.Validation(f)
	}
	b.SiteID, b.ProjectID, b.Name, b.FiscalYear, b.AmountCents, b.Notes = in.SiteID, in.ProjectID, in.Name, in.FiscalYear, in.AmountCents, in.Notes
	return nil
}

// Service handles budgets.
type Service struct {
	Store *store.Store
	// StartMonth returns the first month of the fiscal year.
	StartMonth func(ctx context.Context) int
	Now        func() time.Time
}

func (s *Service) now() time.Time {
	if s.Now != nil {
		return s.Now().UTC()
	}
	return time.Now().UTC()
}

var errNotFound = problem.NotFound("budget_not_found", "budget not found")

func unavailable(err error) error {
	if errors.Is(err, store.ErrConflict) {
		return problem.Conflict("concurrent_modification", "budget was modified concurrently, retry")
	}
	return problem.Unavailable("finance store unavailable").Wrap(err)
}

// Load returns a live budget with its consumption.
func (s *Service) Load(ctx context.Context, id string) (Budget, error) {
	if !ids.Valid(id) {
		return Budget{}, errNotFound
	}
	b, found, err := store.Get[Budget](ctx, s.Store.Budgets, store.ByID(id))
	switch {
	case err != nil:
		return b, unavailable(err)
	case !found || b.DeletedAt != nil:
		return b, errNotFound
	}
	return b, s.consume(ctx, &b)
}

// Prepare validates in and returns a new, unsaved budget.
func (s *Service) Prepare(ctx context.Context, in Input) (Budget, error) {
	b := Budget{ID: ids.New(), Version: 1, CreatedBy: principal.FromContext(ctx).ID, CreatedAt: s.now()}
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
	now := s.now()
	b.DeletedAt = &now
	b.Version++
	return s.save(ctx, &b, EventDeleted, "delete")
}

func (s *Service) save(ctx context.Context, b *Budget, typ, action string) error {
	b.UpdatedAt = s.now()
	err := s.Store.Tx(ctx, func(ctx context.Context) (store.Effects, error) {
		return store.Effects{
			Events: []store.Event{{Type: typ, Subject: b.ID, Site: b.SiteID, Data: map[string]any{"budget_id": b.ID,
				"site_id": b.SiteID, "project_id": b.ProjectID, "fiscal_year": b.FiscalYear, "amount_cents": b.AmountCents}}},
			Audit: []audit.Record{store.Record(ctx, "finance.budget."+action, b.ARN().String())},
		}, store.Put(ctx, s.Store.Budgets, b.ID, b.Version, b)
	})
	if err != nil {
		return unavailable(err)
	}
	return nil
}

// Filter narrows a list.
type Filter struct {
	Scope   authzclient.Scope
	Site    string
	Project string
	Year    int
}

// List returns a page of budgets with their consumption.
func (s *Service) List(ctx context.Context, f Filter, after string, limit int) ([]Budget, error) {
	d := mongox.NotDeleted(bson.D{})
	if f.Site != "" {
		d = append(d, bson.E{Key: "site_id", Value: f.Site})
	}
	if f.Project != "" {
		d = append(d, bson.E{Key: "project_id", Value: f.Project})
	}
	if f.Year != 0 {
		d = append(d, bson.E{Key: "fiscal_year", Value: f.Year})
	}
	if sc := access.ScopeFilter(f.Scope); sc != nil {
		d = append(d, sc...)
	}
	out, err := store.Page[Budget](ctx, s.Store.Budgets, d, after, limit)
	if err != nil {
		return nil, unavailable(err)
	}
	for i := range out {
		if err := s.consume(ctx, &out[i]); err != nil {
			return nil, err
		}
	}
	return out, nil
}
