package roles

import (
	"errors"
	"net/http"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/eventstore"
	"github.com/Atelier-Epita/intranet/pkg/problem"
)

func TestConflict(t *testing.T) {
	if got := problem.From(conflict(eventstore.ErrConcurrency)).Status; got != http.StatusConflict {
		t.Errorf("concurrency: %d", got)
	}
	if got := problem.From(conflict(errors.New("x"))).Status; got != http.StatusInternalServerError {
		t.Errorf("other: %d", got)
	}
}
