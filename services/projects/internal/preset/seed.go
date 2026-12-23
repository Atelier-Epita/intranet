package preset

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/docstore"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/projects/internal/project"
	"github.com/Atelier-Epita/intranet/services/projects/internal/store"
)

const seedMarker = "project-presets"

// seeds are the first presets, shown to French users.
func seeds() []Input {
	return []Input{
		{Name: "Projet d'atelier", Description: "Fabriquer quelque chose à l'atelier : besoins, fichiers et coûts.", Purpose: General,
			Modules: []string{"needs", "files", "costs"}, IsDefault: true},
		{Name: "Événement", Description: "Organiser un événement : besoins, planning, fichiers et matériel.", Purpose: General,
			Modules: []string{"needs", "events", "files", "inventory"}, Position: 1},
		{Name: "Projet complet", Description: "Tous les modules, sauf la production des ventes.", Purpose: General,
			Modules: []string{"needs", "products", "costs", "treasury", "files", "events", "inventory"}, Position: 2},
		{Name: "Vente", Description: "Produire une commande : le suivi de production d'abord.", Purpose: Sales,
			Modules:       []string{project.ModuleProduction, "files", "needs", "costs", "treasury"},
			DefaultModule: project.ModuleProduction, IsDefault: true, Position: 3},
	}
}

// Seed adds the first presets, once: those deleted later do not come back.
func (s *Service) Seed(ctx context.Context) error {
	ctx = principal.ServiceContext(ctx, store.Service)
	err := s.Store.Write(ctx, Type, func(ctx context.Context) (docstore.Effects, error) {
		var eff docstore.Effects
		_, found, err := mongox.Get[bson.M](ctx, s.Store.Markers, mongox.ByID(seedMarker))
		if err != nil || found {
			return eff, store.Unavailable(err)
		}
		now := s.Clock.Now()
		if err := store.Insert(ctx, s.Store.Markers, bson.D{{Key: "_id", Value: seedMarker}, {Key: "done_at", Value: now}}); err != nil {
			return eff, err
		}
		for _, in := range seeds() {
			if err := in.validate(); err != nil {
				return eff, err
			}
			p := Preset{ID: ids.New(), Version: 1, Input: in, CreatedAt: now, UpdatedAt: now}
			if err := s.put(ctx, p); err != nil {
				return eff, err
			}
			eff.Add(s.effect(ctx, "create", "created", p))
		}
		return eff, nil
	})
	if problem.From(err).Code == Type+"_exists" && err != nil {
		return nil // seeded by another replica
	}
	return err
}
