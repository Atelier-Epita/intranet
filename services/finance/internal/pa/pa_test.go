package pa

import (
	"context"
	"testing"

	"github.com/Atelier-Epita/intranet/services/finance/internal/invoice"
)

var _ invoice.Platform = Noop{}

func TestNoop(t *testing.T) {
	state, ref, err := Noop{}.Submit(context.Background(), invoice.Invoice{}, nil)
	if state != StateNotConfigured || ref != "" || err != nil {
		t.Fatal(state, ref, err)
	}
}
