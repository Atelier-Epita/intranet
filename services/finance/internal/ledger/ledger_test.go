package ledger

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"golang.org/x/text/encoding/charmap"

	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/services/finance/internal/money"
	"github.com/Atelier-Epita/intranet/services/finance/internal/settings"
)

func piece() Piece {
	return Piece{Site: "paris", Date: "2026-10-07", Year: 2026, Ref: "F-PARIS-2026-0001", Label: "Facture F-PARIS-2026-0001",
		Source: Source{Kind: "invoice", ID: "x"}, Settings: settings.Defaults()}
}

func sum(e Entry, account string) (d, c int64) {
	for _, l := range e.Lines {
		if l.Account == account {
			d += l.DebitCents
			c += l.CreditCents
		}
	}
	return d, c
}

func TestBuilders(t *testing.T) {
	lines := []money.Line{{Quantity: 1000, UnitPriceCents: 10000, VATRateBP: 2000}, {Quantity: 1000, UnitPriceCents: 3200, VATRateBP: 550},
		{Quantity: 1000, UnitPriceCents: 5000, VATRateBP: 0}}
	tot := money.Compute(lines) // HT 182.00, TVA 20.00 + 1.76, TTC 203.76
	cust := Aux{Code: "C1", Label: "ACME"}
	cases := []struct {
		name  string
		e     Entry
		check map[string][2]int64 // account → debit, credit
	}{
		{"sale", Sale(piece(), cust, tot, false), map[string][2]int64{"411000": {20376, 0}, "706000": {0, 18200}, "445710": {0, 2176}}},
		{"credit note", Sale(piece(), cust, tot, true), map[string][2]int64{"411000": {0, 20376}, "706000": {18200, 0}, "445710": {2176, 0}}},
		{"purchase", Purchase(piece(), Aux{Code: "F1"}, tot, ""), map[string][2]int64{"606000": {18200, 0}, "445660": {2176, 0}, "401000": {0, 20376}}},
		{"purchase account", Purchase(piece(), Aux{Code: "F1"}, tot, "601000"), map[string][2]int64{"601000": {18200, 0}}},
		{"expense", Expense(piece(), Aux{Code: "M1"}, "travel", 2400, 400), map[string][2]int64{"625100": {2000, 0}, "445660": {400, 0}, "467000": {0, 2400}}},
		{"expense unknown category", Expense(piece(), Aux{}, "zzz", 1000, 0), map[string][2]int64{"606000": {1000, 0}, "467000": {0, 1000}}},
		{"bank in with fees", Bank(piece(), 9800, 200, true, []Settlement{{Account: "411000", AmountCents: 6000}, {Account: "411000", AmountCents: 4000}}),
			map[string][2]int64{"512000": {9800, 0}, "627000": {200, 0}, "411000": {0, 10000}}},
		{"bank out", Bank(piece(), 5000, 0, false, []Settlement{{Account: "401000", AmountCents: 5000}}),
			map[string][2]int64{"512000": {0, 5000}, "401000": {5000, 0}}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if !c.e.Balanced() {
				d, cr := c.e.Totals()
				t.Fatalf("unbalanced %d/%d: %+v", d, cr, c.e.Lines)
			}
			for acct, want := range c.check {
				if d, cr := sum(c.e, acct); d != want[0] || cr != want[1] {
					t.Errorf("%s: %d/%d, want %d/%d", acct, d, cr, want[0], want[1])
				}
			}
		})
	}
}

