package sheet_test

import (
	"context"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/pkg/signing"
	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/sheet"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/testenv"
)

func unavailable(t *testing.T, what string, err error) {
	t.Helper()
	if problem.From(err).Status != 503 {
		t.Errorf("%s: %v, want 503", what, err)
	}
}

// TestFailedWrites changes nothing when the event or the audit record cannot be stored.
func TestFailedWrites(t *testing.T) {
	e := testenv.New(t)
	ctx := testkit.As(testenv.Admin)
	draft, err := e.Sheets.Create(ctx, e.MemberInput(e.Items(1)...))
	if err != nil {
		t.Fatal(err)
	}
	waiting, active := pending(t, e, e.MemberInput(e.Items(1)...)), e.Ongoing(t, e.MemberInput(e.Items(1)...))
	restore := e.RefuseWrites(t, "outbox")

	_, err = e.Sheets.Create(ctx, e.MemberInput())
	unavailable(t, "create", err)
	if n, _ := e.Store.Sheets.CountDocuments(ctx, bson.D{}); n != 3 {
		t.Errorf("%d sheets stored", n)
	}
	sent, err := e.Sheets.RequestSignature(ctx, draft.ID)
	unavailable(t, "request signature", err)
	if env, _ := e.Upstream.Envelope(sent.Signing.EnvelopeID); env.Status != signing.StatusCancelled {
		t.Errorf("envelope of an unsaved request: %s", env.Status)
	}
	_, err = e.Sheets.Approve(ctx, waiting.ID)
	unavailable(t, "approve", err)
	_, err = e.Sheets.Return(ctx, active.ID, sheet.ReturnInput{ItemIDs: active.ItemIDs})
	unavailable(t, "return", err)
	_, err = e.Sheets.EraseMember(testenv.Service(), testenv.Other)
	if err != nil {
		t.Errorf("erasure of a member without sheets: %v", err)
	}
	e.Clock.Advance(50 * time.Hour)
	if n, err := e.Sheets.SendReminders(testenv.Service(), sheet.ReminderOffsets{DueSoon: 24 * time.Hour}); n != 0 || err == nil {
		t.Errorf("reminders %d %v", n, err)
	}
	for id, want := range map[string]string{draft.ID: sheet.StatusDraft, waiting.ID: sheet.StatusPending, active.ID: sheet.StatusOngoing} {
		if sh, err := e.Sheets.Load(ctx, id); err != nil || sh.Status != want {
			t.Errorf("sheet %s is %s, want %s: %v", id, sh.Status, want, err)
		}
	}
	restore()
	if _, err := e.Sheets.Approve(ctx, waiting.ID); err != nil {
		t.Errorf("approve after the incident: %v", err)
	}

	e.RefuseWrites(t, "data_keys")
	in := e.MemberInput()
	in.Borrower.MemberID = testenv.Other
	_, err = e.Sheets.Create(ctx, in)
	unavailable(t, "create without key", err)
}

func TestDatabaseOutage(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.Service()
	_ = e.Store.Client.Disconnect(context.Background())
	_, err := e.Sheets.SendReminders(ctx, sheet.ReminderOffsets{})
	unavailable(t, "reminders", err)
	_, err = e.Sheets.ErasePending(ctx)
	unavailable(t, "pending erasures", err)
	_, err = e.Sheets.EraseMember(ctx, testenv.Member)
	unavailable(t, "erasure", err)
	_, err = e.Sheets.Apply(ctx, signing.Envelope{Owner: "atl:borrowing:paris:sheet/01JZZZZZZZZZZZZZZZZZZZZZZZ"})
	unavailable(t, "signature outcome", err)
	_, err = e.Sheets.RequestSignature(ctx, "01JZZZZZZZZZZZZZZZZZZZZZZZ")
	unavailable(t, "signature request", err)
	_, err = e.Sheets.Withdraw(ctx, "01JZZZZZZZZZZZZZZZZZZZZZZZ")
	unavailable(t, "signature withdrawal", err)
}

// TestConcurrentChange refuses to overwrite a change made since the sheet was read.
func TestConcurrentChange(t *testing.T) {
	e := testenv.New(t)
	ctx := testkit.As(testenv.Admin)
	sh, err := e.Sheets.Create(ctx, e.MemberInput())
	if err != nil {
		t.Fatal(err)
	}
	items := e.Items(1)
	e.Upstream.OnItem = func() {
		if _, err := e.Sheets.Update(ctx, sh.ID, sheet.Patch{Purpose: new("expo")}); err != nil {
			t.Error(err)
		}
	}
	if _, err := e.Sheets.Update(ctx, sh.ID, sheet.Patch{ItemIDs: &items}); code(err) != "concurrent_modification" {
		t.Fatalf("stale update: %v", err)
	}
	if got, _ := e.Sheets.Load(ctx, sh.ID); got.Purpose != "expo" || len(got.ItemIDs) != 0 {
		t.Fatalf("sheet %+v", got)
	}
}

