package ledger_test

import (
	"bytes"
	"context"
	"strings"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/services/finance/internal/ledger"
	"github.com/Atelier-Epita/intranet/services/finance/internal/testenv"
)

func TestPostAndExport(t *testing.T) {
	e := testenv.New(t)
	c := e.Company(t)
	e.Issued(t, c.ID)
	e.Issued(t, c.ID)
	ctx := context.Background()
	bad := ledger.Entry{SiteID: "paris", FiscalYear: 2026, Lines: []ledger.Line{{Account: "411000", DebitCents: 1}}}
	if err := ledger.Post(ctx, e.Store, bad); err == nil {
		t.Fatal("unbalanced entry posted")
	}
	var buf bytes.Buffer
	n, err := ledger.ExportFEC(ctx, e.Store, "paris", 2026, time.UTC, &buf)
	if err != nil || n != 2 {
		t.Fatalf("export %d %v", n, err)
	}
	rows := strings.Split(strings.TrimSpace(buf.String()), "\r\n")
	if len(rows) != 1+2*5 || !strings.Contains(rows[1], "PARIS-2026-000001") || !strings.Contains(rows[len(rows)-1], "PARIS-2026-000002") {
		t.Fatalf("rows %q", rows)
	}
	buf.Reset()
	if n, err := ledger.ExportFEC(ctx, e.Store, "lyon", 2026, time.UTC, &buf); err != nil || n != 0 || strings.Count(buf.String(), "\r\n") != 1 {
		t.Fatalf("empty export %d %v", n, err)
	}
}
