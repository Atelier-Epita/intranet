package invoice_test

import (
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/pkg/signing"
	"github.com/Atelier-Epita/intranet/services/finance/internal/esign"
	"github.com/Atelier-Epita/intranet/services/finance/internal/invoice"
	"github.com/Atelier-Epita/intranet/services/finance/internal/testenv"
)

func TestInvoiceSignature(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.As(testenv.Treasurer)
	c := e.Individual(t)
	if _, err := e.Invoices.RequestSignature(ctx, e.Draft(t, c.ID, ""), esign.Input{}); problem.From(err).Code != "invoice_not_issued" {
		t.Fatalf("sign a draft: %v", err)
	}
	inv := e.Issued(t, c.ID)
	original := *inv.PDF
	inv, err := e.Invoices.RequestSignature(ctx, inv, esign.Input{AtelierName: "Grace Hopper"})
	if err != nil || inv.Signing == nil || inv.Status != invoice.StatusIssued {
		t.Fatalf("request %v %+v", err, inv)
	}
	env, req := e.Signatures.Last()
	if len(req.Signers) != 2 || req.Signers[0].Name != "Grace Hopper" || req.Signers[1].Name != "Élodie Martin" {
		t.Fatalf("signers %+v", req.Signers)
	}
	if a, b := req.Signers[0].Fields[0], req.Signers[1].Fields[0]; a.X+a.Width > b.X || b.X+b.Width > 100 {
		t.Fatalf("zones overlap %+v %+v", a, b)
	}
	if _, err := e.Invoices.RequestSignature(ctx, inv, esign.Input{}); problem.From(err).Code != "signature_requested" {
		t.Fatalf("second request: %v", err)
	}

	// A payment recorded meanwhile is kept, and the legal document does not change.
	if _, _, err := e.Invoices.ApplyPayment(ctx, inv.ID, 100); err != nil {
		t.Fatal(err)
	}
	done := e.Signatures.Close(env.ID, signing.StatusCompleted)
	for range 2 {
		if err := e.Invoices.Apply(testenv.Service(), done); err != nil {
			t.Fatal(err)
		}
	}
	inv, err = e.Invoices.Load(ctx, inv.ID)
	if err != nil || inv.Signature == nil || inv.Signature.FileID != done.SignedFileID || inv.Signing != nil || inv.PaidCents != 100 ||
		inv.Status != invoice.StatusPartiallyPaid || inv.PDF.FileID != original.FileID || inv.PDF.SHA256 != original.SHA256 {
		t.Fatalf("signed %v %+v", err, inv)
	}
	if len(e.Published(t, "finance.invoice.v1", invoice.EventSigned)) != 1 {
		t.Fatal("signature published once")
	}
}

func TestInvoiceSignatureNotCompleted(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.As(testenv.Treasurer)
	inv := e.Issued(t, e.Company(t).ID)
	if _, err := e.Invoices.WithdrawSignature(ctx, inv); problem.From(err).Code != "signature_not_requested" {
		t.Fatalf("nothing to withdraw: %v", err)
	}
	inv, err := e.Invoices.RequestSignature(ctx, inv, esign.Input{})
	if err != nil {
		t.Fatal(err)
	}
	if inv, err = e.Invoices.WithdrawSignature(ctx, inv); err != nil || inv.Signing != nil || !inv.Signable() {
		t.Fatalf("withdraw %v %+v", err, inv)
	}
	if inv, err = e.Invoices.RequestSignature(ctx, inv, esign.Input{}); err != nil {
		t.Fatalf("request again: %v", err)
	}
	env, _ := e.Signatures.Last()
	e.Signatures.Close(env.ID, signing.StatusRejected)
	if inv, err = e.Invoices.RefreshSignature(ctx, inv); err != nil || inv.Signing != nil || inv.Signature != nil || inv.Status != invoice.StatusIssued {
		t.Fatalf("refused %v %+v", err, inv)
	}
	e.Signatures.SetDown(true)
	if _, err := e.Invoices.RequestSignature(ctx, inv, esign.Input{}); problem.From(err).Code != "signature_unavailable" {
		t.Fatalf("provider down: %v", err)
	}
	for _, owner := range []string{"bad", "atl:finance:paris:invoice/01JZZZZZZZZZZZZZZZZZZZZZZZ", inv.ARN().String()} {
		if err := e.Invoices.Apply(ctx, signing.Envelope{ID: "x", Owner: owner, Status: signing.StatusCompleted}); err != nil {
			t.Errorf("%s: %v", owner, err)
		}
	}
}
