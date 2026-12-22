package expense_test

import (
	"context"
	"net/http"
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/finance/internal/expense"
	"github.com/Atelier-Epita/intranet/services/finance/internal/ledger"
	"github.com/Atelier-Epita/intranet/services/finance/internal/payment"
	"github.com/Atelier-Epita/intranet/services/finance/internal/testenv"
)

func code(err error) string { return problem.From(err).Code }

var input = expense.Input{SiteID: "paris", Title: "Courses atelier", Date: "2026-10-05", Category: "supplies",
	AmountCents: 2400, VATCents: 400, ReceiptFileIDs: []string{"01J9ZQ3V5W6X7Y8Z9A0B1C2D3E"}}

func TestClaimWorkflow(t *testing.T) {
	e := testenv.New(t)
	member, treasurer := testenv.As(testenv.Member), testenv.As(testenv.Treasurer)
	x, err := e.Expenses.Prepare(member, input)
	if err == nil {
		x, err = e.Expenses.Create(member, x)
	}
	if err != nil || x.RequesterID != testenv.Member || x.Status != expense.StatusDraft || !x.Editable() {
		t.Fatalf("create %v %+v", err, x)
	}
	if _, err := e.Expenses.Decide(treasurer, x, true, ""); code(err) != "expense_locked" {
		t.Fatal("approved a draft")
	}
	if x, err = e.Expenses.Submit(member, x); err != nil {
		t.Fatal(err)
	}
	if _, err := e.Expenses.Submit(member, x); code(err) != "expense_locked" {
		t.Fatal("submitted twice")
	}
	// Editing a submitted claim sends it back to draft.
	in := input
	in.AmountCents = 0
	if _, err := e.Expenses.Update(member, x, in); problem.From(err).Fields["amount_cents"] == "" {
		t.Fatalf("invalid update: %v", err)
	}
	if got, _ := e.Expenses.Load(member, x.ID); got.Version != x.Version || got.AmountCents != input.AmountCents {
		t.Fatalf("invalid update stored: %+v", got)
	}
	in.AmountCents = 3000
	if x, err = e.Expenses.Update(member, x, in); err != nil || x.Status != expense.StatusDraft {
		t.Fatalf("edit submitted %v %s", err, x.Status)
	}
	x, _ = e.Expenses.Submit(member, x)
	if x, err = e.Expenses.Decide(treasurer, x, true, "ok"); err != nil || x.Status != expense.StatusApproved {
		t.Fatalf("approve %v", err)
	}
	if _, err := e.Expenses.Update(member, x, input); code(err) != "expense_locked" {
		t.Fatal("edited after approval")
	}
	if err := e.Expenses.Delete(member, x); code(err) != "expense_locked" {
		t.Fatal("deleted after approval")
	}
	pay := payment.Input{SiteID: "paris", Date: "2026-10-08", Method: "transfer", AmountCents: 3000,
		Allocations: []payment.Allocation{{Kind: payment.KindExpense, ID: x.ID, AmountCents: 3000}}}
	bad := pay
	bad.Allocations = []payment.Allocation{{Kind: payment.KindExpense, ID: x.ID, AmountCents: 4000}}
	bad.AmountCents = 4000
	if _, err := e.Payments.Record(treasurer, bad); code(err) != "allocation_mismatch" {
		t.Fatalf("overpaid claim: %v", err)
	}
	unknown := pay
	unknown.Allocations = []payment.Allocation{{Kind: payment.KindExpense, ID: ids.New(), AmountCents: 3000}}
	if _, err := e.Payments.Record(treasurer, unknown); code(err) != "expense_not_found" || problem.From(err).Status != http.StatusNotFound {
		t.Fatalf("unknown claim: %v", err)
	}
	if _, err := e.Payments.Record(treasurer, pay); err != nil {
		t.Fatal(err)
	}
	if got, _ := e.Expenses.Load(treasurer, x.ID); got.Status != expense.StatusReimbursed || got.PaidCents != 3000 {
		t.Fatalf("reimbursed %+v", got)
	}
	if _, err := e.Expenses.Load(treasurer, "bad"); code(err) != "expense_not_found" {
		t.Fatal("bad id")
	}
	entries, _ := mongox.Find[ledger.Entry](context.Background(), e.Store.Journal, bson.D{{Key: "source.id", Value: x.ID}})
	if len(entries) != 1 || !entries[0].Balanced() || entries[0].Journal != "OD" || entries[0].Lines[0].Account != "606400" ||
		entries[0].Lines[2].AuxAccount != expense.MemberCode(testenv.Member) {
		t.Fatalf("entry %+v", entries)
	}
	if expense.MemberCode(testenv.Member) != "M00000000" || expense.MemberCode("ab") != "MAB" {
		t.Fatal("member code")
	}
}

func TestRefuseDeleteAndList(t *testing.T) {
	e := testenv.New(t)
	member, treasurer := testenv.As(testenv.Member), testenv.As(testenv.Treasurer)
	x, _ := e.Expenses.Prepare(member, input)
	x, _ = e.Expenses.Create(member, x)
	x, _ = e.Expenses.Submit(member, x)
	if _, err := e.Expenses.Decide(treasurer, x, false, string(make([]rune, 1001))); code(err) != "validation_failed" {
		t.Fatal("long comment")
	}
	x, err := e.Expenses.Decide(treasurer, x, false, "Justificatif illisible")
	if err != nil || x.Status != expense.StatusRefused {
		t.Fatal(err)
	}
	mine, _ := e.Expenses.List(member, expense.Filter{UserID: testenv.Member, Mine: true}, "", 10)
	scoped, _ := e.Expenses.List(treasurer, expense.Filter{Scope: authzclient.Scope{Sites: []string{"paris"}}, Status: expense.StatusRefused}, "", 10)
	stranger, _ := e.Expenses.List(testenv.As(testenv.Stranger), expense.Filter{UserID: testenv.Stranger}, "", 10)
	if len(mine) != 1 || len(scoped) != 1 || len(stranger) != 0 {
		t.Fatalf("lists %d %d %d", len(mine), len(scoped), len(stranger))
	}
	if err := e.Expenses.Delete(member, x); err != nil {
		t.Fatal(err)
	}
	if _, err := e.Expenses.Load(member, x.ID); code(err) != "expense_not_found" {
		t.Fatal("deleted claim loaded")
	}
	bad := input
	bad.Date, bad.VATCents, bad.Category = "2030-01-01", 5000, "luxe"
	if _, err := e.Expenses.Prepare(member, bad); len(problem.From(err).Fields) != 3 {
		t.Fatalf("validation %v", problem.From(err).Fields)
	}
	if _, err := e.Expenses.Prepare(testenv.Service(), input); code(err) != "forbidden" {
		t.Fatal("service principal claim")
	}
}
