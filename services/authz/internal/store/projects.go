package store

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/eventstore"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/services/authz/internal/model"
)

// ProjectIssuer is the service principal creating the default roles of every project.
const ProjectIssuer = "projects"

// ProjectSite returns the real site of a project, "" when unknown.
//
// The projects service creates the default roles of a project before anyone can hold one, with grants
// naming its site. The event log keeps who created a role, so these events are trusted, unlike the roles:
// project managers create and edit them. Deleting or editing the default roles changes nothing here.
func (s *Store) ProjectSite(ctx context.Context, projectID string) (string, error) {
	if site, _ := s.projectSites.Load(projectID); site != nil && site != "" {
		return site.(string), nil
	}
	// Deleted roles included. The primary knows the roles of a project just created.
	roles, err := mongox.Find[struct {
		ID string `bson:"_id"`
	}](ctx, mongox.Primary(s.Roles), bson.D{{Key: "scope", Value: model.ScopeProject}, {Key: "project_id", Value: projectID}},
		options.Find().SetProjection(bson.D{{Key: "_id", Value: 1}}))
	if err != nil || len(roles) == 0 {
		return "", err
	}
	ids := make([]string, len(roles))
	for i, r := range roles {
		ids[i] = r.ID
	}
	ev, found, err := mongox.Get[eventstore.Event](ctx, mongox.Primary(s.DB.Collection(eventstore.Collection)), bson.D{
		{Key: "aggregate_id", Value: bson.D{{Key: "$in", Value: ids}}}, {Key: "type", Value: "authz.role.created"},
		{Key: "meta.actor_kind", Value: principal.KindService}, {Key: "meta.actor_id", Value: ProjectIssuer},
	})
	if err != nil {
		return "", err
	}
	if !found {
		// Its roles only cover the project itself: say it once, an operator has to create the default roles again.
		if _, told := s.projectSites.LoadOrStore(projectID, ""); !told {
			s.Log.WarnContext(ctx, "project roles without a trusted site, their other rights are refused", "project", projectID)
		}
		return "", nil
	}
	var d struct {
		Grants []model.Grant `bson:"grants"`
	}
	if err := ev.Decode(&d); err != nil || len(d.Grants) == 0 {
		return "", err
	}
	a, err := arn.Parse(d.Grants[0].Resource)
	if err != nil || a.Site == arn.Wildcard {
		return "", err
	}
	s.projectSites.Store(projectID, a.Site)
	return a.Site, nil
}
