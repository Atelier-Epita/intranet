package sheet_test

import (
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/sheet"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/testenv"
)

// TestEmptyDraft creates a draft without items (QR detection comes later) and requires items on submit.
func TestEmptyDraft(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.As(testenv.Admin)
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
