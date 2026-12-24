//go:build validation

package einvoice_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/services/finance/internal/afnor"
	"github.com/Atelier-Epita/intranet/services/finance/internal/einvoice"
	"github.com/Atelier-Epita/intranet/services/finance/internal/party"
	"github.com/Atelier-Epita/intranet/services/finance/internal/testenv"
)

// TestLifecycleValidation checks every kind of lifecycle message with the XSLT form of the FNFE-MPE
// Schematron (https://github.com/fnfempe/France_RFE, folder CDAR/2xslt), given by CDAR_XSLT. MUSTANG_JAR
// is the jar downloaded by make validate-facturx: it holds the XSLT processor. Java is required.
func TestLifecycleValidation(t *testing.T) {
	xslt, jar := os.Getenv("CDAR_XSLT"), os.Getenv("MUSTANG_JAR")
	if xslt == "" || jar == "" {
		t.Skip("CDAR_XSLT and MUSTANG_JAR are not set")
	}
	e := testenv.New(t)
	ctx := testenv.As(testenv.Treasurer)
	foreign, err := e.Customers.Create(ctx, party.Input{Kind: party.KindCompany, Name: "Maker GmbH", VATNumber: "DE123456789",
		Emails: []string{"info@maker.example"}, Address: party.Address{Line1: "Hauptstraße 5", PostalCode: "10115", City: "Berlin", Country: "DE"}})
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []string{e.Company(t).ID, e.Individual(t).ID, foreign.ID} {
		pay(t, e, services(t, e, c).ID, 5000, "2026-10-08")
	}
	decisions := []einvoice.Decision{{Status: "approved"}, {Status: "disputed", Reason: "AUTRE", Message: "Prix"}, {Status: "refused", Reason: "DOUBLON"}}
	for _, d := range decisions {
		e.Platform.Receive(afnor.TypeSupplierInvoice, afnor.SyntaxCII, testenv.SupplierCII("S-"+d.Status), nil)
	}
	run(t, e)
	for i, r := range received(t, e) {
		if _, err := e.EInvoicing.Decide(ctx, r, decisions[i]); err != nil {
			t.Fatal(err)
		}
	}
	for range 3 {
		e.Clock.Advance(time.Hour)
		e.Platform.Acknowledge(afnor.AckOk)
		run(t, e)
	}
	n, dir := 0, t.TempDir()
	for _, f := range e.Platform.Sent {
		if f.Syntax != afnor.SyntaxCDAR {
			continue
		}
		n++
		path := filepath.Join(dir, f.Name)
		if err := os.WriteFile(path, f.Data, 0o600); err != nil {
			t.Fatal(err)
		}
		out, err := exec.CommandContext(ctx, "java", "-cp", jar, "net.sf.saxon.Transform", "-s:"+path, "-xsl:"+xslt).CombinedOutput() //nolint:gosec // test tool
		if err != nil || !strings.Contains(string(out), "fired-rule") || strings.Contains(string(out), "failed-assert") {
			t.Errorf("%s: %v\n%s", f.Name, err, out)
		}
	}
	if n != 6 {
		t.Errorf("%d messages checked", n)
	}
}
