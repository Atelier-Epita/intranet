package einvoice_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/finance/internal/afnor"
	"github.com/Atelier-Epita/intranet/services/finance/internal/cdar"
	"github.com/Atelier-Epita/intranet/services/finance/internal/einvoice"
	"github.com/Atelier-Epita/intranet/services/finance/internal/inbound"
	"github.com/Atelier-Epita/intranet/services/finance/internal/invoice"
	"github.com/Atelier-Epita/intranet/services/finance/internal/money"
	"github.com/Atelier-Epita/intranet/services/finance/internal/payment"
	"github.com/Atelier-Epita/intranet/services/finance/internal/purchase"
	"github.com/Atelier-Epita/intranet/services/finance/internal/testenv"
)

func code(err error) string { return problem.From(err).Code }

func run(t *testing.T, e *testenv.Env) {
	t.Helper()
	if _, err := e.EInvoicing.Run(testenv.Service()); err != nil {
		t.Fatal(err)
	}
}

func load(t *testing.T, e *testenv.Env, id string) invoice.Invoice {
	t.Helper()
	inv, err := e.Invoices.Load(t.Context(), id)
	if err != nil {
		t.Fatal(err)
	}
	return inv
}

func expectState(t *testing.T, e *testenv.Env, id, want string) invoice.Invoice {
	t.Helper()
	inv := load(t, e, id)
	if inv.Transmission == nil || inv.Transmission.State != want {
		t.Fatalf("transmission %+v, want %s", inv.Transmission, want)
	}
	return inv
}

func pay(t *testing.T, e *testenv.Env, id string, cents int64, date string) {
	t.Helper()
	_, err := e.Payments.Record(testenv.As(testenv.Treasurer), payment.Input{SiteID: "paris", Date: date, Method: "transfer", Incoming: true,
		AmountCents: cents, Allocations: []payment.Allocation{{Kind: payment.KindInvoice, ID: id, AmountCents: cents}}})
	if err != nil {
		t.Fatal(err)
	}
}

// services issues an invoice of services: its payments are declared.
func services(t *testing.T, e *testenv.Env, customer string) invoice.Invoice {
	t.Helper()
	ctx := testenv.As(testenv.Treasurer)
	inv, err := e.Invoices.Prepare(ctx, invoice.Input{SiteID: "paris", CustomerID: customer, OperationCategory: "services",
		Lines: []money.Line{testenv.Line("Découpe", 1, 10000, 2000), testenv.Line("Livre", 1, 1001, 550)}})
	if err == nil {
		inv, err = e.Invoices.Create(ctx, inv)
	}
	if err == nil {
		inv, err = e.Invoices.Issue(ctx, inv)
	}
	if err != nil {
		t.Fatal(err)
	}
	return inv
}

func TestSendInvoice(t *testing.T) {
	e := testenv.New(t)
	inv := services(t, e, e.Company(t).ID)
	expectState(t, e, inv.ID, invoice.TransmissionPending)
	pay(t, e, inv.ID, 5000, "2026-10-08")
	run(t, e)
	expectState(t, e, inv.ID, invoice.TransmissionSent)
	if len(e.Platform.Sent) != 1 { // the payment waits for the invoice
		t.Fatalf("%d files sent", len(e.Platform.Sent))
	}
	f := e.Platform.Sent[0]
	if got, err := inbound.Parse(f.Data); err != nil || got.Number != inv.Number || f.Rule != afnor.RuleB2B || f.Syntax != afnor.SyntaxFacturX {
		t.Fatalf("file %+v %v", f.Name, err)
	}

	e.Clock.Advance(time.Hour)
	e.Platform.Acknowledge(afnor.AckOk)
	run(t, e)
	expectState(t, e, inv.ID, invoice.TransmissionAccepted)
	e.Clock.Advance(time.Hour)
	run(t, e)
	pay(t, e, inv.ID, inv.Totals.GrossCents-5000, "2026-10-09")
	run(t, e)
	if len(e.Platform.Sent) != 3 {
		t.Fatalf("%d files sent", len(e.Platform.Sent))
	}
	first, second := string(e.Platform.Sent[1].Data), string(e.Platform.Sent[2].Data)
	if !strings.Contains(first, "20261008000000") || !strings.Contains(first, `schemeID="0225">987654321<`) || !strings.Contains(first, "PPF") ||
		!strings.Contains(first, ">45.96<") || !strings.Contains(first, ">4.04<") || !strings.Contains(second, ">74.04<") || !strings.Contains(second, ">6.52<") {
		t.Errorf("payments\n%s\n%s", first, second)
	}
	got := load(t, e, inv.ID)
	if ev := got.Transmission.Events; len(ev) != 2 || ev[0].Code != cdar.StatusCollected || !ev[0].Outgoing {
		t.Errorf("events %+v", ev)
	}

	// The buyer answers; reading the message again changes nothing.
	msg := cdar.XML(cdar.Message{ID: "B1", Number: inv.Number, SellerSIREN: "123456789", Event: cdar.Event{Code: cdar.StatusApproved, At: e.Clock.Now()}})
	e.Platform.Receive(afnor.TypeCustomerInvoiceLC, afnor.SyntaxCDAR, msg, nil)
	e.Platform.Receive(afnor.TypeCustomerInvoiceLC, afnor.SyntaxCDAR, msg, nil)
	e.Platform.Receive(afnor.TypeCustomerInvoiceLC, afnor.SyntaxCDAR, []byte("<x/>"), nil)
	run(t, e)
	got = load(t, e, inv.ID)
	if ev := got.Transmission.Events; len(ev) != 3 || ev[2].Code != cdar.StatusApproved || ev[2].Outgoing {
		t.Errorf("events %+v", ev)
	}
	run(t, e)
	if again := load(t, e, inv.ID); again.Version != got.Version {
		t.Error("nothing new, but the invoice changed")
	}
	st, err := e.EInvoicing.Status(t.Context())
	if err != nil || !st.Configured || !st.Healthy || st.Pending != 0 || st.Rejected != 0 {
		t.Errorf("status %+v %v", st, err)
	}
}

