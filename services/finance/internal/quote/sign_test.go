package quote_test

import (
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/signing"
	"github.com/Atelier-Epita/intranet/services/finance/internal/esign"
	"github.com/Atelier-Epita/intranet/services/finance/internal/money"
	"github.com/Atelier-Epita/intranet/services/finance/internal/quote"
	"github.com/Atelier-Epita/intranet/services/finance/internal/testenv"
)

// sent returns a sent quote.
func sent(t *testing.T, e *testenv.Env) quote.Quote {
	t.Helper()
	ctx := testenv.As(testenv.Treasurer)
	q, err := e.Quotes.Prepare(ctx, quote.Input{SiteID: "paris", CustomerID: e.Company(t).ID, ValidUntil: "2026-10-10",
		Lines: []money.Line{testenv.Line("Table", 1, 10000, 2000)}})
	if err == nil {
		q, err = e.Quotes.Create(ctx, q)
	}
	if err == nil {
		q, err = e.Quotes.ChangeStatus(ctx, q, quote.StatusSent)
	}
	if err != nil {
		t.Fatal(err)
	}
	return q
}

func requested(t *testing.T, e *testenv.Env) quote.Quote {
	t.Helper()
	q, err := e.Quotes.RequestSignature(testenv.As(testenv.Treasurer), sent(t, e), esign.Input{CustomerName: " Ada Lovelace "})
	if err != nil || q.Signing == nil || q.Status != quote.StatusSent {
		t.Fatalf("request %v %+v", err, q)
	}
	return q
}

func TestSignature(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.As(testenv.Treasurer)
	q := requested(t, e)
	env, req := e.Signatures.Last()
	if req.Owner != q.ARN().String() || req.Kind != quote.EnvelopeKind || len(req.Signers) != 1 || req.Signers[0].Name != "Ada Lovelace" ||
		req.RedirectURL == "" || req.Signers[0].Fields[0].Type != signing.FieldSignature {
		t.Fatalf("envelope %+v", req)
	}
	if _, err := e.Quotes.RequestSignature(ctx, q, esign.Input{}); code(err) != "signature_requested" {
		t.Fatalf("second request: %v", err)
	}
	if got, err := e.Quotes.RefreshSignature(ctx, q); err != nil || got.Status != quote.StatusSent || got.Signing == nil {
		t.Fatalf("refresh while pending: %v %+v", err, got)
	}
	done := e.Signatures.Close(env.ID, signing.StatusCompleted)
	for range 2 { // events may be delivered twice
		if err := e.Quotes.Apply(testenv.Service(), done); err != nil {
			t.Fatal(err)
		}
	}
	q, err := e.Quotes.Load(ctx, q.ID)
	if err != nil || q.Status != quote.StatusSigned || q.Signing != nil || q.Signature == nil || q.Signature.FileID != done.SignedFileID {
		t.Fatalf("signed %v %+v", err, q)
	}
	if len(e.Audits(t, "finance.quote.sign")) != 1 {
		t.Fatal("signature audited once")
	}
}

func TestSignatureNotCompleted(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.As(testenv.Treasurer)
	q := requested(t, e)
	env, _ := e.Signatures.Last()
	if err := e.Quotes.Apply(ctx, e.Signatures.Close(env.ID, signing.StatusRejected)); err != nil {
		t.Fatal(err)
	}
	if q, _ = e.Quotes.Load(ctx, q.ID); q.Status != quote.StatusRefused || q.Signing != nil {
		t.Fatalf("refused %+v", q)
	}

	q = requested(t, e)
	env, _ = e.Signatures.Last()
	q, err := e.Quotes.WithdrawSignature(ctx, q)
	if err != nil || q.Status != quote.StatusSent || q.Signing != nil || e.Signatures.Get(env.ID).Status != signing.StatusCancelled {
		t.Fatalf("withdraw %v %+v", err, q)
	}
	if _, err := e.Quotes.WithdrawSignature(ctx, q); code(err) != "signature_not_requested" {
		t.Fatalf("withdraw twice: %v", err)
	}
	for _, owner := range []string{"bad", "atl:borrowing:paris:quote/x", "atl:finance:paris:quote/01JZZZZZZZZZZZZZZZZZZZZZZZ", q.ARN().String()} {
		if err := e.Quotes.Apply(ctx, signing.Envelope{ID: "other", Owner: owner, Status: signing.StatusCompleted}); err != nil {
			t.Errorf("%s: %v", owner, err)
		}
	}
	draft, _ := e.Quotes.ChangeStatus(ctx, q, quote.StatusDraft)
	if _, err := e.Quotes.RequestSignature(ctx, draft, esign.Input{}); code(err) != "quote_not_sent" {
		t.Fatalf("sign a draft: %v", err)
	}
}

// A quote leaves "sent" only once its customer can no longer sign it.
func TestStatusChangeClosesRequest(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.As(testenv.Treasurer)
	q := requested(t, e)
	e.Signatures.SetDown(true)
	if _, err := e.Quotes.ChangeStatus(ctx, q, quote.StatusDraft); code(err) != "signature_unavailable" {
		t.Fatalf("provider down: %v", err)
	}
	e.Signatures.SetDown(false)
	env, _ := e.Signatures.Last()
	moved, err := e.Quotes.ChangeStatus(ctx, q, quote.StatusDraft)
	if err != nil || moved.Signing != nil || e.Signatures.Get(env.ID).Status != signing.StatusCancelled {
		t.Fatalf("back to draft: %v %+v", err, moved)
	}

	// Signed just before it expires: the signature wins.
	q = requested(t, e)
	env, _ = e.Signatures.Last()
	e.Signatures.Close(env.ID, signing.StatusCompleted)
	e.Clock.Set(e.Clock.Now().Add(5 * 24 * time.Hour))
	if n, err := e.Quotes.ExpireDue(testenv.Service()); err != nil || n != 0 {
		t.Fatalf("expired %d %v", n, err)
	}
	if q, _ = e.Quotes.Load(ctx, q.ID); q.Status != quote.StatusSigned {
		t.Fatalf("status %s", q.Status)
	}
}

func TestMigrateAccepted(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.As(testenv.Treasurer)
	q := sent(t, e)
	if _, err := e.Store.Quotes.UpdateOne(ctx, bson.D{{Key: "_id", Value: q.ID}}, bson.D{{Key: "$set", Value: bson.D{{Key: "status", Value: "accepted"}}}}); err != nil {
		t.Fatal(err)
	}
	for _, want := range []int64{1, 0} {
		if n, err := e.Quotes.MigrateAccepted(ctx); err != nil || n != want {
			t.Fatalf("migrated %d %v, want %d", n, err, want)
		}
	}
	if q, _ = e.Quotes.Load(ctx, q.ID); q.Status != quote.StatusSigned {
		t.Fatalf("status %s", q.Status)
	}
}
