package testenv

import (
	"context"
	"sync"

	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/services/sales/internal/production"
)

// Projects is a fake projects service: it records created and deleted projects and can fail.
type Projects struct {
	mu      sync.Mutex
	Created []production.ProjectInput
	IDs     []string
	Deleted []string
	// Fail makes the next creation fail with this error.
	Fail error
}

// Create implements production.Projects.
func (p *Projects) Create(_ context.Context, in production.ProjectInput) (string, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if err := p.Fail; err != nil {
		p.Fail = nil
		return "", err
	}
	id := ids.New()
	p.Created, p.IDs = append(p.Created, in), append(p.IDs, id)
	return id, nil
}

// Delete implements production.Projects.
func (p *Projects) Delete(_ context.Context, id string) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.Deleted = append(p.Deleted, id)
	return nil
}
