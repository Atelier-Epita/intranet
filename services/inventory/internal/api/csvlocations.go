package api

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/csvx"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/location"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/text"
)

// locationRow is an imported location: Path is the name path from the site root ("Salle A/Armoire 1").
type locationRow struct {
	Site        string
	Path        string
	Type        string
	Description string
}

func setLoc(fn func(*locationRow) *string) func(*locationRow, string) error {
	return func(r *locationRow, v string) error { *fn(r) = v; return nil }
}

// locationImport is the documented locations import format.
var locationImport = []csvx.Column[locationRow]{
	{Name: "site", Required: true, Set: setLoc(func(r *locationRow) *string { return &r.Site })},
	{Name: "path", Required: true, Set: setLoc(func(r *locationRow) *string { return &r.Path })},
	{Name: "type", Required: true, Set: setLoc(func(r *locationRow) *string { return &r.Type })},
	{Name: "description", Set: setLoc(func(r *locationRow) *string { return &r.Description })},
}

// pathKey folds a name path for comparisons ("Salle A / Étagère" → "salle a/etagere").
func pathKey(site string, names []string) string {
	keys := make([]string, len(names))
	for i, n := range names {
		keys[i] = strings.Join(text.Tokens(n), " ")
	}
	return site + ":" + strings.Join(keys, "/")
}

func splitPath(p string) []string {
	parts := strings.Split(p, "/")
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}
	return parts
}

// locationPlan validates a locations import: parents must exist or be created by an earlier line.
type locationPlan struct {
	h       *Handler
	types   map[string][]string
	allowed map[string]error
	known   map[string]bool // path keys existing or planned
}

func (p *locationPlan) check(ctx context.Context, r locationRow) (status string, err error) {
	names := splitPath(r.Path)
	in := location.Input{SiteID: r.Site, Type: r.Type, Name: names[len(names)-1]}
	if err := in.Validate(); err != nil {
		return "", err
	}
	if _, ok := p.allowed[r.Site]; !ok {
		p.allowed[r.Site] = p.h.Authz.Check(ctx, PermLocationCreate, location.ARN(r.Site, arn.Wildcard), siteParent(r.Site))
	}
	if err := p.allowed[r.Site]; err != nil {
		return "", err
	}
	if _, ok := p.types[r.Site]; !ok {
		ts, err := p.h.Locations.Types(ctx, r.Site)
		if err != nil {
			return "", err
		}
		for _, t := range ts {
			p.types[r.Site] = append(p.types[r.Site], t.Key)
		}
	}
	if !slices.Contains(p.types[r.Site], r.Type) {
		return "", problem.Validation(map[string]string{"type": "unknown"})
	}
	if p.exists(ctx, r.Site, names) {
		return "exists", nil
	}
	if len(names) > 1 && !p.exists(ctx, r.Site, names[:len(names)-1]) {
		return "", problem.Validation(map[string]string{"path": "parent_not_found"})
	}
	p.known[pathKey(r.Site, names)] = true
	return "created", nil
}

func (p *locationPlan) exists(ctx context.Context, site string, names []string) bool {
	key := pathKey(site, names)
	if !p.known[key] {
		_, err := p.h.Locations.Resolve(ctx, site, strings.Join(names, "/"))
		p.known[key] = err == nil
	}
	return p.known[key]
}

// importLocations creates the missing nodes of the file, parents first (lines are processed in order).
func (h *Handler) importLocations(c *gin.Context) {
	rows, errs, ok := readUpload(c, locationImport)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	plan := &locationPlan{h: h, types: map[string][]string{}, allowed: map[string]error{}, known: map[string]bool{}}
	statuses := make([]string, len(rows))
	for i, r := range rows {
		st, err := plan.check(ctx, r.Value)
		if err != nil {
			errs = append(errs, lineErrors(r.Line, err)...)
		}
		statuses[i] = st
	}
	finishImport(c, len(rows), errs, func() []importLine {
		out := make([]importLine, 0, len(rows))
		for i, r := range rows {
			l := importLine{Line: r.Line, Status: statuses[i]}
			if statuses[i] == "created" {
				if id, err := h.createPath(ctx, r.Value); err != nil {
					l.Status, l.Error = "", problem.From(err).Code
				} else {
					l.ID = id
				}
			}
			out = append(out, l)
		}
		return out
	})
}

func (h *Handler) createPath(ctx context.Context, r locationRow) (string, error) {
	names := splitPath(r.Path)
	parent := ""
	if len(names) > 1 {
		p, err := h.Locations.Resolve(ctx, r.Site, strings.Join(names[:len(names)-1], "/"))
		if err != nil {
			return "", err
		}
		parent = p.ID
	}
	l, err := h.Locations.Create(ctx, location.Input{SiteID: r.Site, ParentID: parent, Type: r.Type,
		Name: names[len(names)-1], Description: r.Description})
	return l.ID, err
}

// locationOut is an exported location with its name path.
type locationOut struct {
	location.Location
	Names string
}

var locationExport = []csvx.Column[locationOut]{
	{Name: "id", Get: func(l locationOut) string { return l.ID }},
	{Name: "site", Get: func(l locationOut) string { return l.SiteID }},
	{Name: "path", Get: func(l locationOut) string { return l.Names }},
	{Name: "type", Get: func(l locationOut) string { return l.Type }},
	{Name: "description", Get: func(l locationOut) string { return l.Description }},
	{Name: "parent_id", Get: func(l locationOut) string { return l.ParentID }},
}

// exportLocations streams the visible locations, parents first (re-importable as is).
func (h *Handler) exportLocations(c *gin.Context) {
	f, ok := h.locationFilter(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	if err := h.auditExport(ctx, "inventory.location.export", location.ARN(arn.Wildcard, arn.Wildcard).String()); err != nil {
		httpx.Fail(c, err)
		return
	}
	out, err := startCSV(c, "locations.csv", locationExport)
	if err != nil {
		return
	}
	names := map[string]string{}
	err = h.Locations.Each(ctx, f, func(l location.Location) error {
		n := l.Name
		if p, ok := names[l.ParentID]; ok {
			n = p + "/" + l.Name
		} else if l.ParentID != "" {
			if p, err := h.Locations.Get(ctx, l.ParentID); err == nil {
				pn, _ := h.Locations.Names(ctx, p)
				n = pn + "/" + l.Name
			}
		}
		names[l.ID] = n
		return out.write(locationOut{Location: l, Names: n})
	})
	if err == nil {
		err = out.close()
	}
	if err != nil {
		_ = c.Error(fmt.Errorf("export locations: %w", err))
	}
}
