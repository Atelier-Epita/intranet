package api_test

import (
	"net/http"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/signing"
	"github.com/Atelier-Epita/intranet/services/members/internal/agreement"
	"github.com/Atelier-Epita/intranet/services/members/internal/api"
	"github.com/Atelier-Epita/intranet/services/members/internal/member"
	"github.com/Atelier-Epita/intranet/services/members/internal/testenv"
)

const docsPath = "/v1/members/documents"

func TestDocuments(t *testing.T) {
	h := newHarness(t)
	h.grant(admin, api.PermCreate, api.PermDocuments)
	jean := h.create(member.Input{FirstName: "Jean", LastName: "Bart"}).ID

	var doc agreement.Document
	h.Expect(h.Call(http.MethodPost, docsPath, jean, agreement.Input{Title: "Charte"}), http.StatusForbidden, nil)
	h.Expect(h.Call(http.MethodPost, docsPath, admin, agreement.Input{Title: "Charte", Blocking: true}), http.StatusCreated, &doc)
	path := docsPath + "/" + doc.ID
	h.Expect(h.Call(http.MethodGet, path, admin, nil), http.StatusOK, nil)
	h.env.Files.Put("F1", agreement.ARN(doc.ID).String(), testenv.PDF(t, 1))
	h.Expect(h.Call(http.MethodPost, path+"/versions", jean, agreement.PublishInput{FileID: "F1"}), http.StatusForbidden, nil)
	h.Expect(h.Call(http.MethodPost, path+"/versions", admin, agreement.PublishInput{FileID: "F1"}), http.StatusCreated, nil)
	h.Expect(h.Call(http.MethodPatch, path, admin, map[string]any{"title": "Charte du membre"}), http.StatusOK, &doc)
	if doc.Title != "Charte du membre" || !doc.Blocking {
		t.Fatalf("document %+v", doc)
	}

	var mine page[agreement.MemberDocument]
	h.Expect(h.Call(http.MethodGet, docsPath+"/me", jean, nil), http.StatusOK, &mine)
	if len(mine.Items) != 1 || mine.Items[0].State != agreement.StateRequired {
		t.Fatalf("mine %+v", mine)
	}
	h.Expect(h.Call(http.MethodPost, path+"/signature", jean, nil), http.StatusOK, nil)
	var s signing.Session
	w := h.Call(http.MethodGet, path+"/signature", jean, nil)
	h.Expect(w, http.StatusOK, &s)
	if s.Token == "" || w.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("session %+v %v", s, w.Header())
	}
	h.Expect(h.Call(http.MethodGet, path+"/signature", admin, nil), http.StatusConflict, nil)
	env, _ := h.env.Signatures.Last()
	h.env.Signatures.Close(env.ID, signing.StatusCompleted)
	var signed agreement.MemberDocument
	h.Expect(h.Call(http.MethodPost, path+"/signature/refresh", jean, nil), http.StatusOK, &signed)
	if signed.State != agreement.StateSigned {
		t.Fatalf("signed %+v", signed)
	}

	var ss page[agreement.Signatory]
	h.Expect(h.Call(http.MethodGet, path+"/signatories?state=signed", admin, nil), http.StatusOK, &ss)
	if len(ss.Items) != 1 || ss.Items[0].MemberID != jean {
		t.Fatalf("signatories %+v", ss)
	}
	var detail struct{ Progress agreement.Progress }
	h.Expect(h.Call(http.MethodGet, path, admin, nil), http.StatusOK, &detail)
	if detail.Progress.Signed != 1 {
		t.Fatalf("progress %+v", detail)
	}
	h.Expect(h.Call(http.MethodGet, path+"/signatories?state=x", admin, nil), http.StatusBadRequest, nil)
	h.Expect(h.Call(http.MethodGet, path+"/versions", admin, nil), http.StatusOK, nil)
	h.Expect(h.Call(http.MethodGet, docsPath, admin, nil), http.StatusOK, nil)
	h.Expect(h.Call(http.MethodGet, docsPath+"/nope", admin, nil), http.StatusNotFound, nil)

	for _, p := range []string{docsPath, path, path + "/versions", path + "/signatories"} {
		h.Expect(h.Call(http.MethodGet, p, jean, nil), http.StatusForbidden, nil)
	}
	for _, p := range []string{docsPath, docsPath + "/me", path + "/versions", path + "/signatories"} {
		h.Expect(h.Call(http.MethodGet, p+"?limit=0", admin, nil), http.StatusBadRequest, nil)
	}
	// Nobody signs through an API key, even its owner.
	for method, p := range map[string]string{http.MethodGet: docsPath + "/me", http.MethodPost: path + "/signature"} {
		h.Expect(h.Call(method, p, "key:p1", nil), http.StatusForbidden, nil)
	}
	h.Expect(h.Call(http.MethodGet, path+"/signature", "key:p1", nil), http.StatusForbidden, nil)
	h.Expect(h.Call(http.MethodPost, path+"/signature/refresh", "key:p1", nil), http.StatusForbidden, nil)
}

// TestDocumentAttachments: signed copies stay between their member and the managers.
func TestDocumentAttachments(t *testing.T) {
	h := newHarness(t)
	h.grant(admin, api.PermDocuments)
	var doc agreement.Document
	h.Expect(h.Call(http.MethodPost, docsPath, admin, agreement.Input{Title: "Charte"}), http.StatusCreated, &doc)
	source, copied := agreement.ARN(doc.ID).String(), agreement.SignatureARN("u1", "S1").String()
	for _, tc := range []struct {
		user, owner, action string
		want                int
	}{
		{"u2", source, "read", http.StatusNoContent},
		{"u2", source, "write", http.StatusForbidden},
		{admin, source, "write", http.StatusNoContent},
		{admin, agreement.ARN("nope").String(), "write", http.StatusNotFound},
		{"u1", copied, "read", http.StatusNoContent},
		{"key:u1", copied, "read", http.StatusForbidden},
		{"u2", copied, "read", http.StatusForbidden},
		{admin, copied, "read", http.StatusNoContent},
		{"u1", copied, "write", http.StatusForbidden},
		{admin, copied, "write", http.StatusForbidden},
		{"svc", copied, "write", http.StatusForbidden},
		{"signatures", copied, "write", http.StatusNoContent},
		{admin, "atl:members:*:member/*/signature/S1", "read", http.StatusNotFound},
		{admin, "atl:members:*:member/u1/other/S1", "read", http.StatusNotFound},
	} {
		w := h.Call(http.MethodPost, "/internal/v1/attachments/authorize", tc.user, map[string]string{"owner": tc.owner, "action": tc.action})
		if w.Code != tc.want {
			t.Errorf("%s %s %s: %d, want %d", tc.user, tc.action, tc.owner, w.Code, tc.want)
		}
	}
}
