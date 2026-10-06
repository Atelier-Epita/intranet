package sheet_test

import (
	"context"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/clients"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/person"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/sheet"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/testenv"
)

func TestDetect(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.As(testenv.Admin)
	a, b, other := e.Item(testenv.Site), e.Item(testenv.Site), e.Item("lyon")
	sh, err := e.Sheets.Create(ctx, e.MemberInput(a.ID))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.Sheets.Images(ctx, sh, nil); code(err) != "validation_failed" {
		t.Fatalf("no photo: %v", err)
	}
	photo := e.Photo(sh)
	imgs, err := e.Sheets.Images(ctx, sh, []string{photo})
	if err != nil || len(imgs) != 1 {
		t.Fatalf("images %v", err)
	}
	e.Upstream.Codes = []clients.Code{{Text: "https://atelier.test/q/" + a.ShortCode}, {Text: a.ShortCode},
		{ImageIndex: 0, Text: b.ShortCode}, {Text: other.ShortCode}, {Text: "A-UNKNOWN"}, {Text: "not a code!"}}
	d, err := e.Sheets.Detect(ctx, sh, imgs)
	if err != nil || len(d.Codes) != 6 || len(d.Suggestions) != 3 || len(d.Unresolved) != 2 {
		t.Fatalf("detect %+v %v", d, err)
	}
	if s := d.Suggestions[0]; !s.OnSheet || !s.Available || s.Returned || d.Suggestions[2].Available {
		t.Fatalf("suggestions %+v", d.Suggestions)
	}
	e.Upstream.Force("/v1/inventory/resolve", 500)
	if _, err := e.Sheets.Detect(ctx, sh, imgs); problem.From(err).Status != 503 {
		t.Fatalf("inventory down: %v", err)
	}
	e.Upstream.Force("/v1/detect", 500)
	if _, err := e.Sheets.Detect(ctx, sh, imgs); problem.From(err).Status != 503 {
		t.Fatalf("vision down: %v", err)
	}
	e.Upstream.Force("/blob/", 500)
	if _, err := e.Sheets.Images(ctx, sh, []string{photo}); problem.From(err).Status != 503 {
		t.Fatalf("files down: %v", err)
	}
	e.Upstream.Force("/v1/files", 500)
	if _, err := e.Sheets.Images(ctx, sh, []string{photo}); problem.From(err).Status != 503 {
		t.Fatalf("files down: %v", err)
	}
}

func TestReminders(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.As(testenv.Admin)
	offsets := sheet.ReminderOffsets{DueSoon: 24 * time.Hour, OverdueAfter: time.Hour}
	member := e.Ongoing(t, e.MemberInput(e.Items(1)...))
	p := e.Person(t)
	ext := e.Ongoing(t, e.ExternalInput(p.ID, e.Items(1)...))
	in := testenv.PersonInput()
	in.Email, in.Phone = "", ""
	silent, err := e.Persons.Create(ctx, in, &person.Photo{Data: testenv.JPEG})
	if err != nil {
		t.Fatal(err)
	}
	e.Ongoing(t, e.ExternalInput(silent.ID, e.Items(1)...))
	jobCtx := person.ServiceContext(context.Background())
	if n, err := e.Sheets.SendReminders(jobCtx, offsets); n != 0 || err != nil {
		t.Fatalf("early reminders %d %v", n, err)
	}
	e.Clock.Advance(50 * time.Hour)
	if n, err := e.Sheets.SendReminders(jobCtx, offsets); n != 2 || err != nil {
		t.Fatalf("due soon %d %v", n, err)
	}
	if n, _ := e.Sheets.SendReminders(jobCtx, offsets); n != 0 {
		t.Fatal("reminder sent twice")
	}
	e.Clock.Advance(23 * time.Hour)
	if n, err := e.Sheets.SendReminders(jobCtx, offsets); n != 2 || err != nil {
		t.Fatalf("overdue %d %v", n, err)
	}
	soon := e.Published(t, "borrowing.reminder.v1", sheet.EventDueSoon)
	late := e.Published(t, "borrowing.reminder.v1", sheet.EventOverdue)
	if len(soon) != 2 || len(late) != 2 {
		t.Fatalf("published %d %d", len(soon), len(late))
	}
	for _, ev := range soon {
		d := data(t, ev.Data)
		switch ev.Subject {
		case member.ID:
			if d["member_id"] != testenv.Member || d["channels"].([]any)[0] != "in_app" {
				t.Fatalf("member reminder %v", d)
			}
		case ext.ID:
			if d["person_id"] != p.ID || len(d["channels"].([]any)) != 2 {
				t.Fatalf("external reminder %v", d)
			}
		default:
			t.Fatalf("unexpected reminder %s", ev.Subject)
		}
	}
}

