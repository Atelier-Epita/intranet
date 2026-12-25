package api

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/csvimport"
	"github.com/Atelier-Epita/intranet/pkg/csvx"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/item"
)

// itemRow is an item with its location reference: an ID or name path when importing, the name path when
// exporting.
type itemRow struct {
	item.Item
	Place string
}

type itemColumn = csvx.Column[itemRow]

func strCol(name string, field func(*itemRow) *string) itemColumn {
	return itemColumn{Name: name, Get: func(r itemRow) string { return *field(&r) },
		Set: func(r *itemRow, v string) error { *field(r) = v; return nil }}
}

func numCol(name string, field func(*itemRow) **float64) itemColumn {
	return itemColumn{Name: name, Get: func(r itemRow) string { return formatNum(*field(&r)) },
		Set: func(r *itemRow, v string) (err error) { *field(r), err = parseNum(v); return err }}
}

func listCol(name string, field func(*itemRow) *[]string) itemColumn {
	return itemColumn{Name: name, Get: func(r itemRow) string { return strings.Join(*field(&r), "|") },
		Set: func(r *itemRow, v string) error { *field(r) = splitList(v); return nil }}
}

func required(c itemColumn) itemColumn { c.Required = true; return c }

// exportOnly makes imports reject the column.
func exportOnly(c itemColumn) itemColumn { c.Set = nil; return c }

func purchase(r *itemRow) *item.Purchase {
	if r.Purchase == nil {
		r.Purchase = &item.Purchase{}
	}
	return r.Purchase
}

// columns is the documented format of a kind of items: the shared columns, with kind and status, then more.
func columns(kind, status itemColumn, more ...itemColumn) []itemColumn {
	return append([]itemColumn{
		exportOnly(strCol("id", func(r *itemRow) *string { return &r.ID })),
		exportOnly(strCol("short_code", func(r *itemRow) *string { return &r.ShortCode })),
		kind,
		required(strCol("name", func(r *itemRow) *string { return &r.Name })),
		strCol("description", func(r *itemRow) *string { return &r.Description }),
		strCol("category", func(r *itemRow) *string { return &r.Category }),
		strCol("brand", func(r *itemRow) *string { return &r.Brand }),
		strCol("model", func(r *itemRow) *string { return &r.Model }),
		strCol("serial", func(r *itemRow) *string { return &r.Serial }),
		required(strCol("site", func(r *itemRow) *string { return &r.SiteID })),
		strCol("location", func(r *itemRow) *string { return &r.Place }),
		exportOnly(strCol("location_id", func(r *itemRow) *string { return &r.LocationID })),
		status,
		strCol("project_id", func(r *itemRow) *string { return &r.ProjectID }),
		listCol("tags", func(r *itemRow) *[]string { return &r.Tags }),
		strCol("supplier", func(r *itemRow) *string { return &purchase(r).Supplier }),
		numCol("purchase_price", func(r *itemRow) **float64 { return &purchase(r).Price }),
		strCol("purchase_date", func(r *itemRow) *string { return &purchase(r).Date }),
		{Name: "custom_fields", Get: func(r itemRow) string { return csvx.FormatPairs(r.CustomFields) },
			Set: func(r *itemRow, v string) (err error) { r.CustomFields, err = csvx.ParsePairs(v); return err }},
	}, more...)
}

var (
	kindCol   = strCol("kind", func(r *itemRow) *string { return &r.Kind })
	statusCol = strCol("status", func(r *itemRow) *string { return &r.Status })

	// itemColumns describes tools and machines.
	itemColumns = columns(
		itemColumn{Name: "kind", Get: kindCol.Get, Set: func(r *itemRow, v string) error {
			if v != item.KindTool && v != item.KindMachine {
				return errors.New("expected tool or machine")
			}
			return kindCol.Set(r, v)
		}}, statusCol,
		listCol("required_training_type_ids", func(r *itemRow) *[]string { return &r.RequiredTrainingTypeIDs }))
	consumableColumns = columns(exportOnly(kindCol), exportOnly(statusCol),
		required(strCol("unit", func(r *itemRow) *string { return &r.Unit })),
		numCol("quantity", func(r *itemRow) **float64 { return &r.Quantity }),
		numCol("low_stock_threshold", func(r *itemRow) **float64 { return &r.LowStockThreshold }),
		numCol("unit_cost", func(r *itemRow) **float64 { return &r.UnitCost }))
)

// importable returns the columns accepted by imports, so that others are reported as unknown.
func importable[T any](cols []csvx.Column[T]) []csvx.Column[T] {
	return slices.DeleteFunc(slices.Clone(cols), func(c csvx.Column[T]) bool { return c.Set == nil })
}