// TestForeignPhotos accepts the photos attached to the sheet only.
func TestForeignPhotos(t *testing.T) {
	e := testenv.New(t)
	ctx := testkit.As(testenv.Admin)
	draft, err := e.Sheets.Create(ctx, e.MemberInput())
	if err != nil {
		t.Fatal(err)
	}
	active := e.Ongoing(t, e.MemberInput(e.Items(1)...))
	photos := []string{e.Photo(active), "01JZZZZZZZZZZZZZZZZZZZZZZZ"}
	_, err = e.Sheets.Update(ctx, draft.ID, sheet.Patch{CheckoutPhotoIDs: &photos})
	if f := problem.From(err).Fields; f["checkout_photo_ids.0"] != "owner" || f["checkout_photo_ids.1"] != "not_found" {
		t.Errorf("checkout photos: %v", err)
	}
	in := sheet.ReturnInput{ItemIDs: active.ItemIDs, PhotoIDs: []string{e.Photo(draft)}}
	if _, err := e.Sheets.Return(ctx, active.ID, in); problem.From(err).Fields["photo_ids.0"] != "owner" {
		t.Errorf("return photos: %v", err)
	}
	e.Upstream.Force("/v1/files", 500)
	_, err = e.Sheets.Return(ctx, active.ID, in)
	unavailable(t, "files down", err)
	if _, err := e.Sheets.Return(context.Background(), active.ID, sheet.ReturnInput{}); code(err) != "validation_failed" {
		t.Errorf("empty return: %v", err)
	}
}

// TestApprovalDependencies never checks items out without the inventory answer or the checkout lease.
func TestApprovalDependencies(t *testing.T) {
	e := testenv.New(t)
	ctx := testkit.As(testenv.Admin)
	sh := pending(t, e, e.MemberInput(e.Items(1)...))
	e.Upstream.Force("/v1/inventory", 500)
	_, err := e.Sheets.Approve(ctx, sh.ID)
	unavailable(t, "inventory down", err)
	e.Upstream.Force("/v1/inventory", 0)
	e.RefuseWrites(t, "locks")
	_, err = e.Sheets.Approve(ctx, sh.ID)
	unavailable(t, "lease refused", err)
	if got, _ := e.Sheets.Load(ctx, sh.ID); got.Status != sheet.StatusPending {
		t.Fatalf("status %s", got.Status)
	}
	if _, err := e.Sheets.Approve(ctx, "01JZZZZZZZZZZZZZZZZZZZZZZZ"); code(err) != "sheet_not_found" {
		t.Fatalf("unknown sheet: %v", err)
	}
}

// TestErasureIsNeverLost fails, so that the event is retried, when an erasure cannot be done or deferred.
func TestErasureIsNeverLost(t *testing.T) {
	e := testenv.New(t)
	held, open := e.Ongoing(t, e.MemberInput(e.Items(1)...)), e.MemberInput()
	open.Borrower.MemberID = testenv.Other
	draft, err := e.Sheets.Create(testkit.As(testenv.Admin), open)
	if err != nil {
		t.Fatal(err)
	}
	e.RefuseWrites(t, "member_erasures")
	_, err = e.Sheets.EraseMember(testenv.Service(), held.Borrower.MemberID)
	unavailable(t, "deferral", err)
	restore := e.RefuseWrites(t, "outbox")
	_, err = e.Sheets.EraseMember(testenv.Service(), draft.Borrower.MemberID)
	unavailable(t, "cancellation", err)
	restore()
	if done, err := e.Sheets.EraseMember(testenv.Service(), draft.Borrower.MemberID); !done || err != nil {
		t.Fatalf("retried erasure: %v %v", done, err)
	}
}

// TestRetentionStartsAfterFailedSettle records a return even when the retention of the borrower
// cannot be started; the settle job catches up.
func TestRetentionStartsAfterFailedSettle(t *testing.T) {
	e := testenv.New(t)
	p := e.Person(t)
	sh := e.Ongoing(t, e.ExternalInput(p.ID, e.Items(1)...))
	restore := e.RefuseWrites(t, "persons")
	got, err := e.Sheets.Return(testkit.As(testenv.Admin), sh.ID, sheet.ReturnInput{ItemIDs: sh.ItemIDs})
	if err != nil || got.Status != sheet.StatusReturned {
		t.Fatalf("return: %s %v", got.Status, err)
	}
	restore()
	if n, err := e.Persons.SettleHeld(testenv.Service()); n != 1 || err != nil {
		t.Fatalf("settled %d %v", n, err)
	}
	if p, _ = e.Persons.Load(testenv.Service(), p.ID); p.ArchiveAt == nil || p.ShredAt == nil {
		t.Fatalf("retention not started: %+v", p)
	}
}
