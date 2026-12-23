package work

import (
	"context"
	"slices"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/projects/internal/project"
	"github.com/Atelier-Epita/intranet/services/projects/internal/store"
)

// Need kinds and statuses.
var (
	NeedKinds    = []string{"material", "tool", "consumable", "product"}
	NeedStatuses = []string{"planned", "requested", "ordered", "available"}
)

// DefaultUnit is the unit of the needs given without one.
const DefaultUnit = "piece"

// Need is something the project requires.
type Need struct {
	ID                string    `bson:"_id" json:"id"`
	ProjectID         string    `bson:"project_id" json:"project_id"`
	Kind              string    `bson:"kind" json:"kind"`
	Description       string    `bson:"description" json:"description"`
	Quantity          float64   `bson:"quantity" json:"quantity"`
	Unit              string    `bson:"unit" json:"unit"`
	ItemID            string    `bson:"item_id,omitempty" json:"item_id,omitempty"`
	Status            string    `bson:"status" json:"status"`
	PurchaseRequestID string    `bson:"purchase_request_id,omitempty" json:"purchase_request_id,omitempty"`
	CreatedAt         time.Time `bson:"created_at" json:"created_at"`
	UpdatedAt         time.Time `bson:"updated_at" json:"updated_at"`
}

// NeedPatch holds need fields; nil fields are kept on update (kind, description and quantity are
// required on creation).
type NeedPatch struct {
	Kind              *string  `json:"kind" binding:"omitempty,max=32"`
	Description       *string  `json:"description" binding:"omitempty,max=500"`
	Quantity          *float64 `json:"quantity"`
	Unit              *string  `json:"unit" binding:"omitempty,max=16"`
	ItemID            *string  `json:"item_id" binding:"omitempty,max=32"`
	Status            *string  `json:"status" binding:"omitempty,max=32"`
	PurchaseRequestID *string  `json:"purchase_request_id" binding:"omitempty,max=32"`
}

func (in NeedPatch) apply(n Need) Need {
	set := func(dst *string, v *string) {
		if v != nil {
			*dst = strings.TrimSpace(*v)
		}
	}
	set(&n.Kind, in.Kind)
	set(&n.Description, in.Description)
	set(&n.Unit, in.Unit)
	set(&n.ItemID, in.ItemID)
	set(&n.Status, in.Status)
	set(&n.PurchaseRequestID, in.PurchaseRequestID)
	if in.Quantity != nil {
		n.Quantity = *in.Quantity
	}
	return n
}

func validateNeed(n Need) error {
	f := map[string]string{}
	check := func(ok bool, field, tag string) {
		if !ok {
			f[field] = tag
		}
	}
	check(slices.Contains(NeedKinds, n.Kind), "kind", "oneof")
	check(n.Description != "" && len([]rune(n.Description)) <= 500, "description", "required")
	check(n.Quantity > 0 && n.Quantity <= 1e9, "quantity", "gt")
	check(n.Unit != "" && len([]rune(n.Unit)) <= 16, "unit", "invalid")
	check(n.ItemID == "" || ids.Valid(n.ItemID), "item_id", "invalid")
	check(slices.Contains(NeedStatuses, n.Status), "status", "oneof")
	check(n.PurchaseRequestID == "" || ids.Valid(n.PurchaseRequestID), "purchase_request_id", "invalid")
	return problem.Invalid(f)
}

func newNeed(in NeedPatch, projectID string, now time.Time) (Need, error) {
	n := in.apply(Need{ID: ids.New(), ProjectID: projectID, Unit: DefaultUnit, Status: NeedStatuses[0], CreatedAt: now, UpdatedAt: now})
	return n, validateNeed(n)
}

// CheckNeed reports whether in can create a need.
func CheckNeed(in NeedPatch) error {
	_, err := newNeed(in, "", time.Time{})
	return err
}

// CreateNeeds adds several needs to p, all or none.
func (s *Service) CreateNeeds(ctx context.Context, p project.Project, in []NeedPatch) error {
	if len(in) == 0 {
		return nil
	}
	docs, recs := make([]Need, len(in)), make([]audit.Record, len(in))
	for i, patch := range in {
		n, err := newNeed(patch, p.ID, s.Clock.Now())
		if err != nil {
			return err
		}
		docs[i], recs[i] = n, s.Store.Record(ctx, "projects.need.create", p.SubARN(TypeNeed, n.ID).String()).WithRef("project", p.ARN().String())
	}
	return store.Unavailable(s.Store.Tx(ctx, recs, func(ctx context.Context) error { return store.Insert(ctx, s.Store.Needs, docs...) }))
}

// CreateNeed adds a need to p.
func (s *Service) CreateNeed(ctx context.Context, p project.Project, in NeedPatch) (Need, error) {
	n, err := newNeed(in, p.ID, s.Clock.Now())
	if err != nil {
		return n, err
	}
	return n, s.write(ctx, TypeNeed, "create", p, n.ID, insert(n))
}

// UpdateNeed patches a need of p.
func (s *Service) UpdateNeed(ctx context.Context, p project.Project, id string, in NeedPatch) (Need, error) {
	return update(ctx, s, TypeNeed, p, id, func(n Need) (Need, error) {
		n = in.apply(n)
		n.UpdatedAt = s.Clock.Now()
		return n, validateNeed(n)
	})
}

// NeedFilter narrows a need list.
type NeedFilter struct {
	Kind   string
	Status string
}

// ListNeeds returns a page of the needs of p.
func (s *Service) ListNeeds(ctx context.Context, p project.Project, f NeedFilter, after string, limit int) ([]Need, error) {
	extra := bson.D{}
	if f.Status != "" {
		extra = append(extra, bson.E{Key: "status", Value: f.Status})
	}
	if f.Kind != "" {
		extra = append(extra, bson.E{Key: "kind", Value: f.Kind})
	}
	return list[Need](ctx, s, TypeNeed, p, extra, after, limit)
}
