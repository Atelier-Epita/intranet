package catalog

// crud returns read/create/update/delete permissions for a resource.
func crud(prefix string, scope Scope) []Permission {
	return []Permission{
		{Name: prefix + ".read", Scope: scope},
		{Name: prefix + ".create", Scope: scope},
		{Name: prefix + ".update", Scope: scope},
		{Name: prefix + ".delete", Scope: scope},
	}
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
	crud("authz.role", Global),
	[]Permission{
		{Name: "authz.role.assign", Scope: Global},
		{Name: "authz.apikey.read", Scope: Global, Elevated: true},
		{Name: "authz.apikey.revoke", Scope: Global, Elevated: true},
		{Name: "authz.login.read", Scope: Global, Sensitive: true},
	},
	// Members.
	crud("members.member", Global),
	[]Permission{
		{Name: "members.member.read_private", Scope: Global, Sensitive: true},
		{Name: "members.member.export", Scope: Global, Sensitive: true},
		{Name: "members.member.force_delete", Scope: Global, Sensitive: true},
		{Name: "members.status.manage", Scope: Global},
		{Name: "members.training.manage", Scope: Global},
		{Name: "members.training.validate", Scope: Global},
	},
	// Audit.
	[]Permission{{Name: "audit.record.read", Scope: Global, Sensitive: true}},
	// Settings.
	[]Permission{{Name: "settings.organization.update", Scope: Global}, {Name: "settings.site.manage", Scope: Global}},
	// Inventory.
	crud("inventory.item", Project),
	crud("inventory.location", Global),
	[]Permission{
		{Name: "inventory.item.read_all", Scope: Global, Elevated: true},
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
		{Name: "borrowing.identity.read", Scope: Global, Sensitive: true},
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
	},
	// Finance.
	crud("finance.customer", Global),
	crud("finance.supplier", Global),
	crud("finance.quote", Project),
	crud("finance.invoice", Project),
	[]Permission{
		{Name: "finance.invoice.issue", Scope: Global, Sensitive: true},
		{Name: "finance.invoice.import", Scope: Global, Elevated: true},
		{Name: "finance.payment.read", Scope: Project},
		{Name: "finance.payment.record", Scope: Global, Sensitive: true},
		{Name: "finance.payment.import", Scope: Global, Elevated: true},
		{Name: "finance.payment.confirm", Scope: Global, Sensitive: true},
		{Name: "finance.purchase.request", Scope: Project},
		{Name: "finance.purchase.read", Scope: Project},
		{Name: "finance.purchase.approve", Scope: Global, Sensitive: true},
		{Name: "finance.expense.submit", Scope: Global},
		{Name: "finance.expense.approve", Scope: Global, Sensitive: true},
		{Name: "finance.budget.manage", Scope: Global, Sensitive: true},
		{Name: "finance.account.read", Scope: Global, Sensitive: true},
		{Name: "finance.account.manage", Scope: Global, Sensitive: true},
		{Name: "finance.export.run", Scope: Global, Sensitive: true},
	},
	// Sales (the catalogue is organisation-wide: categories use the product permissions).
	crud("sales.product", Global),
	crud("sales.asset", Global),
	crud("sales.promotion", Global),
	crud("sales.order", Global),
	[]Permission{{Name: "sales.order.confirm", Scope: Global}, {Name: "sales.order.cancel", Scope: Global}, {Name: "sales.dashboard.read", Scope: Global}},
	// Production items and tasks: project roles grant them on their own project.
	[]Permission{
		{Name: "sales.item.read", Scope: Project},
		{Name: "sales.item.update", Scope: Project},
		{Name: "sales.item.update_task", Scope: Project},
		{Name: "sales.item.report_failure", Scope: Project},
		{Name: "sales.item.print", Scope: Project},
	},
	// Devices.
	crud("devices.device", Global),
	[]Permission{{Name: "devices.job.submit", Scope: Project}, {Name: "devices.file.manage", Scope: Project}},
	// Notifications.
	[]Permission{{Name: "notifications.webhook.manage", Scope: Global}, {Name: "notifications.broadcast.send", Scope: Global}},
)
