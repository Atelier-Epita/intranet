// Package project implements the project aggregate (event sourced): details, lifecycle,
// default project roles provisioning in authz and the denormalised member list.
package project

import (
	"slices"
	"strings"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/pkg/text"
)

// Statuses.
const (
	StatusDraft     = "draft"
	StatusQuote     = "quoted"
	StatusOngoing   = "in_progress"
	StatusDelivered = "delivered"
	StatusInvoiced  = "invoiced"
	StatusClosed    = "closed"
	StatusCancelled = "cancelled"
)

// transitions lists the statuses reachable from each status (cancelled from any non-final one).
var transitions = map[string][]string{
	StatusDraft:     {StatusQuote, StatusOngoing, StatusCancelled},
	StatusQuote:     {StatusDraft, StatusOngoing, StatusCancelled},
	StatusOngoing:   {StatusDelivered, StatusCancelled},
	StatusDelivered: {StatusInvoiced, StatusClosed, StatusCancelled},
	StatusInvoiced:  {StatusClosed, StatusCancelled},
}

// ValidStatus reports whether s is a known status.
func ValidStatus(s string) bool {
	_, ok := transitions[s]
	return ok || s == StatusClosed || s == StatusCancelled
}

// CanTransition reports whether a project may move from one status to another.
func CanTransition(from, to string) bool { return slices.Contains(transitions[from], to) }

// Provisioning states of the default project roles.
const (
	RolesPending = "pending"
	RolesReady   = "ready"
)

// Default project role names.
const (
	RoleManager     = "Responsable" //nolint:misspell // French role name
	RoleParticipant = "Participant"
)

// Limits.
const (
	MaxName        = 200
	MaxDescription = 5000
	MaxTags        = 20
	MaxTag         = 32
)

// Roles is the provisioning state of the default project roles.
type Roles struct {
	State         string     `bson:"state" json:"state"`
	ManagerID     string     `bson:"manager_role_id,omitempty" json:"manager_role_id,omitempty"`
	ParticipantID string     `bson:"participant_role_id,omitempty" json:"participant_role_id,omitempty"`
	Attempts      int        `bson:"attempts" json:"attempts"`
	LastError     string     `bson:"last_error,omitempty" json:"last_error,omitempty"`
	NextAttemptAt *time.Time `bson:"next_attempt_at,omitempty" json:"next_attempt_at,omitempty"`
}

// Capabilities tells what the caller may do on a project.
type Capabilities struct {
	Update        bool `json:"update"`
	Delete        bool `json:"delete"`
	ManageRoles   bool `json:"manage_roles"`
	ManageAPIKeys bool `json:"manage_api_keys"`
	FilesRead     bool `json:"files_read"`
	FilesWrite    bool `json:"files_write"`
	EditNeeds     bool `json:"edit_needs"`
}

// Project is the current-state document.
type Project struct {
	ID          string `bson:"_id" json:"id"`
	Version     int64  `bson:"version" json:"version"`
	SiteID      string `bson:"site_id" json:"site_id"`
	Name        string `bson:"name" json:"name"`
	Description string `bson:"description" json:"description"`
	OwnerID     string `bson:"owner_id" json:"owner_id"`
	OwnerErased bool   `bson:"owner_erased,omitempty" json:"owner_erased,omitempty"`
	Status      string `bson:"status" json:"status"`
	CustomerID  string `bson:"customer_id,omitempty" json:"customer_id,omitempty"`
	// OrderID is the sales order the project was created from (fixed at creation).
	OrderID string `bson:"order_id,omitempty" json:"order_id,omitempty"`
	// Modules are the parts of the project shown, in order; hiding one keeps its data.
	Modules []string `bson:"modules" json:"modules"`
	// DefaultModule is the one the project opens on (the overview when empty), PresetID the preset
	// it was created from.
	DefaultModule   string     `bson:"default_module,omitempty" json:"default_module,omitempty"`
	PresetID        string     `bson:"preset_id,omitempty" json:"preset_id,omitempty"`
	Tags            []string   `bson:"tags" json:"tags"`
	MemberIDs       []string   `bson:"member_ids" json:"member_ids"`
	Roles           Roles      `bson:"roles" json:"roles"`
	SearchTerms     []string   `bson:"search_terms" json:"-"`
	CreatedAt       time.Time  `bson:"created_at" json:"created_at"`
	UpdatedAt       time.Time  `bson:"updated_at" json:"updated_at"`
	StatusChangedAt *time.Time `bson:"status_changed_at,omitempty" json:"status_changed_at,omitempty"`
	DeletedAt       *time.Time `bson:"deleted_at" json:"-"`
	PurgeAt         *time.Time `bson:"purge_at,omitempty" json:"-"`
	// KeysRevokedAt is when the API keys of a deleted project were revoked.
	KeysRevokedAt *time.Time    `bson:"keys_revoked_at,omitempty" json:"-"`
	Capabilities  *Capabilities `bson:"-" json:"capabilities,omitempty"`
}

