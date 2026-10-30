// Package seed creates the default organization, sites and roles (idempotent, French data).
package seed

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/catalog"
	"github.com/Atelier-Epita/intranet/services/authz/internal/model"
	"github.com/Atelier-Epita/intranet/services/authz/internal/roles"
	"github.com/Atelier-Epita/intranet/services/authz/internal/store"
)

// DevAdminID is the fixed user ID of the development "admin" login.
const DevAdminID = "00000000-0000-4000-8000-000000000001"

// AdminRole is the seeded role granted to the development admin.
const AdminRole = "Bureau"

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
	treasuryOnly := map[string]bool{"finance.account.manage": true, "finance.export.run": true}
	return []roles.Input{
		{Name: "Bureau", Description: "Membres du bureau : administration de l'association.", KeycloakRole: "intranet-admin",
			Grants: everywhere(matching(func(p catalog.Permission) bool { return !treasuryOnly[p.Name] })...)},
		{Name: "Trésorier", Description: "Gestion de la trésorerie et de la comptabilité.", KeycloakRole: "intranet-treasurer",
			Grants: everywhere(append(matching(func(p catalog.Permission) bool { return p.Service() == "finance" }),
				"members.member.read", "projects.project.read")...)},
		{Name: "Coordinateur", Description: "Coordination des événements, des projets et des membres.",
			Grants: everywhere("events.event.read", "events.event.read_private", "events.event.create", "events.event.update",
				"events.event.delete", "events.event.manage_all", "events.calendar.manage", "projects.project.read",
				"projects.project.update", "projects.project.read_all", "members.member.read", "inventory.item.read",
				"borrowing.sheet.read", "notifications.broadcast.send")},
		{Name: "Lab Manager", Description: "Gestion de l'inventaire, des machines, des emprunts et des formations.",
			Grants: everywhere(append(matching(func(p catalog.Permission) bool {
				return p.Service() == "inventory" || p.Service() == "devices" || p.Service() == "borrowing" && !p.Sensitive
			}), "members.member.read", "members.training.validate")...)},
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
// user gets the Bureau role.
func Run(ctx context.Context, st *store.Store, rs *roles.Service, dev bool) error {
	if _, found, err := st.Organization(ctx); err != nil {
		return err
	} else if !found {
		rec := audit.New(ctx, model.Service, "settings.organization.update", model.OrganizationARN.String(), audit.Success)
		if err := st.PutOrganization(ctx, Organization, rec); err != nil {
			return err
		}
	}
	for _, s := range Sites {
		if _, found, err := st.Site(ctx, s.ID); err != nil {
			return err
		} else if !found {
			rec := audit.New(ctx, model.Service, "settings.site.manage", model.SiteARN(s.ID).String(), audit.Success)
			if err := st.PutSite(ctx, s, rec); err != nil {
				return err
			}
		}
	}
	for _, in := range Roles() {
        existing, found, err := st.RoleByName(ctx, in.Name, "")
        if err != nil {
            return err
        }
        if !found {
            if _, err := rs.Create(ctx, in, true); err != nil {
                return fmt.Errorf("seed role %s: %w", in.Name, err)
            }
            continue
        }
        // Upgrade the existing seeded Bureau role without resetting customised grants.
        if in.Name == AdminRole && existing.System {
            perm := "members.blame.manage"
            has := slices.ContainsFunc(existing.Grants, func(g model.Grant) bool { return g.Permission == perm })
            if !has {
                p, _ := catalog.Get(perm)
                resource := fmt.Sprintf("atl:%s:*:%s/*", p.Service(), strings.TrimPrefix(p.ResourceType(), p.Service()+"_"))
                grants := append(append([]model.Grant{}, existing.Grants...), model.Grant{Permission: perm, Resource: resource})
                if _, err := rs.ReplaceGrants(ctx, existing.ID, grants); err != nil {
                    return fmt.Errorf("upgrade Bureau grants: %w", err)
                }
            }
        }
    }
	if !dev {
		return nil
	}
	admin, found, err := st.RoleByName(ctx, AdminRole, "")
	if err != nil || !found {
		return err
	}
	_, err = rs.Assign(ctx, admin.ID, []roles.Subject{{Kind: model.SubjectUser, ID: DevAdminID}}, model.SourceManual)
	return err
}
