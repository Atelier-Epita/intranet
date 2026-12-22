package training_test

import (
	"context"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/services/members/internal/testenv"
	"github.com/Atelier-Epita/intranet/services/members/internal/training"
)

func TestStoreUnavailable(t *testing.T) {
	e := testenv.New(t)
	ts := e.Trainings
	ctx, cancel := context.WithCancel(testenv.As("validator"))
	cancel()
	calls := map[string]func() error{
		"get type":    func() error { _, err := ts.GetType(ctx, "t1"); return err },
		"list types":  func() error { _, err := ts.ListTypes(ctx, "", 10); return err },
		"create type": func() error { _, err := ts.CreateType(ctx, training.TypeInput{Name: "Laser"}); return err },
		"update type": func() error { _, err := ts.UpdateType(ctx, "t1", training.TypeInput{Name: "Laser"}); return err },
		"validate":    func() error { _, err := ts.Validate(ctx, "m1", "t1", time.Time{}); return err },
		"list member": func() error { _, err := ts.ListForMember(ctx, "m1", "", 10); return err },
		"expiring": func() error {
			_, err := ts.Expiring(ctx, authzclient.Scope{Sites: []string{"paris"}}, time.Hour, "", 10)
			return err
		},
		"get validation": func() error { _, err := ts.GetValidation(ctx, "m1", "v1"); return err },
	}
	for name, call := range calls {
		t.Run(name, func(t *testing.T) {
			if err := call(); code(err) != "unavailable" {
				t.Fatalf("got %v, want unavailable", err)
			}
		})
	}
}
