package api

import (
	"net/http"
	"strings"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/sheet"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/testenv"
)

const authorizePath = "/internal/v1/attachments/authorize"

func (x *harness) authorize(user, owner, action string) int {
	x.t.Helper()
	return x.call(http.MethodPost, authorizePath, user, AttachmentRequest{Owner: owner, Action: action}).Code
}

func (x *harness) wantAuthorize(user, owner string, read, write int) {
	x.t.Helper()
	if got := x.authorize(user, owner, ActionRead); got != read {
		x.t.Fatalf("%s read %s: %d, want %d", user, owner, got, read)
	}
	if got := x.authorize(user, owner, ActionWrite); got != write {
		x.t.Fatalf("%s write %s: %d, want %d", user, owner, got, write)
	}
}

// TestAttachmentAuthorize covers the files delegate rules for borrowers, creators, approvers and staff.
func TestAttachmentAuthorize(t *testing.T) {
	x := newHarness(t)
	const creator = "00000000-0000-4000-8000-000000000004"
	x.authz.Grant(creator, PermCreate, authzclient.Scope{Sites: []string{testenv.Site}})
	items := x.env.Items(2)
	draft := x.createSheet(creator, x.env.MemberInput(items[:1]...))
	owner := sheet.ARN(testenv.Site, draft.ID).String()
	ok, no := http.StatusNoContent, http.StatusForbidden

	// Draft: the creator and the member borrower read and write; others are denied.
	x.wantAuthorize(creator, owner, ok, ok)
	x.wantAuthorize(testenv.Member, owner, ok, ok)
	x.wantAuthorize(testenv.Other, owner, no, no)
	x.wantAuthorize(admin, owner, ok, ok)
	// Approvers read (and may open the sheet) but do not write.
	x.authz.Grant(testenv.Other, PermApprove, authzclient.Scope{Sites: []string{testenv.Site}})
	x.wantAuthorize(testenv.Other, owner, ok, no)
	x.expect(x.call(http.MethodGet, "/v1/borrowing/sheets/"+draft.ID, testenv.Other, nil), http.StatusOK, nil)

	// Ongoing and partially returned sheets accept return photos from the borrower.
	sh := x.env.Ongoing(t, x.env.MemberInput(items[1]))
	active := sh.ARN().String()
	x.wantAuthorize(testenv.Member, active, ok, ok)
	// Returned: read only for the borrower; staff holding update still write.
	if _, err := x.env.Sheets.Return(testenv.As(admin), sh.ID, sheet.ReturnInput{ItemIDs: sh.ItemIDs}); err != nil {
		t.Fatal(err)
	}
	x.wantAuthorize(testenv.Member, active, ok, no)
	x.wantAuthorize(admin, active, ok, ok)
	// Cancelled drafts are closed too.
	x.expect(x.call(http.MethodPost, "/v1/borrowing/sheets/"+draft.ID+"/cancel", creator, nil), http.StatusOK, nil)
	x.wantAuthorize(creator, owner, ok, no)
}

func TestAttachmentAuthorizeRejects(t *testing.T) {
	x := newHarness(t)
	sh := x.env.Ongoing(t, x.env.MemberInput(x.env.Items(1)...))
	other := "atl:borrowing:lyon:sheet/" + sh.ID
	for _, owner := range []string{other, "atl:inventory:paris:sheet/" + sh.ID, "atl:borrowing:paris:person/" + sh.ID,
		"atl:borrowing:paris:sheet/nope", "atl:borrowing:paris:sheet/01JZZZZZZZZZZZZZZZZZZZZZZZ", "nope"} {
		if got := x.authorize(admin, owner, ActionRead); got != http.StatusNotFound {
			t.Fatalf("%s: %d", owner, got)
		}
	}
	owner := sh.ARN().String()
	if got := x.authorize("", owner, ActionRead); got != http.StatusUnauthorized {
		t.Fatalf("anonymous: %d", got)
	}
	if got := x.authorize(admin, owner, "delete"); got != http.StatusUnprocessableEntity {
		t.Fatalf("bad action: %d", got)
	}
	if w := x.do(http.MethodPost, authorizePath, admin, "application/json", strings.NewReader("{")); w.Code < 400 || w.Code >= 500 {
		t.Fatalf("bad body: %d", w.Code)
	}
}

// TestDraftWithoutItems creates an empty draft over HTTP and requires items on submit.
func TestDraftWithoutItems(t *testing.T) {
	x := newHarness(t)
	x.authz.Grant(testenv.Member, PermCreate, authzclient.Scope{Sites: []string{testenv.Site}})
	v := x.createSheet(testenv.Member, x.env.MemberInput())
	if v.Status != sheet.StatusDraft || v.Lines == nil || len(v.Lines) != 0 {
		t.Fatalf("draft %+v", v)
	}
	sh, _ := x.env.Sheets.Load(testenv.As(admin), v.ID)
	path := "/v1/borrowing/sheets/" + v.ID
	w := x.call(http.MethodPost, path+"/submit", testenv.Member, x.env.Signature(sh))
	x.expect(w, http.StatusUnprocessableEntity, nil)
	if !strings.Contains(w.Body.String(), `"item_ids":"required"`) {
		t.Fatalf("submit body %s", w.Body)
	}
	x.expect(x.call(http.MethodPatch, path, testenv.Member, map[string]any{"item_ids": x.env.Items(1)}), http.StatusOK, nil)
	x.expect(x.call(http.MethodPost, path+"/submit", testenv.Member, x.env.Signature(sh)), http.StatusOK, nil)
}
