package ledger

import (
	"bufio"
	"cmp"
	"context"
	"fmt"
	"io"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"golang.org/x/text/encoding/charmap"

	"github.com/Atelier-Epita/intranet/services/finance/internal/money"
	"github.com/Atelier-Epita/intranet/services/finance/internal/store"
)

// FECColumns are the 18 mandatory columns (article A47 A-1 of the Livre des procédures fiscales).
var FECColumns = []string{
	"JournalCode", "JournalLib", "EcritureNum", "EcritureDate", "CompteNum", "CompteLib", "CompAuxNum",
	"CompAuxLib", "PieceRef", "PieceDate", "EcritureLib", "Debit", "Credit", "EcritureLet", "DateLet",
	"ValidDate", "Montantdevise", "Idevise",
}

// fecDate turns YYYY-MM-DD into YYYYMMDD.
func fecDate(d string) string { return strings.ReplaceAll(d, "-", "") }

// clean removes the separators from a free text field.
func clean(s string) string {
	return strings.TrimSpace(strings.NewReplacer("\t", " ", "\r", " ", "\n", " ", "|", " ").Replace(s))
}

// fecWriter writes a FEC file: tab separated, CRLF records, ISO-8859-15 encoded.
type fecWriter struct {
	buf *bufio.Writer
	enc io.Writer
	// tz is the legal time zone of the validation dates.
	tz *time.Location
}

// newFECWriter writes the header row to w.
func newFECWriter(w io.Writer, tz *time.Location) (*fecWriter, error) {
	buf := bufio.NewWriter(w)
	f := &fecWriter{buf: buf, enc: charmap.ISO8859_15.NewEncoder().Writer(buf), tz: tz}
	return f, f.row(FECColumns...)
}

func (f *fecWriter) row(cols ...string) error {
	// Characters outside ISO-8859-15 are replaced rather than failing the export.
	_, err := io.WriteString(f.enc, strings.Map(latin, strings.Join(cols, "\t")+"\r\n"))
	return err
}

func latin(r rune) rune {
	if _, ok := charmap.ISO8859_15.EncodeRune(r); ok {
		return r
	}
	return '?'
}

// entry writes the rows of e.
func (f *fecWriter) entry(e Entry) error {
	number := fmt.Sprintf("%s-%d-%06d", strings.ToUpper(e.SiteID), e.FiscalYear, e.Number)
	valid := fecDate(e.Date)
	if at := e.ValidatedAt(); !at.IsZero() {
		valid = at.In(f.tz).Format("20060102")
	}
	for _, l := range e.Lines {
		err := f.row(e.Journal, e.JournalLabel, number, fecDate(e.Date), l.Account, clean(l.AccountLabel), l.AuxAccount,
			clean(l.AuxLabel), clean(e.PieceRef), fecDate(e.PieceDate), clean(cmp.Or(l.Label, e.Label)),
			money.Comma(l.DebitCents), money.Comma(l.CreditCents), "", "", valid, "", "")
		if err != nil {
			return err
		}
	}
	return nil
}

// ExportFEC streams the entries of a site and fiscal year, ordered by entry number, to w and
// returns the number of entries written. The validation date of an entry is the day it was posted, in tz.
func ExportFEC(ctx context.Context, st *store.Store, site string, year int, tz *time.Location, w io.Writer) (int, error) {
	fw, err := newFECWriter(w, tz)
	if err != nil {
		return 0, err
	}
	cur, err := st.Journal.Find(ctx, bson.D{{Key: "site_id", Value: site}, {Key: "fiscal_year", Value: year}},
		options.Find().SetSort(bson.D{{Key: "number", Value: 1}}))
	if err != nil {
		return 0, fmt.Errorf("ledger: export: %w", err)
	}
	defer func() { _ = cur.Close(ctx) }()
	n := 0
	for cur.Next(ctx) {
		var e Entry
		if err := cur.Decode(&e); err != nil {
			return n, fmt.Errorf("ledger: decode: %w", err)
		}
		if err := fw.entry(e); err != nil {
			return n, err
		}
		n++
	}
	if err := cur.Err(); err != nil {
		return n, fmt.Errorf("ledger: export: %w", err)
	}
	return n, fw.buf.Flush()
}

// FECFileName returns the legal file name "<SIREN>FEC<closing date YYYYMMDD>.txt".
func FECFileName(siren string, year, startMonth int) string {
	_, end := FiscalYearBounds(year, startMonth)
	return cmp.Or(siren, "000000000") + "FEC" + end.Format("20060102") + ".txt"
}
