package authorizer

import (
	"maps"
	"slices"

	"github.com/Atelier-Epita/intranet/pkg/principal"
)

// access is how a service may use a permission.
type access int

const (
	// lookup only lists: the service filters or indexes with it, and is refused the action itself.
	lookup access = iota + 1
	// full also passes the checks.
	full
)

// servicePermissions are the permissions of the calls the services make on their own behalf, on every
// resource. The others hold nothing: a new call between services needs its permission here.
var servicePermissions = map[string]map[string]access{
	// Reads what it indexes; private events are only listed to those who may update or read them.
	"search": {
		"members.member.read": full, "inventory.item.read": full, "inventory.location.read": full,
		"events.event.read_private": full, "events.event.update": lookup, "projects.project.read": full,
		"borrowing.sheet.read": full, "finance.customer.read": full, "finance.supplier.read": full,
		"finance.quote.read": full, "finance.invoice.read": full, "finance.purchase.read": full,
	},
	// Reads the recipients and the training requests of a reminder.
	"notifications": {"members.member.read": full, "members.training.validate": full},
	// Manages the roles of the projects, revokes the keys of the deleted ones, and imports the production
	// plans of the orders.
	"projects": {
		"projects.project.manage_roles": full, "projects.apikey.manage": full, "authz.role.read": full,
		"sales.order.read": full,
	},
	// Prints labels and takes the consumables of a print out of the stock.
	"devices": {
		"inventory.item.read": full, "inventory.location.read": full, "inventory.stock.adjust": full,
		"projects.item.read": full,
	},
	// Attaches the signed copies to the documents of finance; borrowing and members let it do so by name.
	"signatures": {"finance.quote.update": full, "finance.invoice.update": full},
	// Stores its PDFs and reads the pictures printed on its documents.
	"finance": {
		"finance.quote.read": full, "finance.invoice.read": full, "finance.invoice.update": full,
		"sales.order.read": full, "sales.product.read": full, "sales.asset.read": full,
		"projects.file.read": full, "projects.item.read": full, "finance.received_invoice.read": full,
	},
}

// serviceAccess returns how the service p may use permission, 0 when it may not.
func serviceAccess(p principal.Principal, permission string) access {
	return servicePermissions[p.ID][permission]
}

// serviceEffective returns the permissions of the service p.
func serviceEffective(p principal.Principal) []string {
	return slices.Sorted(maps.Keys(servicePermissions[p.ID]))
}

// delegatedLookups are the permissions a service may list for an absent user: those hiding the events of a
// personal calendar feed.
var delegatedLookups = map[string]bool{"events.event.read_private": true, "events.event.update": true}

// asUser returns the user whose permission a delegated principal may list, and false when it may not.
func asUser(p principal.Principal, permission string) (principal.Principal, bool) {
	if !delegatedLookups[permission] {
		return p, false
	}
	return principal.Principal{ID: p.ID, Kind: principal.KindUser, RequestID: p.RequestID}, true
}
