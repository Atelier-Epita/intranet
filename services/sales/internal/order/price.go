package order

import (
	"context"
	"slices"
	"strconv"

	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/sales/internal/promotion"
)

// resolvePromotions returns the promotions applied by in. Promotions already applied keep their
// snapshot; new ones must be usable today. lineIDs maps the paths of the input lines to line IDs.
func (s *Service) resolvePromotions(ctx context.Context, prev []promotion.Applied, in []PromotionInput, lineIDs map[string]string,
	f map[string]string) ([]promotion.Applied, error) {
	out := []promotion.Applied{}
	for i, pi := range in {
		key := "promotions[" + strconv.Itoa(i) + "]"
		var p promotion.Promotion
		var err error
		if pi.PromotionID != "" {
			p, err = s.Promotions.Load(ctx, pi.PromotionID, true)
		} else {
			p, err = s.Promotions.ByCode(ctx, pi.Code)
		}
		switch {
		case problem.From(err).Status == 404:
			f[key] = "not_found"
			continue
		case err != nil:
			return nil, err
		}
		var lines []string
		for _, n := range pi.Lines {
			if id, ok := lineIDs[strconv.Itoa(n)]; ok {
				lines = append(lines, id)
			}
		}
		for _, path := range pi.OptionLines {
			id, ok := lineIDs[path]
			if !ok {
				f[key+".option_lines"] = "invalid"
				continue
			}
			lines = append(lines, id)
		}
		k := slices.IndexFunc(prev, func(a promotion.Applied) bool { return a.PromotionID == p.ID })
		if k >= 0 {
			a := prev[k]
			if a.Scope == promotion.ScopeLine {
				a.LineIDs = lines
			}
			out = append(out, a)
			continue
		}
		if reason := p.Usable(s.Today()); reason != "" {
			f[key] = reason
			continue
		}
		out = append(out, promotion.Snapshot(p, lines))
	}
	return out, nil
}
