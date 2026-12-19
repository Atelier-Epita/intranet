package store

import (
	"context"
	"testing"

	"google.golang.org/protobuf/types/known/emptypb"
)

func TestSessionReopen(t *testing.T) {
	s := open(t)
	ctx := context.Background()

	// The server forgets the session while the client still holds it, as after an immudb
	// restart or a missed heartbeat.
	if _, err := s.c.GetServiceClient().CloseSession(ctx, &emptypb.Empty{}); err != nil {
		t.Fatal(err)
	}
	if err := s.Ping(ctx); err != nil {
		t.Fatalf("ping after server-side loss: %v", err)
	}

	// A failed reopen leaves the client disconnected; the next call reconnects.
	_ = s.c.CloseSession(ctx)
	if err := s.Ping(ctx); err != nil {
		t.Fatalf("ping after disconnect: %v", err)
	}
	if !s.c.IsConnected() {
		t.Fatal("not reconnected")
	}
}
