package budget

import (
	"cmp"
	"context"
	"slices"
	"time"

	"github.com/Atelier-Epita/intranet/services/finance/internal/ledger"
)

// maxTopScan bounds the budgets considered by Top.
const maxTopScan = 200

// CurrentYear returns the fiscal year containing today.
func (s *Service) CurrentYear(ctx context.Context) int { return s.YearOf(ctx, s.Clock.Now()) }

// YearOf returns the fiscal year of a date.
func (s *Service) YearOf(ctx context.Context, t time.Time) int {
	return ledger.FiscalYear(t, s.startMonth(ctx))
}

// ratio returns the consumed share of b in basis points (budgets without amount but with
// commitments count as fully consumed and beyond).
func ratio(b Budget) int64 {
	committed := b.Consumption.CommittedCents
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
	slices.SortStableFunc(all, func(a, b Budget) int { return cmp.Compare(ratio(b), ratio(a)) })
	return all[:min(n, len(all))], nil
}
