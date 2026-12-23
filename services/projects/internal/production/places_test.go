package production_test

import (
	"slices"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/services/projects/internal/production"
)

func (s *sale) done(items ...string) {
	s.Helper()
	s.status(production.StatusChange{Status: production.ItemDone, IncludeOptions: true}, items...)
}

func TestReducedQuantityKeepsTheMostAdvanced(t *testing.T) {
	s := newSale(t, 4)
	s.sync()
	us := s.units()
	s.done(us[2].ID)
	s.status(production.StatusChange{Status: production.ItemInProgress}, us[3].ID)
	s.plan(2, 2)
	s.syncs(production.Synced{Cancelled: 8})
	s.syncs(production.Synced{})
	left := s.units()
	if len(left) != 2 || left[0].ID != us[2].ID || left[1].ID != us[3].ID || left[0].Index+left[1].Index != 3 || len(left[0].Options) != 3 {
		t.Fatalf("units %+v", left)
	}
	s.plan(3, 1)
	s.syncs(production.Synced{Kept: 1})
	s.syncs(production.Synced{Kept: 1})
	if !s.view(us[3].ID).Surplus || s.view(us[2].ID).Surplus || s.view(us[2].ID).Index != 1 {
		t.Fatalf("done %+v, started %+v", s.view(us[2].ID).Item, s.view(us[3].ID).Item)
	}
	// Nothing is missing when the extra piece fails.
	if f := s.fail(us[3].Item, production.FailureInput{}); f.Replacement != nil {
		t.Fatalf("replaced %+v", f)
	}
	if sum := s.summary(); sum.Blocked != 0 || sum.Percent != 100 || sum.OpenTasks != 1 {
		t.Fatalf("summary %+v", sum)
	}
	s.syncs(production.Synced{})
	// Wanted again: a new one is made, the failed one stays in the history.
	s.plan(4, 2)
	s.syncs(production.Synced{Created: 4, Tasks: 2})
}

func TestReducedQuantityDropsTheFailedPlace(t *testing.T) {
	s := newSale(t, 2)
	s.sync()
	us := s.units()
	no := false
	s.fail(us[0].Item, production.FailureInput{Replace: &no})
	s.syncs(production.Synced{})
	if s.summary().Blocked != 1 {
		t.Fatalf("summary %+v", s.summary())
	}
	s.plan(2, 1)
	s.syncs(production.Synced{})
	if left := s.units(); len(left) != 1 || left[0].Index != 1 || s.summary().Blocked != 0 {
		t.Fatalf("units %+v, summary %+v", left, s.summary())
	}
}

func TestReducedOptions(t *testing.T) {
	s := newSale(t, 1)
	s.sync()
	quote := s.units()[0].Options[2]
	s.done(quote.ID)
	pl := s.plan(2, 1)
	pl.Lines[2].PerParent = 1
	s.set(pl)
	s.syncs(production.Synced{Cancelled: 1})
	if v := s.view(quote.ID); v.Index != 1 || v.Status != production.ItemDone || v.Surplus {
		t.Fatalf("quote %+v", v.Item)
	}
}

func TestChangedProductIsAnotherPiece(t *testing.T) {
	s := newSale(t, 3)
	s.sync()
	us := s.units()
	old := s.product
	s.done(us[0].ID)
	s.status(production.StatusChange{Status: production.ItemInProgress}, us[1].ID)
	s.product = ids.New()
	s.shirtTasks = []production.TaskTemplate{{Name: "Graver", Mode: production.TaskPerUnit}}
	pl := s.plan(2, 3)
	pl.Lines[0].Name = "Mug"
	s.set(pl)
	want := production.Synced{Created: 12, Tasks: 3, Cancelled: 4, Kept: 2}
	s.syncs(want)
	s.syncs(production.Synced{Kept: 2})
	made := 0
	for _, u := range s.units() {
		switch {
		case u.ProductID == old:
			if u.Name != "T-shirt" || len(u.Tasks) != 2 || !u.Surplus {
				t.Errorf("old piece changed %+v", u)
			}
		case u.Name != "Mug" || len(u.Tasks) != 1 || u.Tasks[0].Name != "Graver" || u.Index > 3 || len(u.Options) != 3:
			t.Errorf("new piece %+v", u)
		default:
			made++
		}
	}
	if o := s.overview(); made != 3 || o.Outdated || o.Progress.Percent == 100 {
		t.Fatalf("%d made, overview %+v", made, o)
	}
	// Back to the first product: the started pieces are wanted again.
	s.product, s.shirtTasks = old, nil
	s.plan(3, 3)
	s.syncs(production.Synced{Created: 4, Cancelled: 12})
	if v := s.view(us[0].ID); v.Surplus || v.Options[0].Surplus || v.Index > 3 {
		t.Fatalf("not wanted again %+v", v)
	}
}

