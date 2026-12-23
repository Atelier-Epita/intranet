package roles

import (
	"context"
	"errors"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/eventstore"
)

func TestRewriteEach(t *testing.T) {
	ctx := context.Background()
	run := func(conflicts int, failure error) (int, int, error) {
		finds, left := 0, []int{1, 2}
		n, err := RewriteEach(ctx, func(context.Context) ([]int, error) { finds++; return left, nil },
			func(_ context.Context, d int) (bool, error) {
				switch {
				case d == 2 && failure != nil:
					return false, failure
				case d == 2 && conflicts > 0:
					conflicts--
					return false, conflict(eventstore.ErrConcurrency)
				}
				left = left[1:]
				return true, nil
			})
		return n, finds, err
	}
	if n, finds, err := run(0, nil); n != 2 || finds != 1 || err != nil {
		t.Errorf("no conflict: %d %d %v", n, finds, err)
	}
	if n, finds, err := run(2, nil); n != 2 || finds != 3 || err != nil {
		t.Errorf("conflicts: %d %d %v", n, finds, err)
	}
	if n, finds, err := run(1000, nil); n != 1 || finds != maxRewrites || err == nil {
		t.Errorf("endless conflict: %d %d %v", n, finds, err)
	}
	if n, _, err := run(0, errors.New("down")); n != 1 || err == nil {
		t.Errorf("failure: %d %v", n, err)
	}
}
