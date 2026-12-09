package testenv_test

import (
	"context"
	"errors"
	"testing"

	"github.com/Atelier-Epita/intranet/services/sales/internal/production"
	"github.com/Atelier-Epita/intranet/services/sales/internal/testenv"
)

func TestFakeProjectsRecordCallsAndFailOnce(t *testing.T) {
	ctx := context.Background()
	p := &testenv.Projects{}

	id, err := p.Create(ctx, production.ProjectInput{Name: "Commande C-1"})
	if err != nil || id == "" || len(p.Created) != 1 || p.IDs[0] != id {
		t.Fatalf("create %q %v", id, err)
	}
	if err := p.Delete(ctx, id); err != nil || len(p.Deleted) != 1 {
		t.Fatalf("delete %v", err)
	}
	if nid, err := p.CreateNeed(ctx, id, production.NeedInput{Description: "Blank"}); err != nil || nid == "" || len(p.Needs) != 1 || p.Needs[0].ProjectID != id {
		t.Fatalf("need %q %v", nid, err)
	}

	boom := errors.New("boom")
	p.Fail, p.FailNeed = boom, boom
	if _, err := p.Create(ctx, production.ProjectInput{}); !errors.Is(err, boom) || p.Fail != nil {
		t.Fatalf("a failed creation must reset the failure: %v", err)
	}
	if _, err := p.CreateNeed(ctx, id, production.NeedInput{}); !errors.Is(err, boom) || p.FailNeed != nil || len(p.Needs) != 1 {
		t.Fatalf("a failed need must reset the failure: %v", err)
	}
}
