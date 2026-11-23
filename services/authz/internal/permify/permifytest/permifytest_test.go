package permifytest

import (
	"context"
	"testing"
)

func TestStart(t *testing.T) {
	c := Start(t)
	ctx := context.Background()
	if err := c.Ping(ctx); err != nil {
		t.Fatalf("ping: %v", err)
	}
	if tuples, err := c.Read(ctx, "role"); err != nil || len(tuples) != 0 {
		t.Fatalf("fresh tenant: %v %v", tuples, err)
	}
}
