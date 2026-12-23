package template_test

import (
	"bytes"
	"context"
	"strings"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/finance/internal/doc"
	"github.com/Atelier-Epita/intranet/services/finance/internal/template"
	"github.com/Atelier-Epita/intranet/services/finance/internal/testenv"
)

func code(err error) string { return problem.From(err).Code }

// marked is the built-in template with a longer document, to tell the versions apart.
func marked(text string) template.Bundle {
	b := template.Builtin()
	b["main.typ"] = append(b["main.typ"], []byte("\n#pagebreak()\n"+text)...)
	return b
}

func TestVersions(t *testing.T) {
	e := testenv.New(t)
	ctx, s := testenv.As(testenv.Treasurer), e.Templates
	if err := s.Seed(ctx); err != nil {
		t.Fatal(err)
	}
	first, err := s.Current(ctx)
	if err != nil || first.Number != 1 {
		t.Fatalf("seed %+v %v", first, err)
	}
	if _, err := s.Publish(ctx, template.Bundle{"main.typ": []byte("#let")}, ""); code(err) != "template_invalid" || !strings.Contains(err.Error(), "main.typ:1") {
		t.Fatalf("broken template: %v", err)
	}
	if _, err := s.Publish(ctx, marked("A"), strings.Repeat("a", 1001)); code(err) != "validation_failed" {
		t.Fatalf("long note: %v", err)
	}
	e.Clock.Advance(time.Minute)
	second, err := s.Publish(ctx, marked("A"), " Page en plus ")
	if err != nil || second.Number != 2 || second.ChangeNote != "Page en plus" || !second.Current {
		t.Fatalf("publish %+v %v", second, err)
	}
	list, err := s.List(ctx, "", 10)
	if err != nil || len(list) != 2 || list[0].ID != second.ID || !list[0].Current || list[1].Current {
		t.Fatalf("list %+v %v", list, err)
	}

	draft, sent := doc.Document{Draft: true}, doc.Document{}
	render := func(id string, d doc.Document) []byte {
		t.Helper()
		out, err := s.Render(ctx, id, d)
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	if !bytes.Equal(render("", draft), render(second.ID, draft)) {
		t.Error("a draft must follow the current version")
	}
	if !bytes.Equal(render("", sent), render(first.ID, sent)) || bytes.Equal(render("", sent), render(second.ID, sent)) {
		t.Error("a quote sent before the templates must use the first version")
	}

	e.Clock.Advance(time.Minute)
	if v, err := s.Restore(ctx, first.ID); err != nil || !v.Current {
		t.Fatalf("restore %+v %v", v, err)
	}
	if cur, err := s.Current(ctx); err != nil || cur.ID != first.ID {
		t.Fatalf("current %+v %v", cur, err)
	}
	if third, err := s.Publish(ctx, marked("B"), ""); err != nil || third.Number != 3 {
		t.Fatalf("after a restore %+v %v", third, err)
	}
	if len(e.Audits(t, "finance.template.publish")) != 3 || len(e.Audits(t, "finance.template.restore")) != 1 {
		t.Error("audit records missing")
	}
}

// TestSeedFollowsTheBuiltin: an installation gets the built-in template of a new release, unless staff
// published or chose another version.
func TestSeedFollowsTheBuiltin(t *testing.T) {
	e := testenv.New(t)
	ctx, s := testenv.As(testenv.Treasurer), e.Templates
	current := func(when string, want int) template.Version {
		t.Helper()
		e.Clock.Advance(time.Minute)
		if err := s.Seed(ctx); err != nil {
			t.Fatal(err)
		}
		v, err := s.Current(ctx)
		if err != nil || v.Number != want {
			t.Fatalf("%s: version %d, want %d %v", when, v.Number, want, err)
		}
		e.Clock.Advance(time.Minute)
		return v
	}
	// outdate makes the archive of v the one of an earlier release.
	outdate := func(v template.Version) {
		t.Helper()
		zip, err := marked("old").Zip()
		if err == nil {
			_, err = e.Store.TemplateArchives.UpdateOne(ctx, bson.D{{Key: "_id", Value: v.ID}}, bson.D{{Key: "$set", Value: bson.D{{Key: "zip", Value: zip}}}})
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	first := current("up to date", 1)
	outdate(first)
	second := current("new release", 2)
	if second.ChangeNote == "" || second.PublishedBy == testenv.Treasurer {
		t.Errorf("version %+v", second)
	}
	outdate(second)
	if _, err := s.Restore(ctx, first.ID); err != nil {
		t.Fatal(err)
	}
	current("older version chosen by staff", 1)
	if _, err := s.Restore(ctx, second.ID); err != nil {
		t.Fatal(err)
	}
	third := current("last version chosen again", 3)
	outdate(third)
	if _, err := s.Publish(ctx, marked("A"), ""); err != nil {
		t.Fatal(err)
	}
	current("template of the staff", 4)
}

func TestDownloadedArchive(t *testing.T) {
	e := testenv.New(t)
	ctx, s := testenv.As(testenv.Treasurer), e.Templates
	v, err := s.Current(ctx)
	if err != nil {
		t.Fatal(err)
	}
	data, err := s.Download(ctx, v.ID)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"main.typ", "entry.typ", "atelier.typ", "data.json", "logo.png", "quote-pictures/1.jpg"} {
		if !bytes.Contains(data, []byte(name)) {
			t.Errorf("%s missing", name)
		}
	}
	b, err := template.ReadZip(data)
	if err != nil || len(b) != len(template.Builtin()) {
		t.Fatalf("upload again: %d files %v", len(b), err)
	}
	for name, err := range map[string]error{
		"preview": second(s.Preview(ctx, "x")), "download": second(s.Download(ctx, "x")), "restore": second(s.Restore(ctx, "x")),
		"render": second(s.Render(ctx, "x", doc.Document{})),
	} {
		if code(err) != "template_not_found" {
			t.Errorf("%s of an unknown version: %v", name, err)
		}
	}
}

func second[T any](_ T, err error) error { return err }

func TestStoreDown(t *testing.T) {
	e := testenv.New(t)
	ctx, s := testenv.As(testenv.Treasurer), e.Templates
	_ = e.Store.Client.Disconnect(context.Background())
	_, _, signErr := s.RenderForSignature(ctx, "", doc.Document{}, "A")
	for name, err := range map[string]error{"publish": second(s.Publish(ctx, template.Builtin(), "")), "render": second(s.Render(ctx, "", doc.Document{})),
		"sign": signErr, "list": second(s.List(ctx, "", 1))} {
		if problem.From(err).Status != 503 {
			t.Errorf("%s: %v", name, err)
		}
	}
	if s.Seed(ctx) == nil {
		t.Error("seed without store")
	}
}
