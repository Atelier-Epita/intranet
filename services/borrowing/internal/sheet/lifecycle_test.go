package sheet_test

import (
	"context"
	"encoding/json"
	"slices"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/pkg/signing"
	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/clients"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/sheet"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/testenv"
)

func code(err error) string { return problem.From(err).Code }

func data(t *testing.T, raw json.RawMessage) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatal(err)
	}
	return m
}

func keys(m map[string]any) []string {
	out := []string{}
	for k := range m {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}

// TestMemberLifecycle goes draft → pending → ongoing → partial → returned.
func TestMemberLifecycle(t *testing.T) {
	e := testenv.New(t)
	ctx := testkit.As(testenv.Admin)
	items := e.Items(3)
	sh, err := e.Sheets.Create(ctx, e.MemberInput(items[:2]...))
	if err != nil {
		t.Fatal(err)
	}
	if sh.Status != sheet.StatusDraft || len(sh.Lines) != 2 {
		t.Fatalf("create %+v", sh)
	}
	photo, purpose, due := e.Photo(sh), " outillage ", e.Clock.Now().Add(96*time.Hour)
	sh, err = e.Sheets.Update(ctx, sh.ID, sheet.Patch{ItemIDs: &items, CheckoutPhotoIDs: &[]string{photo}, Purpose: &purpose, DueAt: &due})
	if err != nil || len(sh.Lines) != 3 || sh.Purpose != "outillage" || len(sh.CheckoutPhotoIDs) != 1 {
		t.Fatalf("update %+v %v", sh, err)
	}
	if same, err := e.Sheets.Update(ctx, sh.ID, sheet.Patch{}); err != nil || same.Version != sh.Version {
		t.Fatal("empty patch saved")
	}
	if sh = e.Sign(t, sh); sh.Status != sheet.StatusPending || sh.Signature == nil || sh.Signature.CertificateFileID == "" {
		t.Fatalf("signed %+v", sh)
	}
	if _, err := e.Sheets.Update(ctx, sh.ID, sheet.Patch{Purpose: &purpose}); code(err) != "sheet_not_editable" {
		t.Fatalf("edit pending: %v", err)
	}
	if sh, err = e.Sheets.Approve(ctx, sh.ID); err != nil || sh.Status != sheet.StatusOngoing || sh.ApprovedBy != testenv.Admin {
		t.Fatalf("approve %v", err)
	}
	v := e.Sheets.View(ctx, sh)
	if v.Borrower.DisplayName != "Ada Lovelace" || v.Signature.SignerName != "Ada Lovelace" || v.Overdue {
		t.Fatalf("view %+v", v)
	}
	ret := e.Photo(sh)
	if sh, err = e.Sheets.Return(ctx, sh.ID, sheet.ReturnInput{ItemIDs: items[:1], PhotoIDs: []string{ret}, ConditionNote: " ok "}); err != nil {
		t.Fatal(err)
	}
	if sh.Status != sheet.StatusPartial || sh.Returns[0].ConditionNote != "ok" || len(sh.OpenItemIDs()) != 2 {
		t.Fatalf("partial %+v", sh)
	}
	if sh, err = e.Sheets.Return(ctx, sh.ID, sheet.ReturnInput{ItemIDs: items[1:]}); err != nil || sh.Status != sheet.StatusReturned || sh.ReturnedAt == nil {
		t.Fatalf("returned %v", err)
	}
	if _, err := e.Sheets.Return(ctx, sh.ID, sheet.ReturnInput{ItemIDs: items[1:]}); code(err) != "sheet_not_active" {
		t.Fatalf("return twice: %v", err)
	}
	want := []string{sheet.EventCreated, sheet.EventUpdated, sheet.EventSignRequested, sheet.EventSubmitted, sheet.EventApproved, sheet.EventCheckedOut,
		sheet.EventItemsReturned, sheet.EventItemsReturned, sheet.EventReturned}
	if got := e.Events(t, sh.ID); !slices.Equal(got, want) {
		t.Fatalf("events %v", got)
	}
	out := e.Published(t, "borrowing.sheet.v1", sheet.EventCheckedOut)
	if len(out) != 1 || !slices.Equal(keys(data(t, out[0].Data)), []string{"item_ids", "sheet_id", "site_id"}) || out[0].Subject != sh.ID {
		t.Fatalf("checked_out %+v", out)
	}
	back := e.Published(t, "borrowing.sheet.v1", sheet.EventItemsReturned)
	if len(back) != 2 || !slices.Equal(keys(data(t, back[0].Data)), []string{"item_ids", "sheet_id"}) {
		t.Fatalf("items_returned %+v", back)
	}
	if len(e.Audits(t, "borrowing.sheet.approve")) != 1 || len(e.Audits(t, "borrowing.sheet.return")) != 2 {
		t.Fatal("audit missing")
	}
}

func TestCreateValidation(t *testing.T) {
	e := testenv.New(t)
	ctx := testkit.As(testenv.Admin)
	lyon := e.Item("lyon").ID
	broken := e.Item(testenv.Site)
	broken.Status = "in_maintenance"
	e.Upstream.AddItem(broken)
	missing := "01JZZZZZZZZZZZZZZZZZZZZZZZ"
	_, err := e.Sheets.Create(ctx, e.MemberInput(lyon, broken.ID, missing))
	f := problem.From(err).Fields
	if f["item_ids.0"] != "site" || f["item_ids.1"] != "unavailable" || f["item_ids.2"] != "not_found" {
		t.Fatalf("fields %v", f)
	}
	draft, err := e.Sheets.Create(ctx, e.MemberInput())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.Sheets.Update(ctx, draft.ID, sheet.Patch{ItemIDs: &[]string{lyon}}); problem.From(err).Fields["item_ids.0"] != "site" {
		t.Fatalf("update with an item of another site: %v", err)
	}
	if _, err := e.Sheets.Update(ctx, missing, sheet.Patch{}); code(err) != "sheet_not_found" {
		t.Fatalf("update of an unknown sheet: %v", err)
	}
	if _, err := e.Sheets.Create(ctx, sheet.Input{}); code(err) != "validation_failed" {
		t.Fatalf("empty: %v", err)
	}
	if _, err := e.Sheets.Create(ctx, e.ExternalInput(missing, e.Items(1)...)); problem.From(err).Fields["borrower.person_id"] != "not_found" {
		t.Fatalf("unknown person: %v", err)
	}
	e.Upstream.Force("/v1/inventory", 503)
	if _, err := e.Sheets.Create(ctx, e.MemberInput(lyon)); problem.From(err).Status != 503 {
		t.Fatalf("inventory down: %v", err)
	}
}

func TestApprovalChecks(t *testing.T) {
	e := testenv.New(t)
	ctx := testkit.As(testenv.Admin)
	items := e.Items(2)
	held := e.Ongoing(t, e.MemberInput(items[0]))
	if _, err := e.Sheets.Create(ctx, e.MemberInput(items[0])); problem.From(err).Fields["item_ids.0"] != "unavailable" {
		t.Fatalf("item held by another sheet: %v", err)
	}
	sh, err := e.Sheets.Create(ctx, e.MemberInput(items[1]))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.Sheets.Approve(ctx, sh.ID); code(err) != "sheet_not_pending" {
		t.Fatalf("approve draft: %v", err)
	}
	if sh, err = e.Sheets.RequestSignature(ctx, sh.ID); err != nil || sh.Status != sheet.StatusSigning {
		t.Fatalf("request signature: %v", err)
	}
	if _, err := e.Sheets.RequestSignature(ctx, sh.ID); code(err) != "sheet_not_draft" {
		t.Fatalf("request twice: %v", err)
	}
	if _, err := e.Sheets.Approve(ctx, sh.ID); code(err) != "sheet_not_pending" {
		t.Fatalf("approve unsigned: %v", err)
	}
	env := e.Upstream.CloseEnvelope(sh.Signing.EnvelopeID, signing.StatusCompleted)
	if sh, err = e.Sheets.Apply(testenv.Service(), env); err != nil || sh.Status != sheet.StatusPending {
		t.Fatalf("apply %v", err)
	}
	it := clients.Item{ID: items[1], Name: "x", SiteID: testenv.Site, Status: "borrowed"}
	e.Upstream.AddItem(it)
	if _, err := e.Sheets.Approve(ctx, sh.ID); code(err) != "items_unavailable" {
		t.Fatalf("approve unavailable: %v", err)
	}
	e.Clock.Advance(100 * time.Hour)
	if _, err := e.Sheets.Approve(ctx, sh.ID); problem.From(err).Fields["due_at"] != "future" {
		t.Fatalf("approve after due: %v", err)
	}
	if v := e.Sheets.View(ctx, held); !v.Overdue {
		t.Fatal("overdue not flagged")
	}
	if sh, err = e.Sheets.Cancel(ctx, sh.ID); err != nil || sh.Status != sheet.StatusCancelled {
		t.Fatalf("cancel %v", err)
	}
	if _, err := e.Sheets.Cancel(ctx, held.ID); code(err) != "sheet_not_cancellable" {
		t.Fatalf("cancel ongoing: %v", err)
	}
	if _, err := e.Sheets.Load(context.Background(), "nope"); code(err) != "sheet_not_found" {
		t.Fatalf("load: %v", err)
	}
}

func TestSubmitPastDue(t *testing.T) {
	e := testenv.New(t)
	ctx := testkit.As(testenv.Admin)
	sh, err := e.Sheets.Create(ctx, e.MemberInput(e.Items(1)...))
	if err != nil {
		t.Fatal(err)
	}
	e.Clock.Advance(100 * time.Hour)
	if _, err := e.Sheets.RequestSignature(ctx, sh.ID); problem.From(err).Fields["due_at"] != "future" {
		t.Fatalf("submit after due: %v", err)
	}
}

// TestEmptyDraft creates a draft without items (QR detection comes later) and requires items on submit.
func TestEmptyDraft(t *testing.T) {
	e := testenv.New(t)
	ctx := testkit.As(testenv.Admin)
	sh, err := e.Sheets.Create(ctx, e.MemberInput())
	if err != nil || sh.Status != sheet.StatusDraft || len(sh.Lines) != 0 || len(sh.ItemIDs) != 0 {
		t.Fatalf("create %+v %v", sh, err)
	}
	if v := e.Sheets.View(ctx, sh); v.Lines == nil || len(v.Lines) != 0 {
		t.Fatalf("view lines %+v", v.Lines)
	}
	if _, err := e.Sheets.RequestSignature(ctx, sh.ID); problem.From(err).Fields["item_ids"] != "required" {
		t.Fatalf("submit without items: %v", err)
	}
	items := e.Items(1)
	if sh, err = e.Sheets.Update(ctx, sh.ID, sheet.Patch{ItemIDs: &items}); err != nil || len(sh.Lines) != 1 {
		t.Fatalf("add items %v", err)
	}
	none := []string{}
	if sh, err = e.Sheets.Update(ctx, sh.ID, sheet.Patch{ItemIDs: &none}); err != nil || len(sh.Lines) != 0 {
		t.Fatalf("clear items %v", err)
	}
	if sh, err = e.Sheets.Update(ctx, sh.ID, sheet.Patch{ItemIDs: &items}); err != nil {
		t.Fatal(err)
	}
	if sh = e.Sign(t, sh); sh.Status != sheet.StatusPending {
		t.Fatalf("signed %s", sh.Status)
	}
}
