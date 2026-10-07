package facturx_test

import (
	"bytes"
	"compress/zlib"
	"encoding/xml"
	"errors"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/Atelier-Epita/intranet/services/finance/internal/doc"
	"github.com/Atelier-Epita/intranet/services/finance/internal/facturx"
	"github.com/Atelier-Epita/intranet/services/finance/internal/pdf"
)

func sample(t *testing.T) (doc.Document, []byte, []byte) {
	t.Helper()
	d := doc.Sample()
	base, err := pdf.Render(d)
	if err != nil {
		t.Fatal(err)
	}
	x := facturx.XML(d)
	out, err := facturx.Embed(base, x, facturx.Meta{Title: "FACTURE " + d.Number, Author: d.Seller.Name, Producer: pdf.Producer, Date: d.IssueDate})
	if err != nil {
		t.Fatal(err)
	}
	if dir := os.Getenv("FACTURX_DUMP"); dir != "" { // manual validation (veraPDF, qpdf)
		_ = os.WriteFile(filepath.Join(dir, "sample.pdf"), out, 0o600)
		_ = os.WriteFile(filepath.Join(dir, "sample.xml"), x, 0o600)
	}
	return d, x, out
}

func TestXMLWellFormedAndComplete(t *testing.T) {
	_, x, _ := sample(t)
	dec := xml.NewDecoder(bytes.NewReader(x))
	for {
		_, err := dec.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			t.Fatalf("invalid XML: %v", err)
		}
	}
	s := string(x)
	for _, want := range []string{
		"<ram:ID>urn:cen.eu:en16931:2017</ram:ID>", "<ram:TypeCode>380</ram:TypeCode>",
		`<udt:DateTimeString format="102">20261007</udt:DateTimeString>`, "ACME &amp; Fils &lt;SAS&gt;",
		`<ram:ID schemeID="0002">987654321</ram:ID>`, `<ram:ID schemeID="VA">FR12123456789</ram:ID>`,
		`<ram:BilledQuantity unitCode="HUR">2.5</ram:BilledQuantity>`, "<ram:LineTotalAmount>112.50</ram:LineTotalAmount>",
		"<ram:ActualAmount>5.67</ram:ActualAmount>", "<ram:CategoryCode>E</ram:CategoryCode>",
		"<ram:ExemptionReason>Exonération article 261-4-4° du CGI</ram:ExemptionReason>",
		`<ram:TaxTotalAmount currencyID="EUR">34.47</ram:TaxTotalAmount>`, "<ram:GrandTotalAmount>380.00</ram:GrandTotalAmount>",
		"<ram:DuePayableAmount>380.00</ram:DuePayableAmount>", "<ram:IBANID>FR7630006000011234567890189</ram:IBANID>",
		"<ram:SubjectCode>PMT</ram:SubjectCode>",
	} {
		if !strings.Contains(s, want) {
			t.Errorf("missing %s", want)
		}
	}
}

func TestCreditNoteReference(t *testing.T) {
	d := doc.Sample()
	d.TypeCode, d.PrecedingNumber, d.PrecedingDate, d.PaidCents = doc.TypeCreditNote, "F-PARIS-2026-0001", d.IssueDate, 100
	s := string(facturx.XML(d))
	for _, want := range []string{"<ram:TypeCode>381</ram:TypeCode>", "<ram:IssuerAssignedID>F-PARIS-2026-0001</ram:IssuerAssignedID>",
		`<qdt:DateTimeString format="102">20261007</qdt:DateTimeString>`, "<ram:TotalPrepaidAmount>1.00</ram:TotalPrepaidAmount>"} {
		if !strings.Contains(s, want) {
			t.Errorf("missing %s", want)
		}
	}
	if facturx.UnitCode("bidule") != "C62" || facturx.UnitCode("kg") != "KGM" {
		t.Error("unit codes")
	}
}

var objRe = regexp.MustCompile(`(?s)(\d+) 0 obj\n(<<.*?>>)\nstream\n`)

func TestEmbed(t *testing.T) {
	_, x, out := sample(t)
	s := string(out)
	for _, want := range []string{"/AFRelationship /Data", "/Subtype /text#2Fxml", "(factur-x.xml)", "/AF [",
		"/OutputIntents [", "/GTS_PDFA1", "/Metadata ", "<pdfaid:part>3</pdfaid:part>", "<fx:ConformanceLevel>EN 16931</fx:ConformanceLevel>",
		"/Prev ", "/ID [<"} {
		if !strings.Contains(s, want) {
			t.Errorf("missing %s", want)
		}
	}
	// The embedded stream inflates back to the XML.
	i := strings.Index(s, "/Type /EmbeddedFile")
	m := regexp.MustCompile(`/Length (\d+)`).FindStringSubmatch(s[i:])
	n, _ := strconv.Atoi(m[1])
	start := strings.Index(s[i:], "stream\n") + i + len("stream\n")
	zr, err := zlib.NewReader(bytes.NewReader(out[start : start+n]))
	if err != nil {
		t.Fatal(err)
	}
	got, _ := io.ReadAll(zr)
	if !bytes.Equal(got, x) {
		t.Fatal("embedded XML differs")
	}
	// Every xref entry of the update points at its object.
	last := strings.LastIndex(s, "xref\n")
	for _, sub := range regexp.MustCompile(`(\d+) (\d+)\n((?:\d{10} 00000 n \n)+)`).FindAllStringSubmatch(s[last:], -1) {
		first, _ := strconv.Atoi(sub[1])
		for k, e := range strings.Split(strings.TrimSpace(sub[3]), "\n") {
			off, _ := strconv.Atoi(e[:10])
			if !strings.HasPrefix(s[off:], strconv.Itoa(first+k)+" 0 obj") {
				t.Fatalf("xref entry %d wrong", first+k)
			}
		}
	}
	_ = objRe
}

func TestEmbedRejectsGarbage(t *testing.T) {
	if _, err := facturx.Embed([]byte("not a pdf"), nil, facturx.Meta{}); err == nil {
		t.Fatal("garbage accepted")
	}
}

func TestICCProfile(t *testing.T) {
	p := facturx.SRGBProfile()
	if len(p)%4 != 0 || string(p[36:40]) != "acsp" || int(p[0])<<24|int(p[1])<<16|int(p[2])<<8|int(p[3]) != len(p) {
		t.Fatalf("bad profile header (%d bytes)", len(p))
	}
}
