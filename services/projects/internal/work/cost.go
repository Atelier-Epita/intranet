package work

import (
	"context"
	"errors"
	"math"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/projects/internal/project"
)

// Currency is the only supported currency.
const Currency = "EUR"

// MaxAmountCents bounds a manual cost entry (absolute value).
const MaxAmountCents = 100_000_000_00

// CostEntry is a manual cost of a project.
type CostEntry struct {
	ID          string    `bson:"_id" json:"id"`
	ProjectID   string    `bson:"project_id" json:"project_id"`
	Label       string    `bson:"label" json:"label"`
	AmountCents int64     `bson:"amount_cents" json:"amount_cents"`
	Currency    string    `bson:"currency" json:"currency"`
	Date        string    `bson:"date" json:"date"`
	CreatedBy   string    `bson:"created_by" json:"created_by"`
	CreatedAt   time.Time `bson:"created_at" json:"created_at"`
	UpdatedAt   time.Time `bson:"updated_at" json:"updated_at"`
}

// CostPatch holds cost entry fields; nil fields are kept on update (label, amount and date are
// required on creation).
type CostPatch struct {
	Label       *string `json:"label" binding:"omitempty,max=200"`
	AmountCents *int64  `json:"amount_cents"`
	Currency    *string `json:"currency" binding:"omitempty,max=3"`
	Date        *string `json:"date" binding:"omitempty,max=10"`
}

func (in CostPatch) apply(c CostEntry) CostEntry {
	if in.Label != nil {
		c.Label = strings.TrimSpace(*in.Label)
	}
	if in.AmountCents != nil {
		c.AmountCents = *in.AmountCents
	}
	if in.Currency != nil {
		c.Currency = strings.ToUpper(strings.TrimSpace(*in.Currency))
	}
	if in.Date != nil {
		c.Date = strings.TrimSpace(*in.Date)
	}
	return c
}

func validateCost(c CostEntry) error {
	f := map[string]string{}
	if c.Label == "" || len([]rune(c.Label)) > 200 {
		f["label"] = "required"
	}
	if c.AmountCents == 0 || c.AmountCents > MaxAmountCents || c.AmountCents < -MaxAmountCents {
		f["amount_cents"] = "invalid"
	}
	if c.Currency != Currency {
		f["currency"] = "eq=EUR"
	}
	if _, err := time.Parse(time.DateOnly, c.Date); err != nil {
		f["date"] = "date"
	}
	if len(f) > 0 {
		return problem.Validation(f)
	}
	return nil
}

// CreateCost adds a manual cost entry to p.
func (s *Service) CreateCost(ctx context.Context, p project.Project, in CostPatch) (CostEntry, error) {
	now := s.now()
	pr := principal.FromContext(ctx)
	by := pr.UserID() //nolint:forbidigo // attribution
	if by == "" {
		by = pr.ID
	}
	c := in.apply(CostEntry{ID: ids.New(), ProjectID: p.ID, Currency: Currency, CreatedBy: by, CreatedAt: now, UpdatedAt: now})
	if err := validateCost(c); err != nil {
		return c, err
	}
	return c, s.write(ctx, TypeCost, "create", p, c.ID, insert(c))
}

// UpdateCost patches a manual cost entry of p.
func (s *Service) UpdateCost(ctx context.Context, p project.Project, id string, in CostPatch) (CostEntry, error) {
	cur, err := get[CostEntry](ctx, s, TypeCost, p, id)
	if err != nil {
		return cur, err
	}
	c := in.apply(cur)
	c.UpdatedAt = s.now()
	if err := validateCost(c); err != nil {
		return cur, err
	}
	return c, s.write(ctx, TypeCost, "update", p, id, replace(TypeCost, p, id, c))
}

// ListCosts returns a page of the manual cost entries of p.
func (s *Service) ListCosts(ctx context.Context, p project.Project, after string, limit int) ([]CostEntry, error) {
	return list[CostEntry](ctx, s, TypeCost, p, nil, after, limit)
}

// InventoryLine is one consumable consumed by a project.
type InventoryLine struct {
	ItemID    string  `json:"item_id"`
	Name      string  `json:"name,omitempty"`
	Unit      string  `json:"unit"`
	Quantity  float64 `json:"quantity"`
	CostCents int64   `json:"cost_cents"`
}

// Summary is the aggregated cost of a project.
type Summary struct {
	ProjectID  string `json:"project_id"`
	Currency   string `json:"currency"`
	TotalCents int64  `json:"total_cents"`
	Manual     struct {
		TotalCents int64 `json:"total_cents"`
		Count      int   `json:"count"`
	} `json:"manual"`
	Inventory struct {
		Available  bool            `json:"available"`
		TotalCents int64           `json:"total_cents"`
		Lines      []InventoryLine `json:"lines"`
	} `json:"inventory"`
	// Purchases is the finance extension point (not available yet).
	Purchases struct {
		Available  bool  `json:"available"`
		TotalCents int64 `json:"total_cents"`
	} `json:"purchases"`
}

// Cents converts an amount in euros to cents.
func Cents(eur float64) int64 { return int64(math.Round(eur * 100)) }

// Costs aggregates the manual entries and the inventory consumption of p. Inventory failures
// (unavailable, forbidden) mark the section as unavailable instead of failing.
func (s *Service) Costs(ctx context.Context, p project.Project) (Summary, error) {
	out := Summary{ProjectID: p.ID, Currency: Currency}
	out.Inventory.Lines = []InventoryLine{}
	cur, err := s.Store.Costs.Aggregate(ctx, bson.A{
		bson.D{{Key: "$match", Value: bson.D{{Key: "project_id", Value: p.ID}}}},
		bson.D{{Key: "$group", Value: bson.D{{Key: "_id", Value: nil},
			{Key: "total", Value: bson.D{{Key: "$sum", Value: "$amount_cents"}}},
			{Key: "count", Value: bson.D{{Key: "$sum", Value: 1}}}}}},
	})
	if err != nil {
		return out, unavailable(err)
	}
	var sums []struct {
		Total int64 `bson:"total"`
		Count int   `bson:"count"`
	}
	if err := cur.All(ctx, &sums); err != nil {
		return out, unavailable(err)
	}
	if len(sums) == 1 {
		out.Manual.TotalCents, out.Manual.Count = sums[0].Total, sums[0].Count
	}
	inv, err := s.Inventory.ProjectCosts(ctx, p.ID)
	switch {
	case err == nil:
		out.Inventory.Available, out.Inventory.TotalCents = true, Cents(inv.Total)
		for _, l := range inv.Lines {
			out.Inventory.Lines = append(out.Inventory.Lines, InventoryLine{
				ItemID: l.ItemID, Name: l.Name, Unit: l.Unit, Quantity: l.Quantity, CostCents: Cents(l.Cost)})
		}
	case errors.Is(err, context.Canceled):
		return out, err
	default:
		s.Log.WarnContext(ctx, "inventory costs unavailable", "project", p.ID, "err", err)
	}
	out.TotalCents = out.Manual.TotalCents + out.Inventory.TotalCents
	return out, nil
}