// ARN returns the resource identifier of p.
func (p Project) ARN() arn.ARN { return arn.Project(p.SiteID, p.ID) }

// SubARN returns the identifier of a sub-resource (need, product, cost) of p.
func (p Project) SubARN(typ, id string) arn.ARN {
	return arn.New("projects", p.SiteID, "project", p.ID, typ, id)
}

// Parents returns the authz parents of p (its site).
func (p Project) Parents() []arn.ARN { return []arn.ARN{arn.Site(p.SiteID)} }

// GrantPattern returns the ARN pattern covering p and its resources (project role grants).
func (p Project) GrantPattern() string { return p.ARN().String() + "/*" }

// IsOwner reports whether uid is the (not erased) owner of p.
func (p Project) IsOwner(uid string) bool { return uid != "" && uid == p.OwnerID && !p.OwnerErased }

// IsMember reports whether uid belongs to p (owner or project role holder).
func (p Project) IsMember(uid string) bool { return uid != "" && slices.Contains(p.MemberIDs, uid) }

// NormalizeTags trims, folds and deduplicates tags; ok is false when a tag is invalid.
func NormalizeTags(in []string) ([]string, bool) {
	out := []string{}
	for _, t := range in {
		t = strings.ToLower(strings.TrimSpace(t))
		if t == "" || len([]rune(t)) > MaxTag {
			return nil, false
		}
		if !slices.Contains(out, t) {
			out = append(out, t)
		}
	}
	return out, len(out) <= MaxTags
}

// Input holds the fields of a new project.
type Input struct {
	Name        string   `json:"name" binding:"required,max=200"`
	Description string   `json:"description" binding:"max=5000"`
	SiteID      string   `json:"site_id" binding:"required,max=64"`
	CustomerID  string   `json:"customer_id" binding:"max=32"`
	OrderID     string   `json:"order_id" binding:"max=26"`
	Tags        []string `json:"tags" binding:"max=20"`
	// PresetID is the preset giving the modules, tags and first needs. Without it nor Modules, the
	// default preset applies.
	PresetID string `json:"preset_id" binding:"max=26"`
	// Modules replaces the modules of the preset.
	Modules []string `json:"modules" binding:"max=8"`
	// DefaultModule comes from the preset.
	DefaultModule string `json:"-"`
}

// Patch holds editable fields; nil fields are kept.
type Patch struct {
	Name        *string   `json:"name" binding:"omitempty,max=200"`
	Description *string   `json:"description" binding:"omitempty,max=5000"`
	CustomerID  *string   `json:"customer_id" binding:"omitempty,max=32"`
	Tags        *[]string `json:"tags" binding:"omitempty,max=20"`
	Modules     *[]string `json:"modules" binding:"omitempty,max=8"`
}

// validate checks and normalises the editable fields of p.
func validate(p *Project) error {
	fields := map[string]string{}
	p.Name = strings.TrimSpace(p.Name)
	p.Description = strings.TrimSpace(p.Description)
	if p.Name == "" || len([]rune(p.Name)) > MaxName {
		fields["name"] = "required"
	}
	if len([]rune(p.Description)) > MaxDescription {
		fields["description"] = "max"
	}
	if !arn.ValidSlug(p.SiteID) {
		fields["site_id"] = "invalid"
	}
	if p.CustomerID != "" && !ids.Valid(p.CustomerID) {
		fields["customer_id"] = "invalid"
	}
	if p.OrderID != "" && !ids.Valid(p.OrderID) {
		fields["order_id"] = "invalid"
	}
	if !ValidModules(p.Modules) {
		fields["modules"] = "invalid"
	}
	if !slices.Contains(p.Modules, p.DefaultModule) {
		p.DefaultModule = ""
	}
	tags, ok := NormalizeTags(p.Tags)
	if !ok {
		fields["tags"] = "invalid"
	}
	p.Tags = tags
	if len(fields) > 0 {
		return problem.Validation(fields)
	}
	p.SearchTerms = text.Terms(append([]string{p.Name}, p.Tags...)...)
	return nil
}