func (h *Handler) importItems(c *gin.Context) { h.importCSV(c, itemColumns, item.KindTool) }

func (h *Handler) importConsumables(c *gin.Context) {
	h.importCSV(c, consumableColumns, item.KindConsumable)
}

// importCSV validates every row (location, fields, permission) and creates the items when
// the whole file is valid and dry_run is not set.
func (h *Handler) importCSV(c *gin.Context, cols []itemColumn, kind string) {
	rows, errs, ok := csvimport.Read(c, importable(cols))
	if !ok {
		return
	}
	ctx := c.Request.Context()
	locs := map[string]string{}
	prepared := make([]item.Item, 0, len(rows))
	lines := make([]int, 0, len(rows))
	for _, r := range rows {
		in := item.Input{Fields: r.Value.Fields, Status: r.Value.Status, Quantity: r.Value.Quantity}
		in.Kind = cmp.Or(in.Kind, kind)
		var err error
		if in.LocationID, err = h.resolveLocation(ctx, locs, in.SiteID, r.Value.Place); err != nil {
			errs = append(errs, csvx.LineError{Line: r.Line, Column: "location", Message: "not_found"})
			continue
		}
		it, err := h.Items.Prepare(ctx, in)
		if err == nil {
			err = h.Authz.Check(ctx, PermCreate, it.ARN(), it.Parents()...)
		}
		if err != nil {
			errs = append(errs, csvimport.LineErrors(r.Line, err)...)
			continue
		}
		prepared, lines = append(prepared, it), append(lines, r.Line)
	}
	csvimport.Finish(c, len(prepared), errs, func() []csvimport.Line {
		out := make([]csvimport.Line, 0, len(prepared))
		for i, it := range prepared {
			l := csvimport.Line{Line: lines[i]}
			if it, err := h.Items.Insert(ctx, it); err != nil {
				l.Error = problem.From(err).Code
			} else {
				l.ID, l.Code, l.Status = it.ID, it.ShortCode, "created"
			}
			out = append(out, l)
		}
		return out
	})
}

// resolveLocation returns the ID of a location reference of a site, cached per file.
func (h *Handler) resolveLocation(ctx context.Context, cache map[string]string, site, ref string) (string, error) {
	if ref == "" || !arn.ValidSlug(site) {
		return "", nil
	}
	key := site + "\x00" + ref
	if id, ok := cache[key]; ok {
		return id, nil
	}
	l, err := h.Locations.Resolve(ctx, site, ref)
	if err != nil {
		return "", err
	}
	cache[key] = l.ID
	return l.ID, nil
}

func (h *Handler) exportItems(c *gin.Context) {
	h.exportCSV(c, "items.csv", itemColumns, item.KindTool, item.KindMachine)
}

func (h *Handler) exportConsumables(c *gin.Context) {
	h.exportCSV(c, "consumables.csv", consumableColumns, item.KindConsumable)
}

// exportCSV streams the items matching the list filters (restricted to the caller's scope).
func (h *Handler) exportCSV(c *gin.Context, name string, cols []itemColumn, kinds ...string) {
	f, ok := h.itemFilter(c, kinds...)
	if !ok {
		return
	}
	if len(f.Kinds) == 1 && !slices.Contains(kinds, f.Kinds[0]) {
		httpx.Fail(c, problem.Validation(map[string]string{"kind": "oneof"}))
		return
	}
	v, ok := h.sees(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	if err := h.auditExport(ctx, "inventory.item.export", item.ARN(arn.Wildcard, arn.Wildcard).String()); err != nil {
		httpx.Fail(c, err)
		return
	}
	out, err := csvimport.Export(c, name, cols)
	if err != nil {
		return
	}
	paths := map[string]string{}
	err = h.Items.Each(ctx, f, func(it item.Item) error {
		return out.Write(itemRow{Item: v.item(it), Place: h.locationNames(ctx, paths, it.LocationID)})
	})
	if err == nil {
		err = out.Close()
	}
	if err != nil {
		_ = c.Error(fmt.Errorf("export %s: %w", name, err))
	}
}

// locationNames returns the cached name path of a location ("" when unknown).
func (h *Handler) locationNames(ctx context.Context, cache map[string]string, id string) string {
	if id == "" {
		return ""
	}
	if p, ok := cache[id]; ok {
		return p
	}
	l, err := h.Locations.Get(ctx, id)
	p := ""
	if err == nil {
		p, _ = h.Locations.Names(ctx, l)
	}
	cache[id] = strings.TrimSpace(p)
	return cache[id]
}
