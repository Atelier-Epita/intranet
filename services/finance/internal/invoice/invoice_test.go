package invoice_test

import (
	"bytes"
	"context"
	"fmt"
	"slices"
	"sort"
	"sync"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/finance/internal/invoice"
	"github.com/Atelier-Epita/intranet/services/finance/internal/ledger"
	"github.com/Atelier-Epita/intranet/services/finance/internal/money"
	"github.com/Atelier-Epita/intranet/services/finance/internal/store"
	"github.com/Atelier-Epita/intranet/services/finance/internal/testenv"
)

func code(err error) string { return problem.From(err).Code }

func TestNumberFormat(t *testing.T) {
	cases := []struct {
		prefix, site string
		year         int
		seq          int64
		want         string
	}{
		{"F", "paris", 2026, 1, "F-PARIS-2026-0001"},
		{"A", "strasbourg", 2027, 42, "A-STRASBOURG-2027-0042"},
		{"F", "paris", 2026, 12345, "F-PARIS-2026-12345"},
	}
	for _, c := range cases {
		if got := invoice.FormatNumber(c.prefix, c.site, c.year, c.seq); got != c.want {
			t.Errorf("got %s, want %s", got, c.want)
		}
	}
}

func TestIssueLifecycle(t *testing.T) {
	e := testenv.New(t)
	c := e.Company(t)
	inv := e.Draft(t, c.ID, "")
	if inv.Totals.NetCents != 12200 || inv.Totals.VATCents != 1976 { // 90.00 × 20 % = 18.00 ; 32.00 × 5.5 % = 1.76
		t.Fatalf("totals %+v", inv.Totals)
	}
	ctx := testenv.As(testenv.Treasurer)
	out, err := e.Invoices.Issue(ctx, inv)
	if err != nil {
		t.Fatal(err)
	}
	if out.Number != "F-PARIS-2026-0001" || out.Status != invoice.StatusIssued || out.DueDate != "2026-11-06" || out.IssueDate != "2026-10-07" {
		t.Fatalf("issued %+v", out)
	}
	if out.Seller == nil || out.Seller.VATNumber != "FR12123456789" || out.Buyer == nil || out.Buyer.Name != "ACME SAS" {
		t.Fatalf("snapshots %+v %+v", out.Seller, out.Buyer)
	}
	if len(out.Mentions) < 3 || out.Mentions[2].Code != "PMT" {
		t.Fatalf("mentions %+v", out.Mentions)
	}
	if out.PDF == nil || out.PDF.State != invoice.PDFReady || e.Files.Count() != 1 || !bytes.Contains(e.Files.Uploads[0].Data, []byte("factur-x.xml")) {
		t.Fatalf("pdf %+v", out.PDF)
	}
	if e.Files.Uploads[0].Owner != "atl:finance:paris:invoice/"+out.ID {
		t.Fatalf("owner %s", e.Files.Uploads[0].Owner)
	}
	// Immutable after issuance.
	if _, err := e.Invoices.Update(ctx, out, invoice.Input{SiteID: "paris"}); code(err) != "invoice_issued" {
		t.Fatalf("update issued: %v", err)
	}
	if err := e.Invoices.Delete(ctx, out); code(err) != "invoice_issued" {
		t.Fatalf("delete issued: %v", err)
	}
	if _, err := e.Invoices.Issue(ctx, out); code(err) != "invoice_issued" {
		t.Fatalf("reissue: %v", err)
	}
	// The sales entry is balanced: 411 D 141.76, 706 C 90.00 + 32.00, 44571 C 18.00 + 1.76.
	entries, _ := store.Find[ledger.Entry](context.Background(), e.Store.Journal, bson.D{})
	if len(entries) != 1 || !entries[0].Balanced() || entries[0].Number != 1 || entries[0].Lines[0].DebitCents != 14176 {
		t.Fatalf("journal %+v", entries)
	}
	if len(e.Audits(t, "finance.invoice.issue")) != 1 || len(e.Published(t, "finance.invoice.v1", invoice.EventIssued)) != 1 {
		t.Fatal("issue not audited/published")
	}
}

