package ledger

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"strings"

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

// FECRows returns the FEC rows (without header) of an entry.
func FECRows(e Entry) [][]string {
	rows := make([][]string, 0, len(e.Lines))
	for _, l := range e.Lines {
		label := l.Label
		if label == "" {
			label = e.Label
		}
		rows = append(rows, []string{
			e.Journal, e.JournalLabel, fmt.Sprintf("%s-%d-%06d", strings.ToUpper(e.SiteID), e.FiscalYear, e.Number),
			fecDate(e.Date), l.Account, clean(l.AccountLabel), l.AuxAccount, clean(l.AuxLabel), clean(e.PieceRef),
			fecDate(e.PieceDate), clean(label), money.Comma(l.DebitCents), money.Comma(l.CreditCents), "", "",
			fecDate(e.Date), "", "",
		})
	}
	return rows
}

// FECWriter writes a FEC file: tab separated, CRLF records, ISO-8859-15 encoded.
type FECWriter struct {
	w   *bufio.Writer
	enc io.Writer
}

// NewFECWriter writes the header row to w.
func NewFECWriter(w io.Writer) (*FECWriter, error) {
	bw := bufio.NewWriter(w)
	f := &FECWriter{w: bw, enc: charmap.ISO8859_15.NewEncoder().Writer(bw)}
	return f, f.row(FECColumns)
}

func (f *FECWriter) row(cols []string) error {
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

// Entry writes the rows of e.
func (f *FECWriter) Entry(e Entry) error {
	for _, r := range FECRows(e) {
		if err := f.row(r); err != nil {
			return err
		}
	}
	return nil
}

// Flush flushes the buffered output.
func (f *FECWriter) Flush() error { return f.w.Flush() }

// ExportFEC streams the entries of a site and fiscal year, ordered by entry number, to w and
// returns the number of entries written.
func ExportFEC(ctx context.Context, st *store.Store, site string, year int, w io.Writer) (int, error) {
	fw, err := NewFECWriter(w)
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
		if err := fw.Entry(e); err != nil {
			return n, err
		}
		n++
	}
	if err := cur.Err(); err != nil {
		return n, fmt.Errorf("ledger: export: %w", err)
	}
	return n, fw.Flush()
}

// FECFileName returns the legal file name "<SIREN>FEC<closing date YYYYMMDD>.txt".
func FECFileName(siren string, year, startMonth int) string {
	_, end := FiscalYearBounds(year, startMonth)
	if siren == "" {
		siren = "000000000"
	}
	return siren + "FEC" + end.Format("20060102") + ".txt"
}
