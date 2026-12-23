package project

import (
	"context"
	"slices"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/eventstore"
)

// ModuleProduction is the module following the making of what was sold.
const ModuleProduction = "production"

// Modules lists the optional parts of a project. The overview, members and keys are always there.
var Modules = []string{"needs", "products", "costs", "treasury", "files", "events", "inventory", ModuleProduction}

// ValidModules reports whether every module is known and given once.
func ValidModules(list []string) bool {
	for i, m := range list {
		if !slices.Contains(Modules, m) || slices.Contains(list[:i], m) {
			return false
		}
	}
	return true
}

// withModules gives the projects older than the modules the ones they always showed.
func withModules(p Project) Project {
	if p.Modules != nil {
		return p
	}
	p.Modules = slices.DeleteFunc(slices.Clone(Modules), func(m string) bool { return m == ModuleProduction })
	if p.OrderID != "" {
		p.Modules = append([]string{ModuleProduction}, p.Modules...)
		p.DefaultModule = ModuleProduction
	}
	return p
}

// EnsureModule shows a module of a project, after the others when it was hidden.
func (s *Service) EnsureModule(ctx context.Context, id, module string) error {
	_, err := s.mutate(ctx, id, "show_module", audit.Success, func(p *Project) []eventstore.Change {
		if slices.Contains(p.Modules, module) {
			return nil
		}
		p.Modules = append(p.Modules, module)
		return []eventstore.Change{{Type: EventUpdated, Data: UpdatedData{
			ProjectID: p.ID, Fields: []string{"modules"}, Name: p.Name, CustomerID: p.CustomerID, Tags: p.Tags,
		}}}
	})
	return err
}