func TestLostAnswer(t *testing.T) {
	e := testenv.New(t)
	inv := services(t, e, e.Individual(t).ID)
	e.Platform.LoseAnswer = true
	if _, err := e.EInvoicing.Run(testenv.Service()); err == nil {
		t.Fatal("the failure must be reported")
	}
	if st, _ := e.EInvoicing.Status(t.Context()); st.Healthy || st.Pending != 0 && st.Pending != 1 {
		t.Errorf("status %+v", st)
	}
	e.Platform.LoseAnswer = false
	e.Clock.Advance(time.Hour)
	run(t, e)
	expectState(t, e, inv.ID, invoice.TransmissionSent)
	if len(e.Platform.Sent) != 1 || e.Platform.Sent[0].Rule != afnor.RuleB2C {
		t.Fatalf("sent %d times", len(e.Platform.Sent))
	}
}

func TestRejected(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.As(testenv.Treasurer)
	inv := services(t, e, e.Company(t).ID)
	e.Platform.SubmitErr = &afnor.Error{Status: 422, Code: "INVALID", Message: "schema"}
	run(t, e)
	got := expectState(t, e, inv.ID, invoice.TransmissionRejected)
	if len(got.Transmission.Reasons) != 1 || got.Transmission.Reasons[0].Code != "INVALID" {
		t.Fatalf("reasons %+v", got.Transmission.Reasons)
	}
	pay(t, e, inv.ID, 1000, "2026-10-08")
	e.Platform.SubmitErr = nil
	if _, err := e.Invoices.Transmit(ctx, load(t, e, inv.ID)); err != nil {
		t.Fatal(err)
	}
	run(t, e)
	e.Clock.Advance(time.Hour)
	e.Platform.Acknowledge(afnor.AckError, afnor.Detail{ReasonCode: "REJ", ReasonMessage: "why"})
	run(t, e)
	got = expectState(t, e, inv.ID, invoice.TransmissionRejected)
	if got.Transmission.Reasons[0].Message != "why" {
		t.Errorf("reasons %+v", got.Transmission.Reasons)
	}
	if _, err := e.Invoices.Transmit(ctx, got); err != nil {
		t.Fatal(err)
	}
	run(t, e)
	e.Clock.Advance(time.Hour)
	e.Platform.Acknowledge(afnor.AckOk)
	run(t, e)
	e.Clock.Advance(time.Hour)
	run(t, e)
	if n := len(e.Platform.Sent); n != 3 || e.Platform.Sent[2].Syntax != afnor.SyntaxCDAR { // the payment made meanwhile
		t.Errorf("%d files sent", n)
	}
	if _, err := e.Invoices.Transmit(ctx, load(t, e, inv.ID)); code(err) != "not_transmittable" {
		t.Errorf("accepted invoice sent again: %v", err)
	}
	// The platform of the buyer rejects it afterwards.
	e.Platform.Receive(afnor.TypeCustomerInvoiceLC, afnor.SyntaxCDAR, cdar.XML(cdar.Message{ID: "R", Number: inv.Number,
		Event: cdar.Event{Code: cdar.StatusRejected, At: e.Clock.Now(), Reason: "DEST_ERR"}}), nil)
	run(t, e)
	expectState(t, e, inv.ID, invoice.TransmissionRejected)
}

