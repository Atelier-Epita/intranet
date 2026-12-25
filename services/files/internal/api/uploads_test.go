package api

import (
	"strings"
	"testing"

	"github.com/Atelier-Epita/intranet/services/files/internal/file"
)

// TestMyUploads: the service is asked for the files of the caller, and a file about someone else shows
// neither its owner nor its name.
func TestMyUploads(t *testing.T) {
	const me, other = "00000000-0000-4000-8000-0000000000b2", "00000000-0000-4000-8000-0000000000c3"
	for name, tc := range map[string]struct {
		owner, typ string
		named      bool
	}{
		"item":        {owner, "inventory.item", true},
		"own profile": {"atl:members:*:member/" + me, "members.member", true},
		"own copy":    {"atl:members:*:member/" + me + "/signature/01J", "members.signature", true},
		"profile":     {"atl:members:*:member/" + other, "members.member", false},
		"sheet":       {"atl:borrowing:paris:sheet/01J", "borrowing.sheet", false},
		"invoice":     {"atl:finance:paris:invoice/01J", "finance.invoice", false},
		"order":       {"atl:sales:paris:order/01J", "sales.order", false},
		"malformed":   {"nope/" + other, `""`, false},
	} {
		f := &fakeFiles{uploads: []file.File{{ID: "01J", Name: "Dupont.pdf", Owner: tc.owner, UploadedBy: me, SHA256: "HASH"}}}
		got := newAPI(t, f).Own("/v1/files/me/uploads", me)
		if f.user != me || len(got) != 1 {
			t.Fatalf("%s: files of %q: %s", name, f.user, got)
		}
		body := string(got[0])
		if !strings.Contains(body, tc.typ) || strings.Contains(body, "Dupont") != tc.named || strings.Contains(body, other) || strings.Contains(body, "HASH") {
			t.Errorf("%s: %s", name, body)
		}
	}
}
