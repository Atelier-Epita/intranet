package catalog

import (
	"slices"
	"testing"
)

func TestCatalog(t *testing.T) {
	all := All()
	if len(all) == 0 || !slices.IsSortedFunc(all, func(a, b Permission) int {
		if a.Name < b.Name {
			return -1
		}
		return 1
	}) {
		t.Fatal("catalog empty or unsorted")
	}
	p, ok := Get("inventory.item.update")
	if !ok || p.Service() != "inventory" || p.ResourceType() != "inventory_item" || p.Action() != "update" ||
		p.Relation() != "inventory_item_update" || p.Scope != Project {
		t.Fatalf("unexpected %+v", p)
	}
	if _, ok := Get("nope.nope.nope"); ok {
		t.Fatal("unknown permission found")
	}
	if !slices.Contains(ResourceTypes(), "finance_invoice") || slices.Contains(ProjectResourceTypes(), "members_member") {
		t.Fatal("resource types")
	}
	if p, _ := Get("finance.payment.read"); p.Scope != Project || !slices.Contains(ProjectResourceTypes(), "finance_payment") {
		t.Fatal("payment read must be project scoped")
	}
	for _, name := range []string{"discord.guild.authorize", "finance.account.manage", "finance.journal.close", "finance.template.manage", "settings.organization.update", "authz.role.assign", "members.member.create", "members.member.delete"} {
		if p, _ := Get(name); p.Scope != Global || !p.Sensitive {
			t.Fatalf("%s must be global and sensitive", name)
		}
	}
	for _, name := range []string{"finance.account.read", "audit.record.read", "authz.login.read", "members.member.read", "finance.payment.record", "discord.guild.read", "discord.guild.update"} {
		if p, _ := Get(name); p.Sensitive {
			t.Fatalf("%s must not require step-up", name)
		}
	}
	for _, p := range all {
		if p.Scope == Project && p.Service() == "members" {
			t.Errorf("members permissions must be global: %s", p.Name)
		}
		if p.Scope == Project && p.Elevated {
			t.Errorf("elevated permissions must be global: %s", p.Name)
		}
	}
}
