package sheet

import (
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/problem"
)

const (
	idA = "01JAAAAAAAAAAAAAAAAAAAAAAA"
	idB = "01JBBBBBBBBBBBBBBBBBBBBBBB"
)

func fields(err error) map[string]string { return problem.From(err).Fields }

func TestInputValidate(t *testing.T) {
	now := time.Date(2026, 10, 6, 10, 0, 0, 0, time.UTC)
	ok := Input{SiteID: "paris", Borrower: BorrowerInput{Kind: KindMember, MemberID: "00000000-0000-4000-8000-000000000001",
		DisplayName: "Ada"}, ItemIDs: []string{idA}, DueAt: now.Add(time.Hour)}
	if err := ok.Validate(now); err != nil {
		t.Fatal(err)
	}
	draft := ok
	draft.ItemIDs = nil
	if err := draft.Validate(now); err != nil {
		t.Fatalf("draft without items: %v", err)
	}
	ext := ok
	ext.Borrower = BorrowerInput{Kind: KindExternal, PersonID: idA}
	if err := ext.Validate(now); err != nil {
		t.Fatal(err)
	}
	bad := Input{SiteID: "?", ProjectID: "x", Borrower: BorrowerInput{Kind: KindMember}, ItemIDs: []string{idA, idA},
		DueAt: now.AddDate(2, 0, 0), Purpose: string(make([]rune, 501))}
	f := fields(bad.Validate(now))
	for _, k := range []string{"site_id", "project_id", "borrower.member_id", "borrower.display_name", "item_ids", "due_at", "purpose"} {
		if f[k] == "" {
			t.Fatalf("missing %s: %v", k, f)
		}
	}
	if fields((Input{Borrower: BorrowerInput{Kind: "robot"}}).Validate(now))["borrower.kind"] == "" {
		t.Fatal("unknown kind accepted")
	}
	if fields((Input{Borrower: BorrowerInput{Kind: KindExternal}}).Validate(now))["borrower.person_id"] == "" {
		t.Fatal("missing person accepted")
	}
}

func TestPatchAndOthers(t *testing.T) {
	now := time.Date(2026, 10, 6, 10, 0, 0, 0, time.UTC)
	dup, past, long := []string{idA, idA}, now.Add(-time.Hour), string(make([]rune, 501))
	photos := []string{"bad"}
	f := fields((Patch{ItemIDs: &dup, DueAt: &past, Purpose: &long, CheckoutPhotoIDs: &photos}).Validate(now))
	if len(f) != 4 {
		t.Fatalf("patch %v", f)
	}
	empty := []string{}
	if (Patch{}).Validate(now) != nil || (Patch{ItemIDs: &empty}).Validate(now) != nil {
		t.Fatal("empty patch rejected")
	}
	sh := Sheet{Lines: []Line{{ItemID: idA}, {ItemID: idB, ReturnedAt: &now}}}
	if err := (ReturnInput{ItemIDs: []string{idA}}).Validate(sh); err != nil {
		t.Fatal(err)
	}
	if fields((ReturnInput{ItemIDs: []string{idB}, ConditionNote: string(make([]rune, 1001))}).Validate(sh))["condition_note"] == "" {
		t.Fatal("return of a returned item accepted")
	}
}

func TestListLimits(t *testing.T) {
	list := make([]string, MaxItems+1)
	for i := range list {
		list[i] = ids.New()
	}
	items, photos := list[:MaxItems], list[:MaxPhotos]
	if err := (Patch{ItemIDs: &items, CheckoutPhotoIDs: &photos}).Validate(time.Now()); err != nil {
		t.Fatal(err)
	}
	items, photos = list, list[:MaxPhotos+1]
	if f := fields((Patch{ItemIDs: &items, CheckoutPhotoIDs: &photos}).Validate(time.Now())); f["item_ids"] == "" || f["checkout_photo_ids"] == "" {
		t.Fatalf("limits not enforced: %v", f)
	}
}

func TestHelpers(t *testing.T) {
	cases := [][2]string{{"https://atelier.test/q/A-XYZ", "A-XYZ"}, {"https://h/q/A-1?x=1", "A-1"}, {" A-2 ", "A-2"}, {"A-3/", ""}}
	for _, c := range cases {
		in, want := c[0], c[1]
		got, ok := ShortCode(in)
		if want == "" && ok || want != "" && got != want {
			t.Fatalf("%q → %q %v", in, got, ok)
		}
	}
	if _, ok := ShortCode("<script>"); ok {
		t.Fatal("invalid code accepted")
	}
	if CheckDetectable(Sheet{Status: StatusPending}) == nil || CheckDetectable(Sheet{Status: StatusPartial}) != nil {
		t.Fatal("detectable")
	}
	if shortID("00000000-0000-4000-8000-000000000001") != "00000000" {
		t.Fatal("short id")
	}
	if b := (Borrower{Kind: KindMember, MemberID: "m"}); b.Subject() != "m" {
		t.Fatal("subject")
	}
	if len(Parents("paris", idA)) != 2 || ARN("paris", idA).String() != "atl:borrowing:paris:sheet/"+idA {
		t.Fatal("arn")
	}
}

func TestAcceptsFiles(t *testing.T) {
	for status, want := range map[string]bool{
		StatusDraft: true, StatusSigning: true, StatusPending: true, StatusOngoing: true, StatusPartial: true,
		StatusReturned: false, StatusCancelled: false,
	} {
		if got := (Sheet{Status: status}).AcceptsFiles(); got != want {
			t.Errorf("%s: %v, want %v", status, got, want)
		}
	}
}
