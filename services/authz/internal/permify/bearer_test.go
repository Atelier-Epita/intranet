package permify

import (
	"context"
	"testing"
)

func TestBearer(t *testing.T) {
	md, err := bearer("secret").GetRequestMetadata(context.Background())
	if err != nil || md["authorization"] != "Bearer secret" {
		t.Fatalf("metadata: %v %v", md, err)
	}
	if bearer("secret").RequireTransportSecurity() {
		t.Fatal("plaintext gRPC must not require transport security")
	}
}
