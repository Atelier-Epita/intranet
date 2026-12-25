package catalog

import "slices"

// crud returns read/create/update/delete permissions for a resource.
func crud(prefix string, scope Scope) []Permission {
	return []Permission{
		{Name: prefix + ".read", Scope: scope},
		{Name: prefix + ".create", Scope: scope},
		{Name: prefix + ".update", Scope: scope},
		{Name: prefix + ".delete", Scope: scope},
	}
}

// crudSensitive is crud with step-up required on the given actions (e.g. "create").
func crudSensitive(prefix string, scope Scope, actions ...string) []Permission {
	out := crud(prefix, scope)
	for i := range out {
		out[i].Sensitive = slices.Contains(actions, out[i].Action())
	}
	return out
}

func join(groups ...[]Permission) []Permission {
	var out []Permission
	for _, g := range groups {
		out = append(out, g...)
	}
	return out
}

var permissions = join(
	// Authorization.
	crudSensitive("authz.role", Global, "create", "update", "delete"),
	[]Permission{
		{Name: "authz.role.assign", Scope: Global, Sensitive: true},
		{Name: "authz.apikey.read", Scope: Global, Elevated: true},
		{Name: "authz.apikey.revoke", Scope: Global, Elevated: true},
		{Name: "authz.login.read", Scope: Global},
	},
	// Members.
	crudSensitive("members.member", Global, "create", "delete"),
	[]Permission{
		{Name: "members.member.read_private", Scope: Global},
		{Name: "members.member.export", Scope: Global, Sensitive: true},
		{Name: "members.member.force_delete", Scope: Global, Sensitive: true},
		{Name: "members.status.manage", Scope: Global},
		{Name: "members.training.manage", Scope: Global},
		{Name: "members.training.validate", Scope: Global},
		{Name: "members.document.manage", Scope: Global},
	},
	// Audit.
	[]Permission{{Name: "audit.record.read", Scope: Global}},
	// Settings.
	[]Permission{{Name: "settings.organization.update", Scope: Global, Sensitive: true}, {Name: "settings.site.manage", Scope: Global, Sensitive: true}},
	// Inventory.
	crud("inventory.item", Project),
	crud("inventory.location", Global),
	[]Permission{
		{Name: "inventory.item.read_all", Scope: Global, Elevated: true},
		{Name: "inventory.item.read_cost", Scope: Project},
		{Name: "inventory.stock.adjust", Scope: Project},
		{Name: "inventory.stock.reserve", Scope: Project},
		{Name: "inventory.maintenance.manage", Scope: Global},
		{Name: "inventory.issue.report", Scope: Project},
		{Name: "inventory.issue.handle", Scope: Global},
		{Name: "inventory.label.print", Scope: Project},
	},
	// Borrowing.
	crud("borrowing.sheet", Global),
	[]Permission{
		{Name: "borrowing.sheet.approve", Scope: Global},
		{Name: "borrowing.sheet.read_all", Scope: Global, Elevated: true},
		{Name: "borrowing.identity.read", Scope: Global},
		{Name: "borrowing.person.manage", Scope: Global},
	},
	// Events.
	crud("events.event", Project),
	[]Permission{
		{Name: "events.event.read_private", Scope: Project},
		{Name: "events.event.manage_all", Scope: Global, Elevated: true},
		{Name: "events.calendar.manage", Scope: Global},
	},
	// Projects.
	crud("projects.project", Project),
	[]Permission{
		{Name: "projects.project.read_all", Scope: Global, Elevated: true},
		{Name: "projects.project.manage_roles", Scope: Project},
		{Name: "projects.apikey.manage", Scope: Project},
		{Name: "projects.file.read", Scope: Project},
		{Name: "projects.file.write", Scope: Project},
		{Name: "projects.preset.manage", Scope: Global},
	},
	// Production items and tasks: project roles grant them on their own project.
	[]Permission{
		{Name: "projects.item.read", Scope: Project},
		{Name: "projects.item.update", Scope: Project},
		{Name: "projects.item.update_task", Scope: Project},
		{Name: "projects.item.report_failure", Scope: Project},
		{Name: "projects.item.print", Scope: Project},
	},
	// Finance.
	crud("finance.customer", Global),
	crud("finance.supplier", Global),
	crud("finance.quote", Project),
	crud("finance.invoice", Project),
	[]Permission{
		{Name: "finance.invoice.issue", Scope: Global},
		{Name: "finance.invoice.import", Scope: Global, Elevated: true},
		{Name: "finance.payment.read", Scope: Project},
		{Name: "finance.payment.record", Scope: Global},
		{Name: "finance.payment.import", Scope: Global, Elevated: true},
		{Name: "finance.payment.confirm", Scope: Global},
		{Name: "finance.purchase.request", Scope: Project},
		{Name: "finance.purchase.read", Scope: Project},
		{Name: "finance.purchase.approve", Scope: Global},
		{Name: "finance.received_invoice.read", Scope: Global},
		{Name: "finance.received_invoice.process", Scope: Global},
		{Name: "finance.expense.submit", Scope: Global},
		{Name: "finance.expense.approve", Scope: Global},
		{Name: "finance.budget.manage", Scope: Global},
		{Name: "finance.account.read", Scope: Global},
		{Name: "finance.account.manage", Scope: Global, Sensitive: true},
		{Name: "finance.export.run", Scope: Global},
		{Name: "finance.journal.close", Scope: Global, Sensitive: true},
		{Name: "finance.template.manage", Scope: Global, Sensitive: true}, // the template can show other bank details
	},
	// Sales (the catalogue is organisation-wide: categories use the product permissions).
	crud("sales.product", Global),
	crud("sales.asset", Global),
	crud("sales.promotion", Global),
	crud("sales.order", Global),
	[]Permission{{Name: "sales.order.confirm", Scope: Global}, {Name: "sales.order.cancel", Scope: Global}, {Name: "sales.dashboard.read", Scope: Global}},
	// Devices.
	crud("devices.device", Global),
	[]Permission{{Name: "devices.job.submit", Scope: Project}, {Name: "devices.file.manage", Scope: Project}},
	// Notifications.
	[]Permission{{Name: "notifications.webhook.manage", Scope: Global}, {Name: "notifications.broadcast.send", Scope: Global}},
	// Discord: guild permissions are delegable per guild (atl:discord:*:guild/<guildID>).
	[]Permission{
		{Name: "discord.guild.authorize", Scope: Global, Sensitive: true},
		{Name: "discord.guild.read", Scope: Global},
		{Name: "discord.guild.update", Scope: Global},
	},
)
