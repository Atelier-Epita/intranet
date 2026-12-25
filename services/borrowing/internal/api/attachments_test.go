package api

import (
	"net/http"
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/sheet"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/testenv"
)

const authorizePath = "/internal/v1/attachments/authorize"

func (x *testAPI) authorize(user, owner, action string) int {
	x.t.Helper()
	return x.Call(http.MethodPost, authorizePath, user, map[string]string{"owner": owner, "action": action}).Code
}

func (x *testAPI) wantAuthorize(user, owner string, read, write int) {
	x.t.Helper()
	if got := x.authorize(user, owner, "read"); got != read {
		x.t.Fatalf("%s read %s: %d, want %d", user, owner, got, read)
	}
	if got := x.authorize(user, owner, "write"); got != write {
		x.t.Fatalf("%s write %s: %d, want %d", user, owner, got, write)
	}
}

// TestAttachmentAuthorize covers the files delegate rules for borrowers, creators, approvers and staff.
func TestAttachmentAuthorize(t *testing.T) {
	x := newAPI(t)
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
	x.Expect(x.Call(http.MethodGet, "/v1/borrowing/sheets/"+draft.ID, testenv.Other, nil), http.StatusOK, nil)

	// Ongoing and partially returned sheets accept return photos from the borrower.
	sh := x.env.Ongoing(t, x.env.MemberInput(items[1]))
	active := sh.ARN().String()
	x.wantAuthorize(testenv.Member, active, ok, ok)
	// Returned: read only for the borrower; staff holding update still write.
	if _, err := x.env.Sheets.Return(testkit.As(admin), sh.ID, sheet.ReturnInput{ItemIDs: sh.ItemIDs}); err != nil {
		t.Fatal(err)
	}
	x.wantAuthorize(testenv.Member, active, ok, no)
	x.wantAuthorize(admin, active, ok, ok)
	// Cancelled drafts are closed too.
	x.Expect(x.Call(http.MethodPost, "/v1/borrowing/sheets/"+draft.ID+"/cancel", creator, nil), http.StatusOK, nil)
	x.wantAuthorize(creator, owner, ok, no)
}

func TestAttachmentAuthorizeRejects(t *testing.T) {
	x := newAPI(t)
	sh := x.env.Ongoing(t, x.env.MemberInput(x.env.Items(1)...))
	other := "atl:borrowing:lyon:sheet/" + sh.ID
	for _, owner := range []string{other, "atl:inventory:paris:sheet/" + sh.ID, "atl:borrowing:paris:person/" + sh.ID,
		"atl:borrowing:paris:sheet/nope", "atl:borrowing:paris:sheet/01JZZZZZZZZZZZZZZZZZZZZZZZ", "nope"} {
		if got := x.authorize(admin, owner, "read"); got != http.StatusNotFound {
			t.Fatalf("%s: %d", owner, got)
		}
	}
	owner := sh.ARN().String()
	if got := x.authorize("", owner, "read"); got != http.StatusUnauthorized {
		t.Fatalf("anonymous: %d", got)
	}
	if got := x.authorize(admin, owner, "purge"); got != http.StatusUnprocessableEntity {
		t.Fatalf("bad action: %d", got)
	}
}

// authorizeDelete asks whether user may delete a file of owner.
func (x *testAPI) authorizeDelete(user, owner, purpose, uploader string) int {
	x.t.Helper()
	return x.Call(http.MethodPost, authorizePath, user, map[string]any{"owner": owner, "action": "delete",
		"file": map[string]string{"id": "F", "purpose": purpose, "uploaded_by": uploader}}).Code
}

// TestFileDeletion keeps the evidence: adding a photo does not give the right to delete files.
func TestFileDeletion(t *testing.T) {
	x := newAPI(t)
	draft := x.createSheet(admin, x.env.MemberInput(x.env.Items(1)...))
	active := x.env.Ongoing(t, x.env.MemberInput(x.env.Items(1)...))
	open, out := sheet.ARN(testenv.Site, draft.ID).String(), active.ARN().String()
	const borrowing, photo = "svc:borrowing", "photo"
	for _, c := range []struct {
		user, owner, purpose, uploader string
		want                           int
	}{
		{testenv.Member, open, photo, testenv.Member, http.StatusNoContent},
		{testenv.Member, open, photo, admin, http.StatusForbidden},
		{admin, open, photo, testenv.Member, http.StatusForbidden},
		{testenv.Member, open, photo, "", http.StatusForbidden},
		{testenv.Member, open, "signed_document", testenv.Member, http.StatusForbidden},
		{testenv.Member, out, photo, testenv.Member, http.StatusForbidden},
		{testenv.Member, out, "signed_document", "signatures", http.StatusForbidden},
		{admin, out, "signature_certificate", "signatures", http.StatusForbidden},
		{"svc:signatures", out, "signed_document", "signatures", http.StatusForbidden},
		{borrowing, out, "signed_document", "signatures", http.StatusNoContent},
	} {
		if got := x.authorizeDelete(c.user, c.owner, c.purpose, c.uploader); got != c.want {
			t.Errorf("%+v: %d", c, got)
		}
	}
}