func TestWithoutPlatform(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.As(testenv.Treasurer)
	e.EInvoicing.Client = nil
	inv := services(t, e, e.Company(t).ID)
	pay(t, e, inv.ID, 1000, "2026-10-08")
	inv = expectState(t, e, inv.ID, invoice.TransmissionOff)
	if _, err := e.Invoices.Transmit(ctx, inv); code(err) != "platform_not_configured" {
		t.Errorf("transmit: %v", err)
	}
	run(t, e)
	e.EInvoicing.Client = e.Platform
	if _, err := e.Invoices.Transmit(ctx, inv); err != nil {
		t.Fatal(err)
	}
	if n, _ := e.Store.PlatformMessages.CountDocuments(ctx, bson.D{}); n != 2 { // with the payment already received
		t.Errorf("%d messages", n)
	}
	e.Platform.Err = errors.New("down")
	if _, err := e.EInvoicing.Run(testenv.Service()); err == nil {
		t.Error("outage hidden")
	}
	e.Files.FailContent = true
	e.Platform.Err = nil
	e.Clock.Advance(24 * time.Hour)
	if _, err := e.EInvoicing.Run(testenv.Service()); err == nil || len(e.Platform.Sent) != 0 {
		t.Error("only the archived file may be sent")
	}
}

func received(t *testing.T, e *testenv.Env) []einvoice.Received {
	t.Helper()
	l, err := e.EInvoicing.List(t.Context(), einvoice.Filter{}, "", 20)
	if err != nil {
		t.Fatal(err)
	}
	return l
}

func TestReceive(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.As(testenv.Treasurer)
	sup := e.Supplier(t, "ACME", "98765432100018")
	var err error
	e.Platform.Receive(afnor.TypeSupplierInvoice, afnor.SyntaxCII, testenv.SupplierCII("S1"), []byte("%PDF-1.7 view"))
	run(t, e)
	run(t, e)
	l := received(t, e)
	if len(l) != 1 {
		t.Fatalf("%d invoices", len(l))
	}
	r := l[0]
	if r.Invoice.Number != "S1" || r.SupplierID != sup.ID || r.FileID == "" || r.ReadableID == "" || r.Status != einvoice.StatusReceived || !r.Open() {
		t.Fatalf("%+v", r)
	}
	if u := e.Files.Uploads; len(u) != 2 || u[0].Name != "S1.xml" || u[1].Name != "S1.pdf" || u[0].Owner != r.ARN().String() {
		t.Errorf("files %+v", u)
	}
	for q, want := range map[string]int{"s1": 1, "acme": 1, "zzz": 0} {
		if l, err := e.EInvoicing.List(ctx, einvoice.Filter{Query: q, Statuses: []string{"received"}}, "", 5); err != nil || len(l) != want {
			t.Errorf("search %s: %d %v", q, len(l), err)
		}
	}

	for _, in := range []einvoice.Decision{{}, {Status: "refused"}, {Status: "disputed", Reason: "AUTRE"}, {Status: "approved", Reason: "DOUBLON"},
		{Status: "refused", Reason: "DOUBLON", Message: strings.Repeat("a", 501)}} {
		if _, err := e.EInvoicing.Decide(ctx, r, in); code(err) != "validation_failed" {
			t.Errorf("%+v: %v", in, err)
		}
	}
	if r, err = e.EInvoicing.Decide(ctx, r, einvoice.Decision{Status: "disputed", Reason: "AUTRE", Message: "Prix"}); err != nil {
		t.Fatal(err)
	}
	if r, err = e.EInvoicing.Decide(ctx, r, einvoice.Decision{Status: "refused", Reason: "DOUBLON"}); err != nil {
		t.Fatal(err)
	}
	if _, err := e.EInvoicing.Decide(ctx, r, einvoice.Decision{Status: "approved"}); code(err) != "invalid_transition" {
		t.Errorf("refused, then approved: %v", err)
	}
	if len(e.Audits(t, "finance.received_invoice.dispute")) != 1 || len(e.Audits(t, "finance.received_invoice.refuse")) != 1 {
		t.Error("audit")
	}
	run(t, e)
	if s := e.Platform.Sent; len(s) != 2 || !strings.Contains(string(s[1].Data), "PPF") || strings.Contains(string(s[0].Data), "PPF") ||
		!strings.Contains(string(s[0].Data), `schemeID="0225">987654321<`) {
		t.Fatalf("answers %+v", s)
	}
	e.Clock.Advance(time.Hour)
	e.Platform.Acknowledge(afnor.AckError, afnor.Detail{ReasonCode: "X"})
	run(t, e)
	if r, err = e.EInvoicing.Load(ctx, r.ID); err != nil || len(r.Events) != 2 || len(r.Problems) != 1 {
		t.Errorf("%+v %v", r, err)
	}
	// A platform rejects the invoice for its seller.
	e.Platform.Receive(afnor.TypeSupplierInvoiceLC, afnor.SyntaxCDAR, cdar.XML(cdar.Message{ID: "Z", Number: "S1", SellerSIREN: "987654321",
		Event: cdar.Event{Code: cdar.StatusRejected, At: e.Clock.Now()}}), nil)
	run(t, e)
	if r, _ = e.EInvoicing.Load(ctx, r.ID); r.Status != einvoice.StatusRejected || r.Open() || r.Attachable() {
		t.Errorf("%+v", r)
	}
}

