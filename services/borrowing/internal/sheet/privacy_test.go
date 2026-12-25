package sheet_test

import (
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/pkg/signing"
	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/sheet"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/testenv"
)

// TestBorrowerExists takes the name from the members service, which hides erased members.
func TestBorrowerExists(t *testing.T) {
	e := testenv.New(t)
	ctx := testkit.As(testenv.Other)
	sh, err := e.Sheets.Create(ctx, e.MemberInput())
	if err != nil || e.Sheets.View(ctx, sh).Borrower.DisplayName != "Ada Lovelace" {
		t.Fatalf("name not from the directory: %v", err)
	}
	if tok, _ := e.Upstream.Token("members"); tok != "token-"+testenv.Other {
		t.Errorf("directory read as %q", tok)
	}
	delete(e.Upstream.Members, testenv.Member)
	if _, err := e.Sheets.EraseMember(testenv.Service(), testenv.Member); err != nil {
		t.Fatal(err)
	}
	if _, err := e.Sheets.Create(ctx, e.MemberInput()); problem.From(err).Fields["borrower.member_id"] != "not_found" {
		t.Fatalf("sheet of an erased member: %v", err)
	}
	if n, _ := e.DB.Collection("data_keys").CountDocuments(ctx, mongox.ByID(testenv.Member)); n != 0 {
		t.Error("key of an erased member created again")
	}
	e.Upstream.Force("/v1/members", 500)
	_, err = e.Sheets.Create(ctx, e.MemberInput())
	unavailable(t, "members down", err)
}

// TestSignedCopiesArchived keeps the signed copies five years after the end of each loan, whether or not the
// borrower was erased meanwhile.
func TestSignedCopiesArchived(t *testing.T) {
	e := testenv.New(t)
	ctx, job := testkit.As(testenv.Admin), testenv.Service()
	purge := func(want int) {
		t.Helper()
		if n, err := e.Sheets.PurgeSigned(job); n != want || err != nil {
			t.Fatalf("purged %d (want %d): %v", n, want, err)
		}
	}
	giveBack := func(sh sheet.Sheet) {
		t.Helper()
		if _, err := e.Sheets.Return(ctx, sh.ID, sheet.ReturnInput{ItemIDs: sh.ItemIDs}); err != nil {
			t.Fatal(err)
		}
	}
	copies := func(sh sheet.Sheet) int {
		n := 0
		for _, id := range []string{sh.Signature.FileID, sh.Signature.CertificateFileID} {
			if _, ok := e.Upstream.Files[id]; ok {
				n++
			}
		}
		return n
	}
	member := e.Ongoing(t, e.MemberInput(e.Items(1)...))
	in := e.MemberInput(e.Items(1)...)
	in.Borrower.MemberID = testenv.Other
	live := e.Ongoing(t, in)
	in.ItemIDs = e.Items(1)
	out := e.Ongoing(t, in)
	p := e.Person(t)
	external := e.Ongoing(t, e.ExternalInput(p.ID, e.Items(1)...))
	giveBack(member)
	giveBack(external)
	if done, err := e.Sheets.EraseMember(job, testenv.Member); !done || err != nil {
		t.Fatalf("erased %v %v", done, err)
	}
	purge(0)
	if got, err := e.Sheets.Load(ctx, member.ID); err != nil || !got.Borrower.Erased || got.Signature.FileID == "" || copies(member) != 2 {
		t.Fatalf("the evidence of an erased member is not kept: %+v %v", got.Signature, err)
	}

	e.Clock.Set(e.Clock.Now().AddDate(0, 1, 0))
	giveBack(live) // a month later: its own five years
	e.Clock.Set(e.Clock.Now().AddDate(testenv.SignedYears, -1, -1))
	if n, err := e.Persons.ShredDue(job); n > 1 || err != nil {
		t.Fatalf("shredded %d %v", n, err)
	}
	purge(0)
	e.Clock.Advance(24 * time.Hour)
	e.Upstream.Force("/v1/files", 500)
	if n, err := e.Sheets.PurgeSigned(job); n != 0 || err == nil {
		t.Fatalf("purge without files %d %v", n, err)
	}
	e.Upstream.Force("/v1/files", 0)
	delete(e.Upstream.Files, external.Signature.CertificateFileID) // already gone
	purge(2)
	purge(0)
	if copies(live) != 2 {
		t.Error("deleted before the end of its own delay")
	}
	e.Clock.Set(e.Clock.Now().AddDate(0, 1, 1))
	purge(1)
	if copies(out) != 2 {
		t.Error("signed copy of a loan in progress deleted")
	}
	for _, sh := range []sheet.Sheet{member, external, live} {
		got, err := e.Sheets.Load(ctx, sh.ID)
		if sig := e.Sheets.View(ctx, got).Signature; err != nil || copies(sh) != 0 || sig == nil || sig.FileID != "" || sig.CertificateFileID != "" {
			t.Errorf("signature %+v %v", sig, err)
		}
	}
	if len(e.Audits(t, "borrowing.sheet.delete_signed_copy")) != 3 {
		t.Error("deletions not audited")
	}
}

