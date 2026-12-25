package sheet_test

import (
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/signing"
	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/sheet"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/testenv"
)

func TestRequestSignature(t *testing.T) {
	e := testenv.New(t)
	ctx := testkit.As(testenv.Admin)
	sh, err := e.Sheets.Create(ctx, e.MemberInput(e.Items(2)...))
	if err != nil {
		t.Fatal(err)
	}
	if sh, err = e.Sheets.RequestSignature(ctx, sh.ID); err != nil || sh.Status != sheet.StatusSigning || sh.Signing.RequestedBy != testenv.Admin {
		t.Fatalf("request %+v %v", sh, err)
	}
	_, req := e.Upstream.Envelope(sh.Signing.EnvelopeID)
	if !strings.HasPrefix(req.Owner, sh.ARN().String()+"/signature/") || req.Kind != sheet.EnvelopeKind || req.Language != "fr" ||
		!strings.HasPrefix(string(req.Document), "%PDF-") || req.Signers[0].Name != "Ada Lovelace" || req.Signers[0].Email != "" ||
		len(req.Signers[0].Fields) != 2 || req.RedirectURL != "https://intranet.example.org/signed?sheet="+sh.ID || len(req.Parents) != 1 {
		t.Fatalf("envelope request %+v", req)
	}
	s, err := e.Sheets.Session(ctx, sh)
	if err != nil || s.Token != "tok-"+sh.Signing.EnvelopeID || !strings.HasPrefix(s.QR, "data:image/png;base64,") {
		t.Fatalf("session %+v %v", s, err)
	}
	if v := e.Sheets.View(ctx, sh); v.Signing == nil || v.Signature != nil {
		t.Fatalf("view %+v", v)
	}
}

func TestSignatureDeclined(t *testing.T) {
	e := testenv.New(t)
	ctx := testkit.As(testenv.Admin)
	for _, status := range []string{signing.StatusRejected, signing.StatusCancelled} {
		sh, err := e.Sheets.Create(ctx, e.MemberInput(e.Items(1)...))
		if err != nil {
			t.Fatal(err)
		}
		sh, _ = e.Sheets.RequestSignature(ctx, sh.ID)
		envID := sh.Signing.EnvelopeID
		env := e.Upstream.CloseEnvelope(envID, status)
		if _, err := e.Sheets.Session(ctx, sh); code(err) != "signature_closed" {
			t.Fatalf("session of closed envelope: %v", err)
		}
		if sh, err = e.Sheets.Apply(testenv.Service(), env); err != nil || sh.Status != sheet.StatusDraft || sh.Signing != nil {
			t.Fatalf("%s: %+v %v", status, sh, err)
		}
		if same, err := e.Sheets.Apply(testenv.Service(), env); err != nil || same.Version != sh.Version {
			t.Fatal("replayed event applied twice")
		}
		want := []string{sheet.EventCreated, sheet.EventSignRequested, sheet.EventSignDeclined}
		if got := e.Events(t, sh.ID); !slices.Equal(got, want) {
			t.Fatalf("events %v", got)
		}
	}
}

func TestSigningEdgeCases(t *testing.T) {
	e := testenv.New(t)
	ctx := testkit.As(testenv.Admin)
	svc := testenv.Service()
	sh, _ := e.Sheets.Create(ctx, e.MemberInput(e.Items(1)...))
	if _, err := e.Sheets.Session(ctx, sh); code(err) != "sheet_not_signing" {
		t.Fatalf("session of draft: %v", err)
	}
	if _, err := e.Sheets.Withdraw(ctx, sh.ID); code(err) != "sheet_not_signing" {
		t.Fatalf("withdraw draft: %v", err)
	}
	if same, err := e.Sheets.Refresh(ctx, sh.ID); err != nil || same.Status != sheet.StatusDraft {
		t.Fatalf("refresh draft %v", err)
	}
	for _, owner := range []string{"", "atl:files:paris:file/x", "atl:borrowing:lyon:sheet/" + sh.ID, "atl:borrowing:paris:sheet/01JZZZZZZZZZZZZZZZZZZZZZZZ"} {
		if _, err := e.Sheets.Apply(svc, signing.Envelope{ID: "x", Owner: owner, Status: signing.StatusCompleted}); err != nil {
			t.Fatalf("foreign owner %q: %v", owner, err)
		}
	}
	sh, _ = e.Sheets.RequestSignature(ctx, sh.ID)
	stale := signing.Envelope{ID: "other", Owner: sh.ARN().String(), Status: signing.StatusCompleted}
	if same, err := e.Sheets.Apply(svc, stale); err != nil || same.Status != sheet.StatusSigning {
		t.Fatalf("stale envelope applied: %v", err)
	}
	broken := signing.Envelope{ID: sh.Signing.EnvelopeID, Owner: sh.ARN().String(), Status: signing.StatusCompleted}
	if _, err := e.Sheets.Apply(svc, broken); err == nil {
		t.Fatal("completed envelope without document accepted")
	}
	e.Upstream.Force("/internal/v1/envelopes", http.StatusServiceUnavailable)
	if _, err := e.Sheets.Refresh(ctx, sh.ID); code(err) != "signature_unavailable" {
		t.Fatalf("refresh during outage: %v", err)
	}
	e.Upstream.Force("/internal/v1/envelopes", http.StatusNotFound)
	if sh, err := e.Sheets.Refresh(ctx, sh.ID); err != nil || sh.Status != sheet.StatusDraft {
		t.Fatalf("refresh of deleted envelope %+v %v", sh, err)
	}
	e.Upstream.Force("/internal/v1/envelopes", 0)

	// Cancelling a sheet awaiting signature cancels its envelope.
	sh, _ = e.Sheets.RequestSignature(ctx, sh.ID)
	if sh, err := e.Sheets.Cancel(ctx, sh.ID); err != nil || sh.Status != sheet.StatusCancelled {
		t.Fatalf("cancel %v", err)
	}
	if env, _ := e.Upstream.Envelope(sh.Signing.EnvelopeID); env.Status != signing.StatusCancelled {
		t.Fatalf("envelope %s", env.Status)
	}
}

