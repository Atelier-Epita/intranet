package mfatest

import (
	"encoding/json"
	"testing"
)

func TestAuthenticator(t *testing.T) {
	a := New("localhost", "http://localhost")
	if c := Challenge([]byte(`{"challenge":"abc"}`)); c != "abc" {
		t.Fatalf("challenge = %q", c)
	}
	for name, raw := range map[string][]byte{"register": a.Register("abc"), "assert": a.Assert("abc")} {
		var m map[string]any
		if err := json.Unmarshal(raw, &m); err != nil || m["id"] != b64(a.ID) {
			t.Errorf("%s: %v %v", name, m, err)
		}
	}
	if a.count != 1 {
		t.Errorf("sign counter = %d, want 1", a.count)
	}
}

func TestChallengePanicsOnBadJSON(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("expected panic")
		}
	}()
	Challenge([]byte("{"))
}
