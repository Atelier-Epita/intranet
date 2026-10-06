// Package model defines the authz domain types shared by the store, commands and decisions.
package model

import (
	"time"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/principal"
)

// Service is the service name used in events, audit records and ARNs.
const Service = "authz"

// RoleScope tells whether a role is global or bound to one project.
type RoleScope string

// Role scopes.
const (
	ScopeGlobal  RoleScope = "global"
	ScopeProject RoleScope = "project"
)

// SubjectKind is the kind of a role member.
type SubjectKind string

// Subject kinds.
const (
	SubjectUser   SubjectKind = "user"
	SubjectAPIKey SubjectKind = "api_key"
)

// Valid reports whether k is a known subject kind.
func (k SubjectKind) Valid() bool { return k == SubjectUser || k == SubjectAPIKey }

// Source tells where an assignment comes from.
type Source string

// Assignment sources.
const (
	SourceManual   Source = "manual"
	SourceKeycloak Source = "keycloak"
)

// Grant gives a permission on the resources matched by an ARN pattern.
type Grant struct {
	Permission string `bson:"permission" json:"permission" binding:"required,max=96"`
	Resource   string `bson:"resource" json:"resource" binding:"required,max=256"`
}

// Role is a named set of grants assigned to users and API keys.
type Role struct {
	ID           string     `bson:"_id" json:"id"`
	Name         string     `bson:"name" json:"name"`
	Description  string     `bson:"description,omitempty" json:"description,omitempty"`
	Scope        RoleScope  `bson:"scope" json:"scope"`
	ProjectID    string     `bson:"project_id,omitempty" json:"project_id,omitempty"`
	KeycloakRole string     `bson:"keycloak_role,omitempty" json:"keycloak_role,omitempty"`
	System       bool       `bson:"system" json:"system"`
	Grants       []Grant    `bson:"grants" json:"grants"`
	Version      int64      `bson:"version" json:"version"`
	CreatedAt    time.Time  `bson:"created_at" json:"created_at"`
	UpdatedAt    time.Time  `bson:"updated_at" json:"updated_at"`
	DeletedAt    *time.Time `bson:"deleted_at" json:"-"`
}

// ARN returns the role resource identifier.
func (r Role) ARN() arn.ARN { return RoleARN(r.ID) }

// RoleARN returns the identifier of a role.
func RoleARN(id string) arn.ARN { return arn.New(Service, arn.Wildcard, "role", id) }

// Assignment links a role to a user or an API key.
type Assignment struct {
	ID          string      `bson:"_id" json:"id"`
	RoleID      string      `bson:"role_id" json:"role_id"`
	SubjectKind SubjectKind `bson:"subject_kind" json:"subject_kind"`
	SubjectID   string      `bson:"subject_id" json:"subject_id"`
	Source      Source      `bson:"source" json:"source"`
	Active      bool        `bson:"active" json:"active"`
	Version     int64       `bson:"version" json:"version"`
	CreatedAt   time.Time   `bson:"created_at" json:"created_at"`
	RemovedAt   *time.Time  `bson:"removed_at,omitempty" json:"removed_at,omitempty"`
}

// AssignmentARN returns the identifier of an assignment.
func AssignmentARN(id string) arn.ARN { return arn.New(Service, arn.Wildcard, "assignment", id) }

// APIKey is a hashed credential owned by a user or a project.
type APIKey struct {
	ID           string              `bson:"_id" json:"id"`
	Prefix       string              `bson:"prefix" json:"prefix"`
	Hash         string              `bson:"hash" json:"-"`
	OwnerKind    principal.OwnerKind `bson:"owner_kind" json:"owner_kind"`
	OwnerID      string              `bson:"owner_id" json:"owner_id"`
	Name         string              `bson:"name" json:"name"`
	Grants       []Grant             `bson:"grants" json:"grants"`
	AllowedCIDRs []string            `bson:"allowed_cidrs" json:"allowed_cidrs"`
	ExpiresAt    *time.Time          `bson:"expires_at,omitempty" json:"expires_at,omitempty"`
	LastUsedAt   *time.Time          `bson:"last_used_at,omitempty" json:"last_used_at,omitempty"`
	RevokedAt    *time.Time          `bson:"revoked_at,omitempty" json:"revoked_at,omitempty"`
	Version      int64               `bson:"version" json:"version"`
	CreatedAt    time.Time           `bson:"created_at" json:"created_at"`
}

// Usable reports whether the key is neither revoked nor expired at now.
func (k APIKey) Usable(now time.Time) bool {
	return k.RevokedAt == nil && (k.ExpiresAt == nil || now.Before(*k.ExpiresAt))
}

// APIKeyARN returns the identifier of an API key.
func APIKeyARN(id string) arn.ARN { return arn.New(Service, arn.Wildcard, "apikey", id) }

// Login outcomes.
const (
	LoginSuccess = "success"
	LoginFailure = "failure"
)

// Login is one login attempt.
type Login struct {
	ID        string    `bson:"_id" json:"id"`
	EventID   string    `bson:"event_id" json:"-"`
	UserID    string    `bson:"user_id,omitempty" json:"user_id,omitempty"`
	Time      time.Time `bson:"time" json:"time"`
	IP        string    `bson:"ip,omitempty" json:"ip,omitempty"`
	UserAgent string    `bson:"user_agent,omitempty" json:"user_agent,omitempty"`
	Outcome   string    `bson:"outcome" json:"outcome"`
	Reason    string    `bson:"reason,omitempty" json:"reason,omitempty"`
	Source    string    `bson:"source" json:"source"`
}

// Organization holds the association legal settings (public).
type Organization struct {
	AssociationName     string `bson:"association_name" json:"association_name" binding:"max=200"`
	LegalName           string `bson:"legal_name" json:"legal_name" binding:"max=200"`
	RNA                 string `bson:"rna" json:"rna" binding:"max=20"`
	SIRET               string `bson:"siret" json:"siret" binding:"max=20"`
	Address             string `bson:"address" json:"address" binding:"max=500"`
	PublicationDirector string `bson:"publication_director" json:"publication_director" binding:"max=200"`
	HostName            string `bson:"host_name" json:"host_name" binding:"max=200"`
	HostAddress         string `bson:"host_address" json:"host_address" binding:"max=500"`
	HostPhone           string `bson:"host_phone" json:"host_phone" binding:"max=40"`
	ContactEmail        string `bson:"contact_email" json:"contact_email" binding:"omitempty,email,max=200"`
}

// OrganizationARN identifies the organization.
var OrganizationARN = arn.New("settings", arn.Wildcard, "organization", "main")

// Site is a physical location of the association.
type Site struct {
	ID      string `bson:"_id" json:"id"`
	Name    string `bson:"name" json:"name"`
	Address string `bson:"address" json:"address"`
}

// SiteARN returns the identifier of a site.
func SiteARN(id string) arn.ARN { return arn.New("settings", id, "site", id) }

// ProjectARN returns the identifier of a project; site may be arn.Wildcard when unknown.
func ProjectARN(site, id string) arn.ARN { return arn.New("projects", site, "project", id) }
