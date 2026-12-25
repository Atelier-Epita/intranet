package agreement_test

import (
	"bytes"
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"

	"github.com/Atelier-Epita/intranet/pkg/cloudevent"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/pkg/signing"
	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/members/internal/agreement"
	"github.com/Atelier-Epita/intranet/services/members/internal/member"
	"github.com/Atelier-Epita/intranet/services/members/internal/testenv"
)

const topic = "members.document.v1"

type desk struct {
	*testenv.Env
	t   *testing.T
	ctx context.Context
}

func newDesk(t *testing.T) *desk {
	return &desk{Env: testenv.New(t), t: t, ctx: testenv.As("staff")}
}

func (d *desk) member(first, last string) string {
	d.t.Helper()
	res, err := d.Members.Create(d.ctx, member.Input{FirstName: first, LastName: last})
	if err != nil {
		d.t.Fatal(err)
	}
	return res.Member.ID
}

func (d *desk) document(title string, blocking bool) agreement.Document {
	d.t.Helper()
	doc, err := d.Documents.Create(d.ctx, agreement.Input{Title: title, Blocking: blocking})
	if err != nil {
		d.t.Fatal(err)
	}
	return doc
}

func (d *desk) publish(doc string, resign bool) agreement.Document {
	d.t.Helper()
	file := ids.New()
	d.Files.Put(file, agreement.ARN(doc).String(), testenv.PDF(d.t, 2))
	out, err := d.Documents.Publish(d.ctx, doc, agreement.PublishInput{FileID: file, ChangeNote: " note ", RequiresSignature: resign})
	if err != nil {
		d.t.Fatal(err)
	}
	return out
}

func (d *desk) state(user, want string) agreement.MemberDocument {
	d.t.Helper()
	ds, err := d.Documents.ForMember(d.ctx, user, "", 10)
	if err != nil || len(ds) != 1 || ds[0].State != want {
		d.t.Fatalf("documents %+v %v, want %s", ds, err, want)
	}
	return ds[0]
}

// sign requests the signature of the current version and completes it.
func (d *desk) sign(user, doc string) agreement.MemberDocument {
	d.t.Helper()
	if _, err := d.Documents.Request(d.ctx, user, doc); err != nil {
		d.t.Fatal(err)
	}
	env, _ := d.Signatures.Last()
	d.Signatures.Close(env.ID, signing.StatusCompleted)
	out, err := d.Documents.Refresh(d.ctx, user, doc)
	if err != nil {
		d.t.Fatal(err)
	}
	return out
}

func code(err error) string { return problem.From(err).Code }

// TestResigning follows a document through a change asking for a new signature and one that does not.
func TestResigning(t *testing.T) {
	d := newDesk(t)
	jean, zoe := d.member("Jean", "Bart"), d.member("Zoé", "Petit")
	doc := d.document("  Charte du membre ", true)
	if ds, err := d.Documents.ForMember(d.ctx, jean, "", 10); err != nil || len(ds) != 0 {
		t.Fatalf("unpublished document shown: %v %v", ds, err)
	}
	if v := d.publish(doc.ID, false); v.Current.Number != 1 || !v.Current.RequiresSignature || v.Required != 1 || v.Current.ChangeNote != "note" || v.Title != "Charte du membre" {
		t.Fatalf("first version %+v", v)
	}
	d.state(jean, agreement.StateRequired)
	if out := d.sign(jean, doc.ID); out.State != agreement.StateSigned || out.Signature.FileID == "" || out.Signature.SignedAt == nil || out.Pending {
		t.Fatalf("signed %+v", out)
	}
	_, req := d.Signatures.Last()
	if req.Kind != agreement.EnvelopeKind || !strings.HasPrefix(req.Owner, "atl:members:*:member/"+jean+"/signature/") || req.Signers[0].Name != "Jean Bart" {
		t.Fatalf("envelope %+v", req)
	}
	n, err := api.PageCount(d.ctx, bytes.NewReader(req.Document), model.NewStatelessConfiguration())
	if err != nil || n != 3 || req.Signers[0].Fields[0].Page != 3 {
		t.Fatalf("%d pages %v, fields %+v", n, err, req.Signers[0].Fields)
	}
	if _, err := d.Documents.Request(d.ctx, jean, doc.ID); code(err) != "already_signed" {
		t.Fatalf("signed twice: %v", err)
	}

	d.publish(doc.ID, false) // typo fix
	if s := d.state(jean, agreement.StateSigned); s.Current.Number != 2 || s.Signature.Version != 1 {
		t.Fatalf("after a typo fix %+v", s)
	}
	cur := d.publish(doc.ID, true)
	d.state(jean, agreement.StateOutdated)
	if p, err := d.Documents.Progress(d.ctx, cur); err != nil || p != (agreement.Progress{Missing: 2}) {
		t.Fatalf("progress %+v %v", p, err)
	}
	if out := d.sign(jean, doc.ID); out.Signature.Version != 3 {
		t.Fatalf("signed again %+v", out)
	}
	for signed, want := range map[bool]string{true: jean, false: zoe} {
		ss, err := d.Documents.Signatories(d.ctx, cur, signed, "", 10)
		if err != nil || len(ss) != 1 || ss[0].MemberID != want || (ss[0].Signature != nil) != signed {
			t.Fatalf("signatories %v: %+v %v", signed, ss, err)
		}
	}
	if vs, err := d.Documents.Versions(d.ctx, doc.ID, "", 10); err != nil || len(vs) != 3 {
		t.Fatalf("versions %+v %v", vs, err)
	}
	if sgs, err := d.Documents.Export(d.ctx, jean, "", 10); err != nil || len(sgs) != 2 {
		t.Fatalf("export %+v %v", sgs, err)
	}
	if n := len(d.Published(t, topic, agreement.EventPublished)); n != 3 {
		t.Fatalf("%d publications", n)
	}
	if n := len(d.Published(t, topic, agreement.EventSigned)); n != 2 {
		t.Fatalf("%d signatures", n)
	}
	if a := d.Audits(t, "members.document.sign"); len(a) != 2 {
		t.Fatalf("audits %+v", a)
	}
}