func TestChangedProductOfOption(t *testing.T) {
	s := newSale(t, 1)
	s.sync()
	pl := s.plan(2, 1)
	pl.Lines[1].ProductID = ids.New()
	s.set(pl)
	s.syncs(production.Synced{}) // the product was not known: same piece
	pl.Revision, pl.Lines[1].ProductID = 3, ids.New()
	s.set(pl)
	s.syncs(production.Synced{Created: 1, Cancelled: 1})
	// Replacing the unit does not bring back what the order dropped.
	u := s.units()[0]
	s.done(u.Options[1].ID)
	pl.Revision, pl.Lines = 4, slices.Delete(pl.Lines, 2, 3)
	s.set(pl)
	s.syncs(production.Synced{Cancelled: 1, Kept: 1})
	f := s.fail(u.Item, production.FailureInput{})
	if v := s.view(f.Replacement.ID); len(v.Options) != 1 {
		t.Fatalf("options %+v", v.Options)
	}
}

func TestSummaryShowsWhatIsMissing(t *testing.T) {
	s := newSale(t, 2)
	s.sync()
	us := s.units()
	expect := func(blocked, open int) {
		t.Helper()
		sum, o := s.summary(), s.overview()
		if sum.Blocked != blocked || sum.OpenTasks != open || o.Blocked != blocked || o.OpenTasks != open {
			t.Fatalf("summary %d/%d, overview %d/%d, want %d/%d", sum.Blocked, sum.OpenTasks, o.Blocked, o.OpenTasks, blocked, open)
		}
	}
	expect(0, 1)
	g, err := s.Production.Group(s.ctx, s.p, production.GroupInput{Name: "Carton", ItemIDs: []string{us[0].ID}})
	s.must(err)
	pack, err := s.Production.AddTask(s.ctx, g, production.TaskInput{Name: "Fermer"})
	s.must(err)
	expect(0, 2)
	s.done(us[0].ID)
	no := false
	s.fail(us[1].Item, production.FailureInput{Replace: &no})
	expect(1, 2)
	if o := s.overview(); s.summary().Percent != 100 || !o.Late {
		t.Fatalf("complete with a piece missing %+v", o)
	}
	_, err = s.Production.SetStatus(s.ctx, pack, "skipped", false)
	s.must(err)
	expect(1, 1)
	ts, err := s.Production.Tasks(s.ctx, production.TaskFilter{ProjectID: s.p.ID, OrderLevel: true}, "", 10)
	s.must(err)
	_, err = s.Production.SetStatus(s.ctx, ts[0], "done", false)
	s.must(err)
	expect(1, 0)
}

// Options sold by length or weight come as one item per unit, with the measure in their name.
func TestMeasuredOption(t *testing.T) {
	s := newSale(t, 2)
	pl := s.plan(1, 2)
	pl.Lines = pl.Lines[:2]
	pl.Lines[1].Name, pl.Lines[1].Details, pl.Lines[1].PerParent = "Ruban (35 cm)", "35 cm", 1
	s.set(pl)
	s.syncs(production.Synced{Created: 4, Tasks: 5})
	pl.Revision, pl.Lines[1].Name = 2, "Ruban (40 cm)"
	s.set(pl)
	s.syncs(production.Synced{Updated: 2})
}
