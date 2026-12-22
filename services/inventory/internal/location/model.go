// Package location manages the per-site location tree (materialised paths) and its node types.
package location

import (
	"regexp"
	"strings"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/pkg/text"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/valid"
)

// Location is a node of a site tree. Path lists the IDs from the root to the node: "/<root>/.../<id>/".
type Location struct {
	ID          string    `bson:"_id" json:"id"`
	SiteID      string    `bson:"site_id" json:"site_id"`
	ParentID    string    `bson:"parent_id" json:"parent_id,omitempty"`
	Type        string    `bson:"type" json:"type"`
	Name        string    `bson:"name" json:"name"`
	NameKey     string    `bson:"name_key" json:"-"`
	Description string    `bson:"description,omitempty" json:"description,omitempty"`
	Path        string    `bson:"path" json:"path"`
	Depth       int       `bson:"depth" json:"depth"`
	ShortCode   string    `bson:"short_code,omitempty" json:"short_code"`
	SearchTerms []string  `bson:"search_terms" json:"-"`
	CreatedAt   time.Time `bson:"created_at" json:"created_at"`
	UpdatedAt   time.Time `bson:"updated_at" json:"updated_at"`
}

// Ref is a short reference to a location (breadcrumbs).
type Ref struct {
	ID   string `bson:"_id" json:"id"`
	Name string `bson:"name" json:"name"`
	Type string `bson:"type" json:"type"`
}

// View is a location with its ancestors (root first).
type View struct {
	Location
	Ancestors []Ref `json:"ancestors"`
}

// Input describes a location to create.
type Input struct {
	SiteID      string `json:"site_id"`
	ParentID    string `json:"parent_id"`
	Type        string `json:"type"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

// Patch is a partial update; nil fields are unchanged.
type Patch struct {
	Name        *string `json:"name"`
	Type        *string `json:"type"`
	Description *string `json:"description"`
}

// MaxDepth bounds the tree depth.
const MaxDepth = 12

// ARN returns the resource identifier of a location.
func ARN(site, id string) arn.ARN { return arn.New("inventory", site, "location", id) }

var keyRe = regexp.MustCompile(`^[a-z][a-z0-9_]{0,31}$`)

// NameKey folds a name for comparisons between siblings ("Étagère  1" → "etagere 1").
func NameKey(name string) string { return strings.Join(text.Tokens(name), " ") }

// IDsOf returns the IDs of a materialised path, root first.
func IDsOf(path string) []string {
	return strings.FieldsFunc(path, func(r rune) bool { return r == '/' })
}

// validName rejects "/" which separates names in CSV paths.
func validName(s string) bool {
	s = strings.TrimSpace(s)
	return s != "" && valid.Max(s, 100) && !strings.Contains(s, "/")
}

// Validate checks an input (type and parent existence are checked by the service).
func (in Input) Validate() error {
	f := valid.Fields{}
	f.Check(arn.ValidSlug(in.SiteID), "site_id", "site")
	f.Check(keyRe.MatchString(in.Type), "type", "required")
	f.Check(validName(in.Name), "name", "required")
	f.Check(len(in.ParentID) <= 64, "parent_id", "max")
	f.Check(valid.Max(in.Description, 1000), "description", "max")
	return f.Err()
}

// Validate checks a patch.
func (p Patch) Validate() error {
	f := valid.Fields{}
	if p.Name != nil {
		f.Check(validName(*p.Name), "name", "required")
	}
	if p.Type != nil {
		f.Check(keyRe.MatchString(*p.Type), "type", "required")
	}
	if p.Description != nil {
		f.Check(valid.Max(*p.Description, 1000), "description", "max")
	}
	return f.Err()
}

var (
	errNotFound       = problem.NotFound("location_not_found", "location not found")
	errParentNotFound = problem.Validation(map[string]string{"parent_id": "not_found"})
	errDuplicate      = problem.Conflict("location_exists", "a sibling location already has this name")
	errNotEmpty       = problem.Conflict("location_not_empty", "location still holds sub-locations or items")
	errCycle          = problem.Validation(map[string]string{"parent_id": "cycle"})
	errTooDeep        = problem.Validation(map[string]string{"parent_id": "too_deep"})
)

// unavailable converts a store error (nil stays nil).
func unavailable(err error) error {
	if err == nil {
		return nil
	}
	return problem.Unavailable("location store unavailable").Wrap(err)
}