// TestSignedCopies are read with the sheet, but written by the signatures service only.
func TestSignedCopies(t *testing.T) {
	x := newAPI(t)
	sh := x.env.Ongoing(t, x.env.MemberInput(x.env.Items(1)...))
	owner := x.env.Upstream.Files[sh.Signature.FileID].Owner
	if owner == sh.ARN().String() {
		t.Fatal("signed copy owned by the sheet, like a photo")
	}
	ok, no := http.StatusNoContent, http.StatusForbidden
	x.wantAuthorize(testenv.Member, owner, ok, no)
	x.wantAuthorize(admin, owner, ok, no)
	x.wantAuthorize(testenv.Other, owner, no, no)
	for user, want := range map[string]int{"svc:signatures": ok, "svc:borrowing": ok, "svc:events": no} {
		if got := x.authorize(user, owner, "write"); got != want {
			t.Errorf("%s write: %d", user, got)
		}
	}
	for _, bad := range []string{owner + "/part/01JZZZZZZZZZZZZZZZZZZZZZZZ", sh.ARN().String() + "/photo/01JZZZZZZZZZZZZZZZZZZZZZZZ"} {
		if got := x.authorize(admin, bad, "read"); got != http.StatusNotFound {
			t.Errorf("%s: %d", bad, got)
		}
	}
}

// TestSignedCopiesOfErased keeps the evidence naming an erased borrower for those who may read identities.
func TestSignedCopiesOfErased(t *testing.T) {
	x := newAPI(t)
	const creator, reader, identity = "00000000-0000-4000-8000-000000000004", testenv.Other, "00000000-0000-4000-8000-000000000005"
	x.authz.Grant(creator, PermCreate, authzclient.Scope{All: true})
	for _, p := range []string{PermRead, PermApprove, PermUpdate} {
		x.authz.Grant(reader, p, authzclient.Scope{All: true})
	}
	x.authz.Grant(identity, PermIdentityRead, authzclient.Scope{Sites: []string{testenv.Site}})
	sh := x.env.Ongoing(t, x.env.MemberInput(x.env.Items(1)...))
	if _, err := x.env.DB.Collection("sheets").UpdateOne(t.Context(), mongox.ByID(sh.ID), bson.D{{Key: "$set", Value: bson.D{{Key: "created_by", Value: creator}}}}); err != nil {
		t.Fatal(err)
	}
	copies, older := x.env.Upstream.Files[sh.Signature.FileID].Owner, sh.ARN().String()
	read := func(user, owner, id, purpose string) int {
		return x.Call(http.MethodPost, authorizePath, user, map[string]any{"owner": owner, "action": "read",
			"file": map[string]string{"id": id, "purpose": purpose}}).Code
	}
	ok, no := http.StatusNoContent, http.StatusForbidden
	for _, user := range []string{creator, reader, testenv.Member} {
		if got := read(user, copies, sh.Signature.FileID, "signed_document"); got != ok {
			t.Fatalf("%s before the erasure: %d", user, got)
		}
	}
	if _, err := x.env.Sheets.Return(testkit.As(admin), sh.ID, sheet.ReturnInput{ItemIDs: sh.ItemIDs}); err != nil {
		t.Fatal(err)
	}
	if done, err := x.env.Sheets.EraseMember(testenv.Service(), testenv.Member); !done || err != nil {
		t.Fatalf("erasure %v %v", done, err)
	}
	for _, c := range []struct{ owner, id, purpose string }{
		{copies, sh.Signature.FileID, "signed_document"},
		{copies, sh.Signature.CertificateFileID, "signature_certificate"},
		{copies, "", ""},
		{older, sh.Signature.FileID, ""},
		{older, sh.Signature.CertificateFileID, ""},
		{older, "F", "signed_document"},
		{older, "", ""}, // list, or a files service that does not name the file
	} {
		for _, user := range []string{creator, reader, testenv.Member} {
			if got := read(user, c.owner, c.id, c.purpose); got != no {
				t.Errorf("%s reads %+v: %d", user, c, got)
			}
		}
		if got := read(identity, c.owner, c.id, c.purpose); got != ok {
			t.Errorf("identity reader, %+v: %d", c, got)
		}
	}
	if got := read(reader, older, "F", "photo"); got != ok {
		t.Errorf("photos of the sheet: %d", got)
	}
}
