package order

import (
	"context"
	"fmt"
	"slices"
)

// shapes describes what each line sells: its product, the products of its options and its
// personalisation. An amendment checks again the lines whose shape changed.
func (o Order) shapes() map[string]string {
	options := map[string][]string{}
	for _, l := range o.Lines {
		if l.Option() {
			options[l.ParentLineID] = append(options[l.ParentLineID], l.ProductID)
		}
	}
	out := make(map[string]string, len(o.Lines))
	for _, l := range o.Lines {
		values := map[string][]string{}
		for _, p := range l.Personalization {
			values[p.Key] = []string{p.Text}
			for _, f := range p.Files {
				values[p.Key] = append(values[p.Key], f.ID)
			}
		}
		slices.Sort(options[l.ID])
		out[l.ID] = fmt.Sprintf("%s %q %q", l.ProductID, options[l.ID], values)
	}
	return out
}

// checkComplete adds to f the required options and personalisations missing on the lines of o. The
// lines unchanged since prev are left alone: a requirement added later does not block them.
func (s *Service) checkComplete(ctx context.Context, o, prev Order, f map[string]string) error {
	products, err := s.products(ctx, o)
	if err != nil {
		return err
	}
	tree, err := s.Catalog.Tree(ctx)
	if err != nil {
		return err
	}
	categories, depth := map[string][]string{}, map[string]int{}
	for _, l := range o.Lines {
		if l.Option() {
			categories[l.ParentLineID] = append(categories[l.ParentLineID], l.CategoryID)
			depth[l.ID] = depth[l.ParentLineID] + 1
		}
	}
	keys, before := o.inputKeys(), prev.shapes()
	for id, shape := range o.shapes() {
		if before[id] == shape {
			delete(keys, id)
		}
	}
	for _, l := range o.Lines {
		p, known := products[l.ProductID]
		key, check := keys[l.ID]
		if !known || !check {
			continue
		}
		conf := tree.Configure(p)
		// Neither a bundle sold as an option nor the last level can have options.
		closed := depth[l.ID] >= MaxOptionDepth || l.Option() && p.IsBundle()
		for _, g := range conf.OptionGroups {
			if g.Required && !closed && tree.Count(g.CategoryID, categories[l.ID]) == 0 {
				f[key+".options"] = "required"
			}
		}
		for _, d := range conf.Fields {
			if d.Required && !slices.ContainsFunc(l.Personalization, func(p Personalization) bool { return p.Key == d.Key }) {
				f[key+".personalization."+d.Key] = "required"
			}
		}
	}
	return nil
}
