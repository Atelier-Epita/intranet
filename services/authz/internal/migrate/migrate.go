// Package migrate rewrites the stored grants of permissions that were renamed in the catalogue.
package migrate

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/catalog"
	"github.com/Atelier-Epita/intranet/services/authz/internal/apikeys"
	"github.com/Atelier-Epita/intranet/services/authz/internal/model"
	"github.com/Atelier-Epita/intranet/services/authz/internal/roles"
	"github.com/Atelier-Epita/intranet/services/authz/internal/schema"
)

const (
	oldPrefix = "sales.item."
	newPrefix = "projects.item."
)

// renamed are the permissions of the production items, which moved from sales to projects.
var renamed = []string{
	oldPrefix + "read", oldPrefix + "update", oldPrefix + "update_task", oldPrefix + "report_failure", oldPrefix + "print",
}

// Run moves the grants on production items from sales to projects in every role and API key, and returns
// how many changed. It only looks for what is left to do, so it runs at every start: several replicas,
// or a start after a crash, complete each other.
func Run(ctx context.Context, rs *roles.Service, ks *apikeys.Service) (int, error) {
	n, err := rs.RewriteGrants(ctx, renamed, Grants)
	if err != nil {
		return n, fmt.Errorf("migrate roles: %w", err)
	}
	m, err := ks.RewriteGrants(ctx, renamed, Grants)
	if err != nil {
		return n + m, fmt.Errorf("migrate API keys: %w", err)
	}
	return n + m, nil
}

// Grants returns grants with the renamed permissions, without duplicates, and whether one changed.
func Grants(grants []model.Grant) ([]model.Grant, bool) {
	out, changed := make([]model.Grant, 0, len(grants)), false
	for _, g := range grants {
		next, ok := rename(g)
		changed = changed || ok
		if !ok || !slices.Contains(out, next) && !slices.Contains(grants, next) {
			out = append(out, next)
		}
	}
	return out, changed
}

// rename returns the new form of g. A grant that would not apply to exactly the same node is left as it
// is, without effect.
func rename(g model.Grant) (model.Grant, bool) {
	if !slices.Contains(renamed, g.Permission) {
		return g, false
	}
	p, ok := catalog.Get(newPrefix + strings.TrimPrefix(g.Permission, oldPrefix))
	if !ok {
		return g, false
	}
	before, err := schema.Resolve(catalog.Permission{Name: g.Permission, Scope: p.Scope}, g.Resource)
	if err != nil {
		return g, false
	}
	next := model.Grant{Permission: p.Name, Resource: g.Resource}
	if a, err := arn.Parse(g.Resource); err == nil && a.Service == "sales" {
		next.Resource = arn.New(p.Service(), a.Site, "item", a.Leaf().ID).String()
	}
	if after, err := schema.Resolve(p, next.Resource); err != nil || after != before {
		return g, false
	}
	return next, true
}