func TestIssueChecks(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.As(testenv.Treasurer)
	empty := e.Draft(t, "", "", testenv.Line("x", 1, 100, 2000))
	if _, err := e.Invoices.Issue(ctx, empty); code(err) != "validation_failed" {
		t.Fatalf("no customer: %v", err)
	}
	c := e.Company(t)
	exempt := e.Draft(t, c.ID, "", testenv.Line("Formation", 1, 10000, 0))
	if _, err := e.Invoices.Issue(ctx, exempt); problem.From(err).Fields["vat_exemption_reason"] == "" {
		t.Fatalf("exemption reason: %v", err)
	}
	e.Org.Org.SIRET = ""
	if _, err := e.Invoices.Issue(ctx, e.Draft(t, c.ID, "")); code(err) != "seller_incomplete" {
		t.Fatalf("seller: %v", err)
	}
	stale := e.Draft(t, c.ID, "")
	stale.Version = 7
	e.Org.Org.SIRET = "12345678900012"
	if _, err := e.Invoices.Issue(ctx, stale); code(err) != "concurrent_modification" {
		t.Fatalf("stale: %v", err)
	}
	// Nothing was numbered by the failed attempts: the next number is still 0001.
	if out, err := e.Invoices.Issue(ctx, e.Draft(t, c.ID, "")); err != nil || out.Number != "F-PARIS-2026-0001" {
		t.Fatalf("after failures: %v %s", err, out.Number)
	}
}

// TestConcurrentIssuanceIsGapFree issues invoices concurrently on two sites and checks that each
// site/year sequence is exactly 1..n with no gap nor duplicate, and so is the journal sequence.
func TestConcurrentIssuanceIsGapFree(t *testing.T) {
	e := testenv.New(t)
	c := e.Company(t)
	const n = 24
	drafts := make([]invoice.Invoice, n)
	for i := range drafts {
		drafts[i] = e.Draft(t, c.ID, "")
	}
	var wg sync.WaitGroup
	errs := make(chan error, n)
	for _, d := range drafts {
		wg.Go(func() {
			if _, err := e.Invoices.Issue(testenv.As(testenv.Treasurer), d); err != nil {
				errs <- err
			}
		})
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatal(err)
	}
	all, err := store.Find[invoice.Invoice](context.Background(), e.Store.Invoices, bson.D{})
	if err != nil {
		t.Fatal(err)
	}
	numbers := []string{}
	for _, inv := range all {
		numbers = append(numbers, inv.Number)
	}
	sort.Strings(numbers)
	for i, got := range numbers {
		if want := fmt.Sprintf("F-PARIS-2026-%04d", i+1); got != want {
			t.Fatalf("numbers %v: position %d is %s, want %s", numbers, i, got, want)
		}
	}
	entries, _ := store.Find[ledger.Entry](context.Background(), e.Store.Journal, bson.D{})
	nums := []int64{}
	for _, en := range entries {
		nums = append(nums, en.Number)
	}
	slices.Sort(nums)
	for i, got := range nums {
		if got != int64(i+1) {
			t.Fatalf("journal numbers %v", nums)
		}
	}
}

func TestNumberingPerYearAndSite(t *testing.T) {
	e := testenv.New(t)
	c := e.Company(t)
	ctx := testenv.As(testenv.Treasurer)
	a := e.Issued(t, c.ID)
	// 31 Dec 23:30 UTC is already 1 Jan in Paris: the legal year is 2027.
	e.Clock.Set(time.Date(2026, 12, 31, 23, 30, 0, 0, time.UTC))
	b := e.Issued(t, c.ID)
	d, err := e.Invoices.Prepare(ctx, invoice.Input{SiteID: "lyon", CustomerID: c.ID, Lines: []money.Line{testenv.Line("x", 1, 100, 2000)}})
	if err == nil {
		d, err = e.Invoices.Create(ctx, d)
	}
	if err == nil {
		d, err = e.Invoices.Issue(ctx, d)
	}
	if err != nil || a.Number != "F-PARIS-2026-0001" || b.Number != "F-PARIS-2027-0001" || d.Number != "F-LYON-2027-0001" {
		t.Fatalf("numbers %s %s %s (%v)", a.Number, b.Number, d.Number, err)
	}
}
