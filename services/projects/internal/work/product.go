package work

import (
	"context"
	"strings"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/projects/internal/project"
)

// Product is something the project makes.
type Product struct {
	ID           string    `bson:"_id" json:"id"`
	ProjectID    string    `bson:"project_id" json:"project_id"`
	Name         string    `bson:"name" json:"name"`
	Quantity     int       `bson:"quantity" json:"quantity"`
	DoneQuantity int       `bson:"done_quantity" json:"done_quantity"`
	Notes        string    `bson:"notes" json:"notes"`
	CreatedAt    time.Time `bson:"created_at" json:"created_at"`
	UpdatedAt    time.Time `bson:"updated_at" json:"updated_at"`
}

// ProductPatch holds product fields; nil fields are kept on update (name and quantity are
// required on creation).
type ProductPatch struct {
	Name         *string `json:"name" binding:"omitempty,max=200"`
	Quantity     *int    `json:"quantity"`
	DoneQuantity *int    `json:"done_quantity"`
	Notes        *string `json:"notes" binding:"omitempty,max=2000"`
}

func (in ProductPatch) apply(p Product) Product {
	if in.Name != nil {
		p.Name = strings.TrimSpace(*in.Name)
	}
	if in.Notes != nil {
		p.Notes = strings.TrimSpace(*in.Notes)
	}
	if in.Quantity != nil {
		p.Quantity = *in.Quantity
	}
	if in.DoneQuantity != nil {
		p.DoneQuantity = *in.DoneQuantity
	}
	return p
}

func validateProduct(p Product) error {
	f := map[string]string{}
	if p.Name == "" || len([]rune(p.Name)) > 200 {
		f["name"] = "required"
	}
	if p.Quantity < 1 || p.Quantity > 1_000_000 {
		f["quantity"] = "min"
	}
	if p.DoneQuantity < 0 || p.DoneQuantity > p.Quantity {
		f["done_quantity"] = "range"
	}
	if len([]rune(p.Notes)) > 2000 {
		f["notes"] = "max"
	}
	if len(f) > 0 {
		return problem.Validation(f)
	}
	return nil
}

// CreateProduct adds a product to p.
func (s *Service) CreateProduct(ctx context.Context, p project.Project, in ProductPatch) (Product, error) {
	now := s.now()
	pr := in.apply(Product{ID: ids.New(), ProjectID: p.ID, CreatedAt: now, UpdatedAt: now})
	if err := validateProduct(pr); err != nil {
		return pr, err
	}
	return pr, s.write(ctx, TypeProduct, "create", p, pr.ID, insert(pr))
}

// UpdateProduct patches a product of p.
func (s *Service) UpdateProduct(ctx context.Context, p project.Project, id string, in ProductPatch) (Product, error) {
	cur, err := get[Product](ctx, s, TypeProduct, p, id)
	if err != nil {
		return cur, err
	}
	pr := in.apply(cur)
	pr.UpdatedAt = s.now()
	if err := validateProduct(pr); err != nil {
		return cur, err
	}
	return pr, s.write(ctx, TypeProduct, "update", p, id, replace(TypeProduct, p, id, pr))
}

// ListProducts returns a page of the products of p.
func (s *Service) ListProducts(ctx context.Context, p project.Project, after string, limit int) ([]Product, error) {
	return list[Product](ctx, s, TypeProduct, p, nil, after, limit)
}
