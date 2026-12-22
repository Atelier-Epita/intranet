// Package ledger generates the double-entry journal of the association (simplified French
// associative chart of accounts, configurable mapping) and exports it as a FEC file.
//
// Entries are written in the transaction of the business operation that produces them, with
// an entry number from a gap-free sequence per site and fiscal year. Entries are never updated
// nor deleted: corrections are new entries (credit notes, reversals).
package ledger

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/services/finance/internal/store"
)

// Line is one debit or credit of an entry.
type Line struct {
	Account      string `bson:"account" json:"account"`
	AccountLabel string `bson:"account_label" json:"account_label"`
	AuxAccount   string `bson:"aux_account,omitempty" json:"aux_account,omitempty"`
	AuxLabel     string `bson:"aux_label,omitempty" json:"aux_label,omitempty"`
	Label        string `bson:"label" json:"label"`
	DebitCents   int64  `bson:"debit_cents" json:"debit_cents"`
	CreditCents  int64  `bson:"credit_cents" json:"credit_cents"`
}

// Source is the business document that produced an entry.
type Source struct {
	Kind string `bson:"kind" json:"kind"`
	ID   string `bson:"id" json:"id"`
}

// Entry is a journal entry.
type Entry struct {
	ID           string    `bson:"_id" json:"id"`
	SiteID       string    `bson:"site_id" json:"site_id"`
	FiscalYear   int       `bson:"fiscal_year" json:"fiscal_year"`
	Journal      string    `bson:"journal" json:"journal"`
	JournalLabel string    `bson:"journal_label" json:"journal_label"`
	Number       int64     `bson:"number" json:"number"`
	Date         string    `bson:"date" json:"date"`
	PieceRef     string    `bson:"piece_ref" json:"piece_ref"`
	PieceDate    string    `bson:"piece_date" json:"piece_date"`
	Label        string    `bson:"label" json:"label"`
	Source       Source    `bson:"source" json:"source"`
	Lines        []Line    `bson:"lines" json:"lines"`
	CreatedAt    time.Time `bson:"created_at" json:"created_at"`
}

// Totals returns the debit and credit sums.
func (e Entry) Totals() (debit, credit int64) {
	for _, l := range e.Lines {
		debit += l.DebitCents
		credit += l.CreditCents
	}
	return debit, credit
}

// Balanced reports whether debits equal credits.
func (e Entry) Balanced() bool {
	d, c := e.Totals()
	return d == c
}

// FiscalYear returns the fiscal year (its starting calendar year) of a date.
func FiscalYear(d time.Time, startMonth int) int {
	if startMonth < 1 || startMonth > 12 {
		startMonth = 1
	}
	if int(d.Month()) >= startMonth {
		return d.Year()
	}
	return d.Year() - 1
}

// FiscalYearBounds returns the first and last day of a fiscal year.
func FiscalYearBounds(year, startMonth int) (time.Time, time.Time) {
	if startMonth < 1 || startMonth > 12 {
		startMonth = 1
	}
	start := time.Date(year, time.Month(startMonth), 1, 0, 0, 0, 0, time.UTC)
	return start, start.AddDate(1, 0, -1)
}

// CounterKey is the gap-free entry number sequence of a site and fiscal year.
func CounterKey(site string, year int) string { return "journal-" + site + "-" + strconv.Itoa(year) }

// OpenYear returns the fiscal year of date and makes its entry number sequence ready for Post.
func OpenYear(ctx context.Context, st *store.Store, site string, date time.Time, startMonth int) (int, error) {
	year := FiscalYear(date, startMonth)
	return year, store.Problem(st.EnsureCounter(ctx, CounterKey(site, year)), "")
}

var accountLabels = []struct{ prefix, label string }{
	{"411", "Clients"}, {"401", "Fournisseurs"}, {"467", "Autres comptes débiteurs ou créditeurs"},
	{"512", "Banque"}, {"530", "Caisse"}, {"706", "Prestations de services"}, {"707", "Ventes de marchandises"},
	{"708", "Produits des activités annexes"}, {"6063", "Fournitures d'entretien et de petit équipement"}, //nolint:misspell // French
	{"6064", "Fournitures administratives"}, {"606", "Achats non stockés de matières et fournitures"},
	{"607", "Achats de marchandises"}, {"601", "Achats stockés - matières premières"}, {"6251", "Voyages et déplacements"},
	{"6256", "Missions"}, {"6257", "Réceptions"}, {"625", "Déplacements, missions et réceptions"},
	{"627", "Services bancaires et assimilés"}, {"628", "Divers"}, {"44571", "TVA collectée"},
	{"44566", "TVA déductible sur autres biens et services"}, {"6", "Charges"}, {"7", "Produits"},
}

// AccountLabel returns the chart label of an account (longest known prefix).
func AccountLabel(account string) string {
	for _, l := range accountLabels {
		if strings.HasPrefix(account, l.prefix) {
			return l.label
		}
	}
	return "Compte " + account
}

// Post numbers e and inserts it; call it within the business transaction, after
// OpenYear outside of it.
func Post(ctx context.Context, st *store.Store, e Entry) error {
	if !e.Balanced() || len(e.Lines) < 2 {
		d, c := e.Totals()
		return fmt.Errorf("ledger: unbalanced entry %s (debit %d, credit %d)", e.PieceRef, d, c)
	}
	n, err := st.NextSeq(ctx, CounterKey(e.SiteID, e.FiscalYear))
	if err != nil {
		return err
	}
	e.ID, e.Number = ids.New(), n
	for i := range e.Lines {
		e.Lines[i].AccountLabel = AccountLabel(e.Lines[i].Account)
	}
	if _, err := st.Journal.InsertOne(ctx, e); err != nil {
		return fmt.Errorf("ledger: insert: %w", err)
	}
	return nil
}