func TestEraseMember(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.As(testenv.Admin)
	items := e.Items(1)
	ongoing := e.Ongoing(t, e.MemberInput(items...))
	draft, err := e.Sheets.Create(ctx, e.MemberInput(e.Items(1)...))
	if err != nil {
		t.Fatal(err)
	}
	jobCtx := person.ServiceContext(context.Background())
	done, err := e.Sheets.EraseMember(jobCtx, testenv.Member)
	if err != nil || done {
		t.Fatalf("erasure not deferred: %v", err)
	}
	if v := e.Sheets.View(ctx, ongoing); v.Borrower.DisplayName != "Ada Lovelace" {
		t.Fatal("identity erased while items are borrowed")
	}
	if n, err := e.Sheets.ErasePending(jobCtx); n != 0 || err != nil {
		t.Fatalf("pending %d %v", n, err)
	}
	if _, err := e.Sheets.Return(ctx, ongoing.ID, sheet.ReturnInput{ItemIDs: items}); err != nil {
		t.Fatal(err)
	}
	if n, err := e.Sheets.ErasePending(jobCtx); n != 1 || err != nil {
		t.Fatalf("pending %d %v", n, err)
	}
	got, _ := e.Sheets.Load(ctx, ongoing.ID)
	v := e.Sheets.View(ctx, got)
	if !v.Borrower.Erased || v.Borrower.DisplayName != "Ancien membre #00000000" || v.Signature.SignerName != v.Borrower.DisplayName {
		t.Fatalf("not pseudonymised %+v", v.Borrower)
	}
	if d, _ := e.Sheets.Load(ctx, draft.ID); d.Status != sheet.StatusCancelled {
		t.Fatal("draft not cancelled")
	}
	if len(e.Audits(t, "borrowing.sheet.pseudonymise")) != 1 {
		t.Fatal("erasure not audited")
	}
	if hits, _ := e.Sheets.List(ctx, sheet.Filter{Scope: authzclient.Scope{All: true}, Query: "ada"}, "", 10); len(hits) != 0 {
		t.Fatal("erased name still searchable")
	}
	if n, _ := e.Sheets.ErasePending(jobCtx); n != 0 {
		t.Fatal("erasure not cleared")
	}
	if done, err := e.Sheets.EraseMember(jobCtx, testenv.Other); !done || err != nil {
		t.Fatalf("member without sheets: %v", err)
	}
}

func TestList(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.As(testenv.Admin)
	mine := e.Ongoing(t, e.MemberInput(e.Items(1)...))
	p := e.Person(t)
	lyonItem := e.Item("lyon")
	in := e.ExternalInput(p.ID, lyonItem.ID)
	in.SiteID, in.ProjectID = "lyon", "01JPPPPPPPPPPPPPPPPPPPPPPP"
	if _, err := e.Sheets.Create(testenv.As(testenv.Other), in); err != nil {
		t.Fatal(err)
	}
	all := authzclient.Scope{All: true}
	cases := []struct {
		f    sheet.Filter
		want int
	}{
		{sheet.Filter{Scope: all}, 2},
		{sheet.Filter{}, 0},
		{sheet.Filter{UserID: testenv.Member}, 1},
		{sheet.Filter{UserID: testenv.Other}, 1},
		{sheet.Filter{Scope: authzclient.Scope{Sites: []string{"paris"}}}, 1},
		{sheet.Filter{Scope: authzclient.Scope{Projects: []string{in.ProjectID}}}, 1},
		{sheet.Filter{Scope: authzclient.Scope{IDs: []string{mine.ID}}}, 1},
		{sheet.Filter{Scope: all, Status: sheet.StatusDraft, Site: "lyon", ProjectID: in.ProjectID, BorrowerKind: sheet.KindExternal,
			PersonID: p.ID, ItemID: lyonItem.ID}, 1},
		{sheet.Filter{Scope: all, MemberID: testenv.Member}, 1},
		{sheet.Filter{Scope: all, Query: "élodie"}, 1},
		{sheet.Filter{Scope: all, Overdue: true}, 0},
	}
	for i, c := range cases {
		got, err := e.Sheets.List(ctx, c.f, "", 10)
		if err != nil || len(got) != c.want {
			t.Fatalf("case %d: %d %v", i, len(got), err)
		}
	}
	e.Clock.Advance(100 * time.Hour)
	if got, _ := e.Sheets.List(ctx, sheet.Filter{Scope: all, Overdue: true}, "", 10); len(got) != 1 || got[0].ID != mine.ID {
		t.Fatal("overdue filter")
	}
	n := 0
	if err := e.Sheets.Each(ctx, sheet.Filter{Scope: all}, func(sheet.View) error { n++; return nil }); err != nil || n != 2 {
		t.Fatalf("each %d %v", n, err)
	}
	if err := e.Sheets.Each(ctx, sheet.Filter{Scope: all}, func(sheet.View) error { return problem.Forbidden("stop") }); err == nil {
		t.Fatal("callback error swallowed")
	}
	if err := e.Sheets.AuditExport(ctx, "atl:borrowing:*:sheet/*"); err != nil || len(e.Audits(t, "borrowing.sheet.export")) != 1 {
		t.Fatalf("export audit %v", err)
	}
}