func TestSignatureUnavailable(t *testing.T) {
	e := testenv.New(t)
	ctx := testkit.As(testenv.Admin)
	sh, _ := e.Sheets.Create(ctx, e.MemberInput(e.Items(1)...))
	e.Sheets.Signatures = signing.New("", "borrowing", nil)
	if _, err := e.Sheets.RequestSignature(ctx, sh.ID); code(err) != "signature_unavailable" {
		t.Fatalf("without signer: %v", err)
	}
	if sh, _ = e.Sheets.Load(ctx, sh.ID); sh.Status != sheet.StatusDraft {
		t.Fatalf("status %s", sh.Status)
	}
}

// TestWithdraw puts the sheet back in draft even when the signatures service is down.
func TestWithdraw(t *testing.T) {
	e := testenv.New(t)
	ctx := testkit.As(testenv.Admin)
	sh, _ := e.Sheets.Create(ctx, e.MemberInput(e.Items(1)...))
	sh, err := e.Sheets.RequestSignature(ctx, sh.ID)
	if err != nil {
		t.Fatal(err)
	}
	env, _ := e.Upstream.Envelope(sh.Signing.EnvelopeID)
	if same, err := e.Sheets.Apply(testenv.Service(), env); err != nil || same.Version != sh.Version {
		t.Fatalf("pending envelope applied: %v", err)
	}
	e.Upstream.Force("/internal/v1/envelopes", http.StatusServiceUnavailable)
	if _, err := e.Sheets.Session(ctx, sh); code(err) != "signature_unavailable" {
		t.Fatalf("session during outage: %v", err)
	}
	if sh, err = e.Sheets.Withdraw(ctx, sh.ID); err != nil || sh.Status != sheet.StatusDraft || sh.Signing != nil {
		t.Fatalf("withdraw %+v %v", sh, err)
	}
	evs := e.Published(t, "borrowing.sheet.v1", sheet.EventSignDeclined)
	if len(evs) != 1 || data(t, evs[0].Data)["reason"] != sheet.ReasonWithdrawn {
		t.Fatalf("events %+v", evs)
	}
	// The envelope left open is ignored if it is signed later.
	signed := e.Upstream.CloseEnvelope(env.ID, signing.StatusCompleted)
	if same, err := e.Sheets.Apply(testenv.Service(), signed); err != nil || same.Status != sheet.StatusDraft {
		t.Fatalf("withdrawn signature applied: %s %v", same.Status, err)
	}
}

// TestSignatureNeedsIdentity refuses an external borrower without a photo of their ID.
func TestSignatureNeedsIdentity(t *testing.T) {
	e := testenv.New(t)
	ctx := testkit.As(testenv.Admin)
	p, err := e.Persons.Create(ctx, testenv.PersonInput(), nil)
	if err != nil {
		t.Fatal(err)
	}
	sh, err := e.Sheets.Create(ctx, e.ExternalInput(p.ID, e.Items(1)...))
	if err != nil {
		t.Fatal(err)
	}
	if _, err = e.Sheets.RequestSignature(ctx, sh.ID); code(err) != "identity_photo_required" {
		t.Fatalf("got %v", err)
	}
}
