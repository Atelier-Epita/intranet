package item

import (
	"context"
	"maps"
	"reflect"
	"slices"
	"strings"

	"github.com/Atelier-Epita/intranet/pkg/eventstore"
	"github.com/Atelier-Epita/intranet/pkg/problem"
)

// changes tracks the fields modified by a patch.
type changes []string

func setStr(c *changes, field string, in *string, cur *string) {
	if in != nil && strings.TrimSpace(*in) != *cur {
		*c, *cur = append(*c, field), strings.TrimSpace(*in)
	}
}

func setList(c *changes, field string, in *[]string, cur *[]string) {
	if in != nil && !slices.Equal(*in, *cur) {
		*c, *cur = append(*c, field), nonNil(*in)
	}
}

func setNum(c *changes, field string, in *float64, cur **float64) {
	if in != nil && (*cur == nil || **cur != *in) {
		v := *in
		*c, *cur = append(*c, field), &v
	}
}

// apply copies the patch onto it and returns the changed field names.
func (p Patch) apply(it *Item) changes {
	var c changes
	setStr(&c, "name", p.Name, &it.Name)
	setStr(&c, "description", p.Description, &it.Description)
	setStr(&c, "category", p.Category, &it.Category)
	setStr(&c, "brand", p.Brand, &it.Brand)
	setStr(&c, "model", p.Model, &it.Model)
	setStr(&c, "serial", p.Serial, &it.Serial)
	setStr(&c, "project_id", p.ProjectID, &it.ProjectID)
	setList(&c, "required_training_type_ids", p.RequiredTrainingTypeIDs, &it.RequiredTrainingTypeIDs)
	setList(&c, "photos", p.Photos, &it.Photos)
	if p.Tags != nil {
		tags := normTags(*p.Tags)
		setList(&c, "tags", &tags, &it.Tags)
	}
	if p.Purchase != nil && !reflect.DeepEqual(p.Purchase, it.Purchase) {
		c, it.Purchase = append(c, "purchase"), p.Purchase
	}
	if p.CustomFields != nil && !maps.Equal(*p.CustomFields, it.CustomFields) {
		c, it.CustomFields = append(c, "custom_fields"), *p.CustomFields
	}
	setNum(&c, "low_stock_threshold", p.LowStockThreshold, &it.LowStockThreshold)
	if p.ClearLowStockThreshold && it.LowStockThreshold != nil {
		c, it.LowStockThreshold = append(c, "low_stock_threshold"), nil
	}
	setNum(&c, "unit_cost", p.UnitCost, &it.UnitCost)
	return c
}

// Update applies a descriptive patch.
func (s *Service) Update(ctx context.Context, id string, p Patch) (Item, error) {
	if err := p.Validate(); err != nil {
		return Item{}, err
	}
	it, err := s.loadLive(ctx, id)
	if err != nil {
		return it, err
	}
	if p.Version != nil && *p.Version != it.Version {
		return it, errVersion
	}
	if !it.IsConsumable() && (p.LowStockThreshold != nil || p.UnitCost != nil) {
		return it, problem.Validation(map[string]string{"low_stock_threshold": "consumable_only"})
	}
	expected := it.Version
	c := p.apply(&it)
	if len(c) == 0 {
		return it, nil
	}
	if it.IsConsumable() {
		it.LowStock = it.LowStockThreshold != nil && *it.Quantity <= *it.LowStockThreshold
	}
	err = s.save(ctx, &it, expected, "update", eventstore.Change{Type: EventUpdated, Data: UpdatedData{Changed: c, Fields: it.Fields}})
	return it, err
}

// ChangeStatus sets the status of an item. Borrowing custody is driven by borrowing events only.
func (s *Service) ChangeStatus(ctx context.Context, id, status, reason string) (Item, error) {
	if !slices.Contains(Statuses, status) || status == StatusBorrowed {
		return Item{}, problem.Validation(map[string]string{"status": "oneof"})
	}
	if len([]rune(reason)) > 500 {
		return Item{}, problem.Validation(map[string]string{"reason": "max"})
	}
	it, err := s.loadLive(ctx, id)
	if err != nil || it.Status == status {
		return it, err
	}
	expected, from := it.Version, it.Status
	it.Status, it.Custody = status, nil
	err = s.save(ctx, &it, expected, "status_change",
		eventstore.Change{Type: EventStatusChanged, Data: StatusChangedData{From: from, To: status, Reason: reason}})
	return it, err
}

// Move attaches an item to another location (and possibly another site); "" detaches it.
func (s *Service) Move(ctx context.Context, id, site, locationID string) (Item, error) {
	it, err := s.loadLive(ctx, id)
	if err != nil {
		return it, err
	}
	if site == "" {
		site = it.SiteID
	}
	if !ValidSite(site) {
		return it, problem.Validation(map[string]string{"site_id": "site"})
	}
	loc, err := s.location(ctx, site, locationID)
	if err != nil {
		return it, err
	}
	if site == it.SiteID && locationID == it.LocationID {
		return it, nil
	}
	expected := it.Version
	data := MovedData{FromSite: it.SiteID, FromLocation: it.LocationID, ToSite: site, ToLocation: locationID}
	it.SiteID, it.LocationID, it.LocationPath = site, locationID, loc.Path
	err = s.save(ctx, &it, expected, "move", eventstore.Change{Type: EventMoved, Data: data})
	return it, err
}
