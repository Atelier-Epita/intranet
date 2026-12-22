package api

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/csvimport"
	"github.com/Atelier-Epita/intranet/pkg/csvx"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/location"
)

// locationRow is a location with its name path from the site root ("Salle A/Armoire 1").
type locationRow struct {
	location.Location
	Names string
}

func locCol(name string, field func(*locationRow) *string) csvx.Column[locationRow] {
	return csvx.Column[locationRow]{Name: name, Get: func(r locationRow) string { return *field(&r) },
		Set: func(r *locationRow, v string) error { *field(r) = v; return nil }}
}

// locationColumns is the documented locations format.
var locationColumns = func() []csvx.Column[locationRow] {
	cols := []csvx.Column[locationRow]{
		locCol("id", func(r *locationRow) *string { return &r.ID }),
		locCol("site", func(r *locationRow) *string { return &r.SiteID }),
		locCol("path", func(r *locationRow) *string { return &r.Names }),
		locCol("type", func(r *locationRow) *string { return &r.Type }),
		locCol("description", func(r *locationRow) *string { return &r.Description }),
		locCol("parent_id", func(r *locationRow) *string { return &r.ParentID }),
		locCol("short_code", func(r *locationRow) *string { return &r.ShortCode }),
	}
	cols[0].Set, cols[5].Set, cols[6].Set = nil, nil, nil // set by the server
	cols[1].Required, cols[2].Required, cols[3].Required = true, true, true
	return cols
}()

// pathKey folds a name path for comparisons ("Salle A / Étagère" → "salle a/etagere").
func pathKey(site string, names []string) string {
	keys := make([]string, len(names))
	for i, n := range names {
		keys[i] = location.NameKey(n)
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
	names := splitPath(r.Names)
	in := location.Input{SiteID: r.SiteID, Type: r.Type, Name: names[len(names)-1]}
	if err := in.Validate(); err != nil {
		return "", err
	}
	if _, ok := p.allowed[r.SiteID]; !ok {
		p.allowed[r.SiteID] = p.h.Authz.Check(ctx, PermLocationCreate, location.ARN(r.SiteID, arn.Wildcard), arn.Site(r.SiteID))
	}
	if err := p.allowed[r.SiteID]; err != nil {
		return "", err
	}
	if _, ok := p.types[r.SiteID]; !ok {
		ts, err := p.h.Locations.Types(ctx, r.SiteID)
		if err != nil {
			return "", err
		}
		for _, t := range ts {
			p.types[r.SiteID] = append(p.types[r.SiteID], t.Key)
		}
	}
	if !slices.Contains(p.types[r.SiteID], r.Type) {
		return "", problem.Validation(map[string]string{"type": "unknown"})
	}
	if p.exists(ctx, r.SiteID, names) {
		return "exists", nil
	}
	if len(names) > 1 && !p.exists(ctx, r.SiteID, names[:len(names)-1]) {
		return "", problem.Validation(map[string]string{"path": "parent_not_found"})
	}
	p.known[pathKey(r.SiteID, names)] = true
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
	rows, errs, ok := csvimport.Read(c, importable(locationColumns))
	if !ok {
		return
	}
	ctx := c.Request.Context()
	plan := &locationPlan{h: h, types: map[string][]string{}, allowed: map[string]error{}, known: map[string]bool{}}
	statuses := make([]string, len(rows))
	for i, r := range rows {
		st, err := plan.check(ctx, r.Value)
		if err != nil {
			errs = append(errs, csvimport.LineErrors(r.Line, err)...)
		}
		statuses[i] = st
	}
	csvimport.Finish(c, len(rows), errs, func() []csvimport.Line {
		out := make([]csvimport.Line, 0, len(rows))
		for i, r := range rows {
			l := csvimport.Line{Line: r.Line, Status: statuses[i]}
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
	names := splitPath(r.Names)
	parent := ""
	if len(names) > 1 {
		p, err := h.Locations.Resolve(ctx, r.SiteID, strings.Join(names[:len(names)-1], "/"))
		if err != nil {
			return "", err
		}
		parent = p.ID
	}
	l, err := h.Locations.Create(ctx, location.Input{SiteID: r.SiteID, ParentID: parent, Type: r.Type,
		Name: names[len(names)-1], Description: r.Description})
	return l.ID, err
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
	out, err := csvimport.Export(c, "locations.csv", locationColumns)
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
		return out.Write(locationRow{Location: l, Names: n})
	})
	if err == nil {
		err = out.Close()
	}
	if err != nil {
		_ = c.Error(fmt.Errorf("export locations: %w", err))
	}
}
