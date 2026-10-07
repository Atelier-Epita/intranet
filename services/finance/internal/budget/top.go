package budget

import (
	"context"
	"sort"

	"github.com/Atelier-Epita/intranet/services/finance/internal/ledger"
)

// maxTopScan bounds the budgets considered by Top.
const maxTopScan = 200

// CurrentYear returns the fiscal year containing today.
func (s *Service) CurrentYear(ctx context.Context) int {
	month := 1
	if s.StartMonth != nil {
		month = s.StartMonth(ctx)
	}
	return ledger.FiscalYear(s.now(), month)
}

// ratio returns the consumed share of b in basis points (budgets without amount but with
// commitments count as fully consumed and beyond).
func ratio(b Budget) int64 {
	committed := int64(0)
	if b.Consumption != nil {
		committed = b.Consumption.CommittedCents
	}
	switch {
	case b.AmountCents > 0:
		return committed * 10_000 / b.AmountCents
	case committed > 0:
		return 1 << 40
	}
	return 0
}

// Top returns the n most consumed budgets matching f (consumption relative to the amount), with
// their consumption; at most 200 budgets are considered.
func (s *Service) Top(ctx context.Context, f Filter, n int) ([]Budget, error) {
	all, err := s.List(ctx, f, "", maxTopScan)
	if err != nil {
		return nil, err
	}
	sort.SliceStable(all, func(i, j int) bool { return ratio(all[i]) > ratio(all[j]) })
	return all[:min(n, len(all))], nil
}
