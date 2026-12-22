package store_test

import (
	"context"
	"testing"

	"github.com/Atelier-Epita/intranet/services/notifications/internal/testenv"
)

// TestCreator: a redelivered event must not change who is told that the invoice was paid.
func TestCreator(t *testing.T) {
	st, ctx := testenv.New(t).Store, context.Background()
	for _, user := range []string{"u1", "u2"} {
		if err := st.SetCreator(ctx, "F1", user); err != nil {
			t.Fatal(err)
		}
	}
	if c, err := st.Creator(ctx, "F1"); err != nil || c != "u1" {
		t.Fatalf("creator: %q %v", c, err)
	}
	if c, err := st.Creator(ctx, "F9"); err != nil || c != "" {
		t.Fatalf("unknown invoice: %q %v", c, err)
	}
}