func TestReceiveUnreadable(t *testing.T) {
	e := testenv.New(t)
	e.Platform.Receive(afnor.TypeSupplierInvoice, afnor.SyntaxCII, []byte("<a/>"), nil)
	e.Platform.Receive(afnor.TypeSupplierInvoice, afnor.SyntaxCII, nil, nil) // no file at all
	e.Files.Fail = true
	if _, err := e.EInvoicing.Run(testenv.Service()); err == nil || len(received(t, e)) != 0 {
		t.Fatal("an outage of files must be tried again")
	}
	e.Files.Fail = false
	run(t, e)
	l := received(t, e)
	if len(l) != 1 || !l[0].Unreadable || l[0].FileID == "" || l[0].Open() || l[0].Attachable() {
		t.Fatalf("%+v", l)
	}
}

func TestAttach(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.As(testenv.Treasurer)
	other := e.Supplier(t, "Autre", "11122233300011")
	bois := e.Supplier(t, "Bois", "98765432100018")
	p, err := e.Purchases.Prepare(ctx, purchase.Input{SiteID: "paris", SupplierID: bois.ID, Title: "Bois", Lines: []purchase.Line{{Description: "Planche", Quantity: 1000, UnitPriceCents: 100, VATRateBP: 2000}}})
	if err == nil {
		p, err = e.Purchases.Create(ctx, p)
	}
	for _, to := range []string{purchase.StatusApproved, purchase.StatusOrdered} {
		if err == nil {
			p, err = e.Purchases.Move(ctx, p, to, purchase.Decision{})
		}
	}
	if err != nil {
		t.Fatal(err)
	}
	e.Platform.Receive(afnor.TypeSupplierInvoice, afnor.SyntaxUBL, testenv.SupplierUBL("U1", false), nil)
	e.Platform.Receive(afnor.TypeSupplierInvoice, afnor.SyntaxUBL, testenv.SupplierUBL("U2", true), nil)
	run(t, e)
	var inv, credit einvoice.Received
	for _, r := range received(t, e) {
		if r.CreditNote {
			credit = r
		} else {
			inv = r
		}
	}
	if _, err := e.EInvoicing.Attach(ctx, credit, p); code(err) != "not_attachable" {
		t.Errorf("credit note: %v", err)
	}
	if _, err := e.EInvoicing.Attach(ctx, inv, p); code(err) != "purchase_not_ready" {
		t.Errorf("purchase not received yet: %v", err)
	}
	if p, err = e.Purchases.Receive(ctx, p, purchase.ReceiveInput{}); err != nil {
		t.Fatal(err)
	}
	wrong := p
	wrong.SupplierID = other.ID
	if _, err := e.EInvoicing.Attach(ctx, inv, wrong); code(err) != "supplier_mismatch" {
		t.Errorf("another supplier: %v", err)
	}
	e.Files.FailContent = true
	if _, err := e.EInvoicing.Attach(ctx, inv, p); err == nil {
		t.Error("attached without its file")
	}
	e.Files.FailContent = false
	got, err := e.EInvoicing.Attach(ctx, inv, p)
	if err != nil || got.PurchaseID != p.ID {
		t.Fatalf("%+v %v", got, err)
	}
	stored, found, err := mongox.Get[purchase.Purchase](ctx, e.Store.Purchases, mongox.ByID(p.ID))
	last := e.Files.Uploads[len(e.Files.Uploads)-1]
	if err != nil || !found || stored.Status != purchase.StatusInvoiced || last.Owner != p.ARN().String() {
		t.Errorf("purchase %+v %v", stored, err)
	}
	if got, _ = e.EInvoicing.Load(ctx, got.ID); got.PurchaseID != p.ID || got.Attachable() {
		t.Errorf("%+v", got)
	}
	if _, err := e.EInvoicing.Decide(ctx, got, einvoice.Decision{Status: "refused", Reason: "DOUBLON"}); code(err) != "invalid_transition" {
		t.Errorf("booked, then refused: %v", err)
	}
}