// TestSignedCopiesWithoutLoan deletes with the borrower the signed copies of a sheet cancelled before the checkout.
func TestSignedCopiesWithoutLoan(t *testing.T) {
	e := testenv.New(t)
	ctx, job := testkit.As(testenv.Admin), testenv.Service()
	sh, err := e.Sheets.Create(ctx, e.MemberInput(e.Items(1)...))
	if err != nil {
		t.Fatal(err)
	}
	if sh, err = e.Sheets.RequestSignature(ctx, sh.ID); err != nil {
		t.Fatal(err)
	}
	env := e.Upstream.CloseEnvelope(sh.Signing.EnvelopeID, signing.StatusCompleted)
	if _, err = e.Sheets.Apply(job, env); err != nil {
		t.Fatal(err)
	}
	if _, err = e.Sheets.Cancel(ctx, sh.ID); err != nil {
		t.Fatal(err)
	}
	if n, err := e.Sheets.PurgeSigned(job); n != 0 || err != nil {
		t.Fatalf("purged %d %v", n, err)
	}
	if _, err := e.Sheets.EraseMember(job, testenv.Member); err != nil {
		t.Fatal(err)
	}
	if n, err := e.Sheets.PurgeSigned(job); n != 1 || err != nil || len(e.Upstream.Files) != 0 {
		t.Fatalf("purged %d %v, %d files left", n, err, len(e.Upstream.Files))
	}
	e.Sheets.SignedYears = 0
	if _, err := e.Sheets.PurgeSigned(job); err == nil {
		t.Fatal("purge without retention")
	}
}

// TestSignedAfterErasure drops the copies of a request that could not be cancelled in time.
func TestSignedAfterErasure(t *testing.T) {
	e := testenv.New(t)
	ctx, job := testkit.As(testenv.Admin), testenv.Service()
	sh, err := e.Sheets.Create(ctx, e.MemberInput(e.Items(1)...))
	if err != nil {
		t.Fatal(err)
	}
	if sh, err = e.Sheets.RequestSignature(ctx, sh.ID); err != nil {
		t.Fatal(err)
	}
	e.Upstream.Force("/internal/v1/envelopes", 500)
	if done, err := e.Sheets.EraseMember(job, testenv.Member); !done || err != nil {
		t.Fatalf("erasure %v %v", done, err)
	}
	env := e.Upstream.CloseEnvelope(sh.Signing.EnvelopeID, signing.StatusCompleted)
	if _, err := e.Sheets.Apply(job, env); err != nil {
		t.Fatal(err)
	}
	if len(e.Upstream.Files) != 0 {
		t.Fatalf("%d signed copies left", len(e.Upstream.Files))
	}
}

// TestOlderSignatures still applies the envelopes owned by the sheet itself.
func TestOlderSignatures(t *testing.T) {
	e := testenv.New(t)
	ctx := testkit.As(testenv.Admin)
	sh, err := e.Sheets.Create(ctx, e.MemberInput(e.Items(1)...))
	if err != nil {
		t.Fatal(err)
	}
	if sh, err = e.Sheets.RequestSignature(ctx, sh.ID); err != nil {
		t.Fatal(err)
	}
	env := e.Upstream.CloseEnvelope(sh.Signing.EnvelopeID, signing.StatusCompleted)
	env.Owner = sh.ARN().String()
	if sh, err = e.Sheets.Apply(testenv.Service(), env); err != nil || sh.Status != sheet.StatusPending {
		t.Fatalf("%s %v", sh.Status, err)
	}
}

// TestCancelAbandoned ends the sheets nobody finishes, so that the identity retention starts again.
func TestCancelAbandoned(t *testing.T) {
	const maxAge = 14 * 24 * time.Hour
	e := testenv.New(t)
	ctx, job := testkit.As(testenv.Admin), testenv.Service()
	p := e.Person(t)
	create := func() sheet.Sheet {
		t.Helper()
		in := e.ExternalInput(p.ID, e.Items(1)...)
		in.DueAt = e.Clock.Now().Add(60 * 24 * time.Hour)
		sh, err := e.Sheets.Create(ctx, in)
		if err != nil {
			t.Fatal(err)
		}
		return sh
	}
	draft, waiting, signed := create(), create(), create()
	for _, sh := range []*sheet.Sheet{&waiting, &signed} {
		var err error
		if *sh, err = e.Sheets.RequestSignature(ctx, sh.ID); err != nil {
			t.Fatal(err)
		}
	}
	active := e.Ongoing(t, e.MemberInput(e.Items(1)...))
	e.Upstream.CloseEnvelope(signed.Signing.EnvelopeID, signing.StatusCompleted) // event missed
	run := func(want int) {
		t.Helper()
		if n, err := e.Sheets.CancelAbandoned(job, maxAge); n != want || err != nil {
			t.Fatalf("cancelled %d (want %d): %v", n, want, err)
		}
	}
	status := func(sh sheet.Sheet, want string) {
		t.Helper()
		if got, err := e.Sheets.Load(ctx, sh.ID); err != nil || got.Status != want {
			t.Errorf("sheet is %s, want %s: %v", got.Status, want, err)
		}
	}
	e.Clock.Advance(maxAge - time.Hour)
	run(0)
	e.Clock.Advance(2 * time.Hour)
	run(2)
	status(draft, sheet.StatusCancelled)
	status(waiting, sheet.StatusCancelled)
	status(signed, sheet.StatusPending)
	status(active, sheet.StatusOngoing)
	if env, _ := e.Upstream.Envelope(waiting.Signing.EnvelopeID); env.Status != signing.StatusCancelled {
		t.Errorf("envelope %s", env.Status)
	}
	e.Clock.Advance(maxAge)
	run(1) // never approved
	got, err := e.Persons.Load(ctx, p.ID)
	if err != nil || got.ArchiveAt == nil || got.ShredAt == nil {
		t.Fatalf("retention not restored: %+v %v", got, err)
	}
	if n, _ := e.Store.Sheets.CountDocuments(ctx, bson.D{{Key: "status", Value: sheet.StatusOngoing}}); n != 1 {
		t.Error("sheet with items out cancelled")
	}
}
