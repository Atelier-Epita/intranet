// Package model defines the search documents and the indexed resource types.
package model

import (
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

// Service is the name of the search service (audit records, principal subject).
const Service = "search"

// Resource types (API `type` values, English identifiers).
const (
	TypeMember   = "member"
	TypeItem     = "item"
	TypeLocation = "location"
	TypeEvent    = "event"
	TypeProject  = "project"
	TypeSheet    = "sheet"
	TypeCustomer = "customer"
	TypeSupplier = "supplier"
	TypeQuote    = "quote"
	TypeInvoice  = "invoice"
	TypePurchase = "purchase"
)

// Types lists every indexed type, in the display order of grouped results.
var Types = []string{
	TypeMember, TypeProject, TypeItem, TypeLocation, TypeEvent, TypeSheet,
	TypeCustomer, TypeSupplier, TypeQuote, TypeInvoice, TypePurchase,
}

// ValidType reports whether t is an indexed type.
func ValidType(t string) bool { return slices.Contains(Types, t) }

var idRe = regexp.MustCompile(`^[0-9A-Za-z_-]{1,64}$`)

// ValidID reports whether s looks like a resource ID (ULID, Keycloak UUID).
func ValidID(s string) bool { return idRe.MatchString(s) }

// ACL holds what the query needs to filter a document beyond the authz scopes.
type ACL struct {
	// Visibility is the event visibility (public or private).
	Visibility string `json:"visibility,omitempty"`
	// CreatorID is the creator (event, sheet) or requester (purchase) user ID.
	CreatorID string `json:"creator_id,omitempty"`
	// InviteeIDs, InviteeRoleIDs and InviteeProjectRoleIDs are the private event invitations.
	InviteeIDs            []string `json:"invitee_ids,omitempty"`
	InviteeRoleIDs        []string `json:"invitee_role_ids,omitempty"`
	InviteeProjectRoleIDs []string `json:"invitee_project_role_ids,omitempty"`
	// ReadPrivateHolders opens a private event to the holders of events.event.read_private.
	ReadPrivateHolders bool `json:"read_private_holders,omitempty"`
	// MemberIDs are the project members (owner included).
	MemberIDs []string `json:"member_ids,omitempty"`
	// BorrowerID is the member borrower of a sheet (external borrowers are never indexed).
	BorrowerID string `json:"borrower_id,omitempty"`
}

// Document is a search document. Only non-private data is stored.
type Document struct {
	Type      string   `json:"type"`
	ID        string   `json:"id"`
	Title     string   `json:"title"`
	Subtitle  string   `json:"subtitle,omitempty"`
	Keywords  []string `json:"keywords,omitempty"`
	Body      string   `json:"body,omitempty"`
	SiteID    string   `json:"site_id,omitempty"`
	ProjectID string   `json:"project_id,omitempty"`
	URL       string   `json:"url"`
	ACL       ACL      `json:"acl"`
}

// Key is the OpenSearch document ID.
func (d Document) Key() string { return Key(d.Type, d.ID) }

// Key returns the OpenSearch document ID of a resource.
func Key(typ, id string) string { return typ + ":" + id }

// Result is a search hit as returned by the API.
type Result struct {
	Type     string `json:"type"`
	ID       string `json:"id"`
	Title    string `json:"title"`
	Subtitle string `json:"subtitle,omitempty"`
	URL      string `json:"url"`
}

// Clip trims s and cuts it to at most n runes.
func Clip(s string, n int) string {
	s = strings.TrimSpace(s)
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	return strings.TrimSpace(string([]rune(s)[:n])) + "…"
}

// Compact returns the non-empty trimmed values of vs.
func Compact(vs ...string) []string {
	var out []string
	for _, v := range vs {
		if v = strings.TrimSpace(v); v != "" {
			out = append(out, v)
		}
	}
	return out
}

// Join joins the non-empty values of vs with " · ".
func Join(vs ...string) string { return strings.Join(Compact(vs...), " · ") }