// TestPendingRequest: a request is reused, replaced by a newer version, refused or closed.
func TestPendingRequest(t *testing.T) {
	d := newDesk(t)
	jean := d.member("Jean", "Bart")
	doc := d.document("Règlement", false)
	if _, err := d.Documents.Request(d.ctx, jean, doc.ID); code(err) != "document_not_open" {
		t.Fatalf("unpublished: %v", err)
	}
	if _, err := d.Documents.Refresh(d.ctx, jean, doc.ID); code(err) != "document_not_open" {
		t.Fatalf("unpublished refresh: %v", err)
	}
	d.publish(doc.ID, true)
	if _, err := d.Documents.Session(d.ctx, jean, doc.ID); code(err) != "signature_not_requested" {
		t.Fatalf("session before the request: %v", err)
	}
	request := func() string {
		t.Helper()
		out, err := d.Documents.Request(d.ctx, jean, doc.ID)
		if err != nil || !out.Pending {
			t.Fatalf("request %+v %v", out, err)
		}
		env, _ := d.Signatures.Last()
		return env.ID
	}
	first := request()
	if again := request(); again != first {
		t.Fatal("a second envelope for the same version")
	}
	if s, err := d.Documents.Session(d.ctx, jean, doc.ID); err != nil || s.Token == "" || s.QR == "" {
		t.Fatalf("session %+v %v", s, err)
	}
	if out, err := d.Documents.Refresh(d.ctx, jean, doc.ID); err != nil || !out.Pending {
		t.Fatalf("still pending %+v %v", out, err)
	}
	d.publish(doc.ID, true)
	second := request()
	if second == first || d.Signatures.Get(first).Status != signing.StatusCancelled {
		t.Fatal("the request on the old version is still open")
	}
	stale := d.Signatures.Get(first)
	stale.Status = signing.StatusCompleted
	if err := d.Documents.Apply(d.ctx, stale); err != nil {
		t.Fatal(err)
	}
	if err := d.Documents.Apply(d.ctx, d.Signatures.Close(second, signing.StatusRejected)); err != nil {
		t.Fatal(err)
	}
	if s := d.state(jean, agreement.StateRequired); s.Pending {
		t.Fatal("refused request still pending")
	}

	third := request()
	env := d.Signatures.Get(third)
	env.Status = signing.StatusCompleted
	if err := d.Documents.Apply(d.ctx, env); problem.From(err).Status != http.StatusBadGateway {
		t.Fatalf("completed without file: %v", err)
	}
	h := agreement.ErasureHandler(d.Documents, testkit.Logger())
	for _, typ := range []string{member.EventDeleted, member.EventErased} {
		ev, err := cloudevent.New(d.ctx, "members", typ, jean, nil)
		if err != nil {
			t.Fatal(err)
		}
		if err := h(d.ctx, ev); err != nil {
			t.Fatal(err)
		}
		if closed := d.Signatures.Get(third).Status == signing.StatusCancelled; closed != (typ == member.EventErased) {
			t.Fatalf("%s: closed %v", typ, closed)
		}
	}
	for _, owner := range []string{"nope", "atl:members:*:member/x", agreement.SignatureARN(jean, "x").String()} {
		if err := d.Documents.Apply(d.ctx, signing.Envelope{ID: "e", Owner: owner, Status: signing.StatusCompleted}); err != nil {
			t.Fatalf("foreign envelope %s: %v", owner, err)
		}
	}
}

