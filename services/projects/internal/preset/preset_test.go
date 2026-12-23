package preset_test

import (
	"slices"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/projects/internal/preset"
	"github.com/Atelier-Epita/intranet/services/projects/internal/project"
	"github.com/Atelier-Epita/intranet/services/projects/internal/testenv"
)

func code(err error) string {
	if err == nil {
		return ""
	}
	return problem.From(err).Code
}

func TestPresets(t *testing.T) {
	env, ctx := testenv.New(t), testkit.As(testenv.Owner)
	s := env.Presets
	if needs, err := s.Apply(ctx, &project.Input{}); err != nil || needs != nil {
		t.Fatalf("without presets %v %v", needs, err)
	}
	for range 2 {
		if err := s.Seed(ctx); err != nil {
			t.Fatal(err)
		}
	}
	all, err := s.List(ctx, "", "", 10)
	if err != nil || len(all) != 4 || all[0].Name != "Projet d'atelier" || !all[0].IsDefault || all[3].DefaultModule != "production" {
		t.Fatalf("seeds %+v %v", all, err)
	}
	if page, err := s.List(ctx, "general", all[0].ID, 1); err != nil || len(page) != 1 || page[0].ID != all[1].ID {
		t.Fatalf("page %+v %v", page, err)
	}

	in := preset.Input{Name: " Couture ", Purpose: "general", Modules: []string{"files", "needs"}, DefaultModule: "files", Tags: []string{"Tissu"}, IsDefault: true,
		Needs: []preset.Need{{Kind: "material", Description: "Fil", Quantity: 2}}}
	p, err := s.Create(ctx, in)
	if err != nil || p.Name != "Couture" || p.Needs[0].Unit != "piece" {
		t.Fatalf("created %+v %v", p, err)
	}
	old, err := s.Load(ctx, all[0].ID)
	if err != nil || old.IsDefault || old.Version != 2 {
		t.Fatalf("previous default %+v %v", old, err)
	}

	apply := func(in project.Input) (project.Input, int) {
		t.Helper()
		needs, err := s.Apply(ctx, &in)
		if err != nil {
			t.Fatal(err)
		}
		return in, len(needs)
	}
	if got, n := apply(project.Input{Tags: []string{"x"}}); got.PresetID != p.ID || !slices.Equal(got.Tags, []string{"x", "tissu"}) || got.DefaultModule != "files" || n != 1 {
		t.Fatalf("default %+v %d", got, n)
	}
	if got, _ := apply(project.Input{OrderID: ids.New()}); got.PresetID != all[3].ID {
		t.Fatalf("sale %+v", got)
	}
	if got, n := apply(project.Input{Modules: []string{}}); got.PresetID != "" || len(got.Modules) != 0 || n != 0 {
		t.Fatalf("modules only %+v", got)
	}
	if got, _ := apply(project.Input{PresetID: p.ID, Modules: []string{"costs"}}); !slices.Equal(got.Modules, []string{"costs"}) {
		t.Fatalf("override %+v", got)
	}
	if _, err := s.Apply(ctx, &project.Input{PresetID: ids.New()}); code(err) != "validation_failed" {
		t.Fatalf("unknown preset %v", err)
	}

	// The default preset stays one.
	notDefault := in
	notDefault.IsDefault = false
	if _, err := s.Replace(ctx, p, 0, notDefault); code(err) != "default_preset" {
		t.Fatalf("default removed %v", err)
	}
	if err := s.Delete(ctx, p); code(err) != "default_preset" {
		t.Fatalf("default deleted %v", err)
	}
	if _, err := s.Replace(ctx, old, 1, in); code(err) != "concurrent_modification" {
		t.Fatalf("stale version %v", err)
	}
	if _, err := s.Replace(ctx, all[0], 1, in); code(err) != "concurrent_modification" {
		t.Fatalf("stale document %v", err)
	}
	if old, err = s.Replace(ctx, old, 2, in); err != nil || !old.IsDefault {
		t.Fatalf("replaced %+v %v", old, err)
	}
	if p, err = s.Load(ctx, p.ID); err != nil || p.IsDefault {
		t.Fatalf("still default %+v %v", p, err)
	}
	if err := s.Delete(ctx, p); err != nil {
		t.Fatal(err)
	}
	if err := s.Delete(ctx, p); code(err) != "preset_not_found" {
		t.Fatalf("deleted twice %v", err)
	}
	if _, err := s.Load(ctx, "x"); code(err) != "preset_not_found" {
		t.Fatalf("bad ID %v", err)
	}
	if n := len(env.Audits(t, "projects.preset.create")); n != 5 {
		t.Fatalf("%d audits", n)
	}

	for _, bad := range []preset.Input{
		{}, {Name: "x", Purpose: "sales", Modules: []string{"nope"}}, {Name: "x", Purpose: "sales", Modules: []string{"files", "files"}},
		{Name: "x", Purpose: "sales", DefaultModule: "files"}, {Name: "x", Purpose: "sales", Tags: []string{" "}},
		{Name: "x", Purpose: "sales", Needs: []preset.Need{{Kind: "nope", Description: "x", Quantity: 1}}},
	} {
		if _, err := s.Create(ctx, bad); code(err) != "validation_failed" {
			t.Errorf("%+v: %v", bad, err)
		}
	}
	for err == nil {
		_, err = s.Create(ctx, preset.Input{Name: "x", Purpose: "general"})
	}
	if code(err) != "too_many_presets" {
		t.Fatal(err)
	}
}
