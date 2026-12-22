package api

import (
	"context"
	"errors"
	"strconv"
	"strings"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/docstore"
	"github.com/Atelier-Epita/intranet/pkg/problem"
)

// auditExport records an export (a read of a whole collection).
func (h *Handler) auditExport(ctx context.Context, action, resource string) error {
	rec := h.Items.Store.Record(ctx, action, resource)
	if err := h.Items.Store.Emit(ctx, docstore.Effects{Audit: []audit.Record{rec}}); err != nil {
		return problem.Unavailable("audit unavailable").Wrap(err)
	}
	return nil
}

func splitList(s string) []string {
	out := []string{}
	for p := range strings.SplitSeq(s, "|") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

// parseNum parses a decimal accepting a French comma ("12,5").
func parseNum(s string) (*float64, error) {
	v, err := strconv.ParseFloat(strings.ReplaceAll(s, ",", "."), 64)
	if err != nil {
		return nil, errors.New("invalid number")
	}
	return &v, nil
}

func formatNum(p *float64) string {
	if p == nil {
		return ""
	}
	return strconv.FormatFloat(*p, 'f', -1, 64)
}