func TestPublishRefuses(t *testing.T) {
	d := newDesk(t)
	doc := d.document("Charte", true)
	d.Files.Put("other", "atl:members:*:document/other", testenv.PDF(t, 1))
	d.Files.Put("text", agreement.ARN(doc.ID).String(), []byte("hello"))
	d.Files.Put("ok", agreement.ARN(doc.ID).String(), testenv.PDF(t, 1))
	for file, field := range map[string]string{"missing": "not_attached", "other": "not_attached", "text": "pdf"} {
		_, err := d.Documents.Publish(d.ctx, doc.ID, agreement.PublishInput{FileID: file})
		if problem.From(err).Status != http.StatusUnprocessableEntity || !strings.Contains(problem.From(err).Fields["file_id"], field) {
			t.Fatalf("%s: %v", file, err)
		}
	}
	if _, err := d.Documents.Publish(d.ctx, doc.ID, agreement.PublishInput{FileID: "ok", ChangeNote: strings.Repeat("a", 1001)}); err == nil {
		t.Fatal("long note accepted")
	}
	for _, title := range []string{" ", strings.Repeat("a", 161)} {
		if _, err := d.Documents.Create(d.ctx, agreement.Input{Title: title}); err == nil {
			t.Fatal("bad title accepted")
		}
		if _, err := d.Documents.Update(d.ctx, doc.ID, agreement.Patch{Title: &title}); err == nil {
			t.Fatal("bad title accepted")
		}
	}
	yes, no, name := true, false, "Nouveau"
	if up, err := d.Documents.Update(d.ctx, doc.ID, agreement.Patch{Title: &name, Blocking: &no, Archived: &yes}); err != nil || up.ArchivedAt == nil || up.Blocking || up.Title != name {
		t.Fatalf("archived %+v %v", up, err)
	}
	if _, err := d.Documents.Publish(d.ctx, doc.ID, agreement.PublishInput{FileID: "ok"}); code(err) != "document_archived" {
		t.Fatalf("published while archived: %v", err)
	}
	for archived, want := range map[bool]int{false: 0, true: 1} {
		if ds, err := d.Documents.List(d.ctx, archived, "", 10); err != nil || len(ds) != want {
			t.Fatalf("list archived=%v: %v %v", archived, ds, err)
		}
	}
	if up, err := d.Documents.Update(d.ctx, doc.ID, agreement.Patch{Archived: &no}); err != nil || up.ArchivedAt != nil {
		t.Fatalf("restored %+v %v", up, err)
	}
	d.Files.SetDown(true)
	if _, err := d.Documents.Publish(d.ctx, doc.ID, agreement.PublishInput{FileID: "ok"}); problem.From(err).Status != http.StatusServiceUnavailable {
		t.Fatalf("files down: %v", err)
	}
}

func TestSignOutages(t *testing.T) {
	d := newDesk(t)
	jean := d.member("Jean", "Bart")
	doc := d.document("Charte", true)
	pub := d.publish(doc.ID, true)
	d.Signatures.SetDown(true)
	if _, err := d.Documents.Request(d.ctx, jean, doc.ID); code(err) != "signature_unavailable" {
		t.Fatalf("signatures down: %v", err)
	}
	d.Signatures.SetDown(false)
	if s := d.state(jean, agreement.StateRequired); s.Pending {
		t.Fatal("request kept without envelope")
	}
	if _, err := d.Documents.Request(d.ctx, "nobody", doc.ID); problem.From(err).Status != http.StatusNotFound {
		t.Fatalf("unknown member: %v", err)
	}
	d.Files.Put(pub.Current.FileID, agreement.ARN(doc.ID).String(), testenv.PDF(t, 1))
	if _, err := d.Documents.Request(d.ctx, jean, doc.ID); problem.From(err).Status != http.StatusBadGateway {
		t.Fatalf("tampered file: %v", err)
	}
	if err := d.Store.Client.Disconnect(context.Background()); err != nil {
		t.Fatal(err)
	}
	calls := map[string]func() error{
		"get":     func() error { _, err := d.Documents.Get(d.ctx, doc.ID); return err },
		"list":    func() error { _, err := d.Documents.List(d.ctx, false, "", 1); return err },
		"create":  func() error { _, err := d.Documents.Create(d.ctx, agreement.Input{Title: "T"}); return err },
		"me":      func() error { _, err := d.Documents.ForMember(d.ctx, jean, "", 1); return err },
		"export":  func() error { _, err := d.Documents.Export(d.ctx, jean, "", 1); return err },
		"session": func() error { _, err := d.Documents.Session(d.ctx, jean, doc.ID); return err },
		"forget":  func() error { return d.Documents.Forget(d.ctx, jean) },
		"stats":   func() error { _, err := d.Documents.Progress(d.ctx, pub); return err },
		"signed":  func() error { _, err := d.Documents.Signatories(d.ctx, pub, true, "", 1); return err },
		"apply": func() error {
			return d.Documents.Apply(d.ctx, signing.Envelope{ID: "e", Owner: agreement.SignatureARN(jean, "x").String()})
		},
	}
	for name, call := range calls {
		if err := call(); problem.From(err).Status != http.StatusServiceUnavailable {
			t.Errorf("%s: %v", name, err)
		}
	}
}
