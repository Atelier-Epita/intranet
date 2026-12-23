package purchasing

import (
	"context"
	"net/http"

	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/sales/internal/order"
)

// Item is what sales reads of a production item of a project.
type Item struct {
	ID            string `json:"id"`
	OrderID       string `json:"order_id"`
	LineID        string `json:"line_id"`
	Code          string `json:"code"`
	Kind          string `json:"kind"`
	Status        string `json:"status"`
	ReplacesID    string `json:"replaces_id"`
	FailureReason string `json:"failure_reason"`
}

// Projects reads the production items of projects on behalf of the caller.
type Projects interface {
	Item(ctx context.Context, id string) (Item, error)
	Items(ctx context.Context, projectID string) ([]Item, error)
}

// hidden reports whether projects refused to show something to the caller.
func hidden(err error) bool {
	s := problem.From(err).Status
	return s == http.StatusForbidden || s == http.StatusNotFound
}

// Trace returns the trace of an order. Without access to the project it has no items.
func (s *Service) Trace(ctx context.Context, o order.Order) (Trace, error) {
	links, err := s.Links(ctx, o.ID)
	if err != nil {
		return Trace{}, err
	}
	var items []Item
	if o.ProjectID != "" {
		if items, err = s.Projects.Items(ctx, o.ProjectID); err != nil && !hidden(err) {
			return Trace{}, err
		}
	}
	t := Build(o, items, links)
	t.ItemsHidden = err != nil
	return t, nil
}

// Margin returns the margin of an order.
func (s *Service) Margin(ctx context.Context, o order.Order) (Margin, error) {
	links, err := s.Links(ctx, o.ID)
	if err != nil {
		return Margin{}, err
	}
	return Compute(o, links), nil
}
