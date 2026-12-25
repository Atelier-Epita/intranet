// Package seed creates the default organization, sites and roles (idempotent, French data).
package seed

import (
	"context"
	"fmt"
	"strings"

	"github.com/Atelier-Epita/intranet/pkg/catalog"
	"github.com/Atelier-Epita/intranet/services/authz/internal/model"
	"github.com/Atelier-Epita/intranet/services/authz/internal/roles"
	"github.com/Atelier-Epita/intranet/services/authz/internal/store"
)

// DevAdminID is the fixed user ID of the development "admin" login.
const DevAdminID = "00000000-0000-4000-8000-000000000001"

// AdminRole is the seeded role of the board, granted to the development admin.
const AdminRole = "Bureau"

// SuperAdminRole is the seeded role holding every permission, the only one able to give any role. Its first
// member is appointed in Keycloak. The development admin has it too.
const SuperAdminRole = "Super-administrateur"

// Organization is the default organization settings.
var Organization = model.Organization{
	AssociationName:     "L'Atelier",
	LegalName:           "L'Atelier EPITA",
	Address:             "14-16 rue Voltaire, 94270 Le Kremlin-Bicêtre",
	PublicationDirector: "Président(e) de l'association",
	HostName:            "L'Atelier (hébergement auto-géré)",
	HostAddress:         "14-16 rue Voltaire, 94270 Le Kremlin-Bicêtre",
	ContactEmail:        "contact@lemaker.fr",
}

// Sites are the default sites.
var Sites = []model.Site{
	{ID: "paris", Name: "Paris (Kremlin-Bicêtre)", Address: "14-16 rue Voltaire, 94270 Le Kremlin-Bicêtre"},
	{ID: "strasbourg", Name: "Strasbourg", Address: "Campus EPITA Strasbourg, 67000 Strasbourg"},
}

// everywhere grants each permission on the whole organization.
func everywhere(perms ...string) []model.Grant {
	out := make([]model.Grant, 0, len(perms))
	for _, name := range perms {
		p, ok := catalog.Get(name)
		if !ok {
			panic("seed: unknown permission " + name)
		}
		res := strings.TrimPrefix(p.ResourceType(), p.Service()+"_")
		out = append(out, model.Grant{Permission: name, Resource: fmt.Sprintf("atl:%s:*:%s/*", p.Service(), res)})
	}
	return out
}

// matching returns the catalogue permissions accepted by keep.
func matching(keep func(catalog.Permission) bool) []string {
	var out []string
	for _, p := range catalog.All() {
		if keep(p) {
			out = append(out, p.Name)
		}
	}
	return out
}

// Roles returns the seeded roles.
func Roles() []roles.Input {
	treasuryOnly := map[string]bool{"finance.account.manage": true, "finance.export.run": true, "finance.journal.close": true}
	return []roles.Input{
		{Name: SuperAdminRole, Description: "Toutes les permissions, présentes et futures. Peut attribuer tous les rôles.",
			KeycloakRole: "intranet-superadmin", Grants: []model.Grant{{Permission: catalog.Wildcard, Resource: "atl:*:*:*/*"}}},
		{Name: "Bureau", Description: "Membres du bureau : administration de l'association.", KeycloakRole: "intranet-admin",
			Grants: everywhere(matching(func(p catalog.Permission) bool { return !treasuryOnly[p.Name] })...)},
		{Name: "Trésorier", Description: "Gestion de la trésorerie et de la comptabilité.", KeycloakRole: "intranet-treasurer",
			Grants: everywhere(append(matching(func(p catalog.Permission) bool {
				return p.Service() == "finance" || p.Service() == "sales" || p.ResourceType() == "projects_item"
			}),
				"members.member.read", "projects.project.read", "inventory.item.read", "inventory.item.read_cost", "inventory.stock.reserve")...)},
		{Name: "Coordinateur", Description: "Coordination des événements, des projets et des membres.",
			Grants: everywhere("events.event.read", "events.event.read_private", "events.event.create", "events.event.update",
				"events.event.delete", "events.event.manage_all", "events.calendar.manage", "projects.project.read",
				"projects.project.update", "projects.project.read_all", "members.member.read", "inventory.item.read",
				"borrowing.sheet.read", "notifications.broadcast.send", "sales.product.read", "sales.asset.read",
				"sales.order.read", "sales.promotion.read", "projects.item.read")},
		{Name: "Lab Manager", Description: "Gestion de l'inventaire, des machines, des emprunts et des formations.",
			Grants: everywhere(append(matching(func(p catalog.Permission) bool {
				return p.Service() == "inventory" || p.Service() == "devices" ||
					p.Service() == "borrowing" && !p.Sensitive && p.Name != "borrowing.identity.read" // ID documents
			}), "members.member.read", "members.training.validate", "sales.product.read", "sales.asset.read", "projects.item.read",
				"projects.item.update_task", "projects.item.print", "projects.item.report_failure")...)},
		{Name: "Membre", Description: "Droits de base de tout membre de l'association.",
			Grants: everywhere("events.event.read", "events.event.read_private", "events.event.create", "projects.project.read",
				"projects.project.create", "borrowing.sheet.create", "inventory.item.read", "inventory.location.read",
				"inventory.issue.report", "inventory.issue.handle", "finance.expense.submit", "finance.purchase.request", "members.member.read",
				"devices.device.read", "devices.job.submit")},
		{Name: "Invité", Description: "Accès minimal en lecture.",
			Grants: everywhere("events.event.read", "inventory.item.read", "inventory.location.read")},
	}
}

// Run seeds missing data; existing data is never overwritten. In development the dev admin
// user gets the Bureau and super administrator roles.
func Run(ctx context.Context, st *store.Store, rs *roles.Service, dev bool) error {
	if _, found, err := st.Organization(ctx); err != nil {
		return err
	} else if !found {
		if err := st.PutOrganization(ctx, Organization); err != nil {
			return err
		}
	}
	for _, s := range Sites {
		if _, found, err := st.Site(ctx, s.ID); err != nil {
			return err
		} else if !found {
			if err := st.PutSite(ctx, s); err != nil {
				return err
			}
		}
	}
	for _, in := range Roles() {
		if _, found, err := st.RoleByName(ctx, in.Name, ""); err != nil {
			return err
		} else if !found {
			if _, err := rs.Create(ctx, in, true); err != nil {
				return fmt.Errorf("seed role %s: %w", in.Name, err)
			}
		}
	}
	if !dev {
		return nil
	}
	for _, name := range []string{AdminRole, SuperAdminRole} {
		r, found, err := st.RoleByName(ctx, name, "")
		if err != nil {
			return err
		}
		if !found {
			continue
		}
		if _, err := rs.Assign(ctx, r.ID, []roles.Subject{{Kind: model.SubjectUser, ID: DevAdminID}}, model.SourceManual); err != nil {
			return err
		}
	}
	return nil
}