func TestFiscalYear(t *testing.T) {
	cases := []struct {
		date       time.Time
		start, fy  int
		begin, end string
	}{
		{time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), 1, 2026, "2026-01-01", "2026-12-31"},
		{time.Date(2026, 8, 31, 0, 0, 0, 0, time.UTC), 9, 2025, "2025-09-01", "2026-08-31"},
		{time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC), 9, 2026, "2026-09-01", "2027-08-31"},
		{time.Date(2026, 5, 1, 0, 0, 0, 0, time.UTC), 0, 2026, "2026-01-01", "2026-12-31"},
	}
	for _, c := range cases {
		if fy := FiscalYear(c.date, c.start); fy != c.fy {
			t.Errorf("FiscalYear(%s, %d) = %d, want %d", c.date, c.start, fy, c.fy)
		}
		b, e := FiscalYearBounds(c.fy, c.start)
		if b.Format(time.DateOnly) != c.begin || e.Format(time.DateOnly) != c.end {
			t.Errorf("bounds %s %s", b, e)
		}
	}
	if FECFileName("123456789", 2025, 9) != "123456789FEC20260831.txt" || FECFileName("", 2026, 1) != "000000000FEC20261231.txt" {
		t.Error("file name")
	}
}

func TestAccountLabel(t *testing.T) {
	cases := map[string]string{"411000": "Clients", "625100": "Voyages et déplacements", "445710": "TVA collectée",
		"606400": "Fournitures administratives", "658000": "Charges", "999": "Compte 999"}
	for acct, want := range cases {
		if got := AccountLabel(acct); got != want {
			t.Errorf("%s: %s", acct, got)
		}
	}
}

func TestFECWriter(t *testing.T) {
	e := Sale(piece(), Aux{Code: "C1", Label: "Café\tdu coin | ☕"}, money.Compute([]money.Line{{Quantity: 1000, UnitPriceCents: 1000, VATRateBP: 2000}}), false)
	e.Number, e.JournalLabel = 7, "Ventes"
	for i := range e.Lines {
		e.Lines[i].AccountLabel = AccountLabel(e.Lines[i].Account)
	}
	var buf bytes.Buffer
	w, err := newFECWriter(&buf, time.UTC)
	if err != nil {
		t.Fatal(err)
	}
	if err := w.entry(e); err != nil || w.buf.Flush() != nil {
		t.Fatal(err)
	}
	out, _ := charmap.ISO8859_15.NewDecoder().Bytes(buf.Bytes())
	rows := strings.Split(strings.TrimSuffix(string(out), "\r\n"), "\r\n")
	if len(rows) != 4 || rows[0] != strings.Join(FECColumns, "\t") {
		t.Fatalf("rows %q", rows)
	}
	cols := strings.Split(rows[1], "\t")
	if len(cols) != 18 || cols[0] != "VE" || cols[2] != "PARIS-2026-000007" || cols[3] != "20261007" || cols[4] != "411000" ||
		cols[7] != "Café du coin   ?" || cols[11] != "12,00" || cols[12] != "0,00" || cols[15] != "20261007" {
		t.Fatalf("columns %q", cols)
	}
}

// TestFECValidationDate: ValidDate is the day an entry was posted in the legal time zone, also for the entries
// stored without that date.
func TestFECValidationDate(t *testing.T) {
	paris, err := time.LoadLocation("Europe/Paris")
	if err != nil {
		t.Fatal(err)
	}
	posted := time.Date(2026, 10, 7, 23, 30, 0, 0, time.UTC) // the 8th in Paris
	lines := []Line{{Account: "411000", DebitCents: 1}, {Account: "706000", CreditCents: 1}}
	for name, tc := range map[string]struct {
		entry Entry
		want  string
	}{
		"posted":       {Entry{ID: "x", Date: "2026-01-02", CreatedAt: posted, Lines: lines}, "20261008"},
		"from the ID":  {Entry{ID: ids.NewAt(posted), Date: "2026-01-02", Lines: lines}, "20261008"},
		"unknown date": {Entry{ID: "x", Date: "2026-01-02", Lines: lines}, "20260102"},
	} {
		var buf bytes.Buffer
		w, err := newFECWriter(&buf, paris)
		if err != nil {
			t.Fatal(err)
		}
		if err := w.entry(tc.entry); err != nil {
			t.Fatal(err)
		}
		if err := w.buf.Flush(); err != nil {
			t.Fatal(err)
		}
		if row := strings.Split(strings.Split(buf.String(), "\r\n")[1], "\t"); row[3] != "20260102" || row[15] != tc.want {
			t.Errorf("%s: %q", name, row)
		}
	}
}
