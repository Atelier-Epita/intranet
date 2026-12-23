// Package preset manages the project presets: which modules a new project shows, the one it opens on,
// its tags and its first needs.
package preset

import (
	"cmp"
	"context"
	"slices"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/clock"
	"github.com/Atelier-Epita/intranet/pkg/docstore"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/projects/internal/project"
	"github.com/Atelier-Epita/intranet/services/projects/internal/store"
	"github.com/Atelier-Epita/intranet/services/projects/internal/work"
)

// Type is the resource type of presets (ARN segment, event and audit names).
const Type = "preset"

// Purposes: what the projects are made for. Each one has a default preset.
const (
	General = "general"
	Sales   = "sales"
)

// Limits.
const (
	MaxPresets = 100
	maxNeeds   = 50
	maxName    = 100
	maxText    = 500
)

// Need is created in each project made from the preset.
type Need struct {
	Kind        string  `bson:"kind" json:"kind" binding:"required,max=32"`
	Description string  `bson:"description" json:"description" binding:"required,max=500"`
	Quantity    float64 `bson:"quantity" json:"quantity"`
	Unit        string  `bson:"unit" json:"unit" binding:"max=16"`
}

// Input holds the editable fields of a preset.
type Input struct {
	Name        string `bson:"name" json:"name" binding:"required,max=100"`
	Description string `bson:"description" json:"description" binding:"max=500"`
	Purpose     string `bson:"purpose" json:"purpose" binding:"required,oneof=general sales"`
	// Modules are the parts shown, in order; DefaultModule is the one opened first (the overview when
	// empty).
	Modules       []string `bson:"modules" json:"modules" binding:"max=8"`
	DefaultModule string   `bson:"default_module,omitempty" json:"default_module,omitempty" binding:"max=16"`
	Tags          []string `bson:"tags" json:"tags" binding:"max=20"`
	Needs         []Need   `bson:"needs" json:"needs" binding:"max=50,dive"`
	// IsDefault makes it the preset of the new projects of its purpose, instead of the previous one.
	IsDefault bool `bson:"is_default" json:"is_default"`
	Position  int  `bson:"position" json:"position" binding:"min=0,max=10000"`
}

// Preset is a model of project.
type Preset struct {
	ID        string `bson:"_id" json:"id"`
	Version   int64  `bson:"version" json:"version"`
	Input     `bson:",inline"`
	CreatedAt time.Time `bson:"created_at" json:"created_at"`
	UpdatedAt time.Time `bson:"updated_at" json:"updated_at"`
}

// ARN returns the identifier of the presets; their permission is global.
func ARN(id string) arn.ARN { return arn.New(store.Service, arn.Wildcard, Type, id) }

func (in *Input) validate() error {
	f := map[string]string{}
	in.Name, in.Description = strings.TrimSpace(in.Name), strings.TrimSpace(in.Description)
	if in.Name == "" || len([]rune(in.Name)) > maxName {
		f["name"] = "required"
	}
	if len([]rune(in.Description)) > maxText {
		f["description"] = "max"
	}
	if in.Purpose != General && in.Purpose != Sales {
		f["purpose"] = "oneof"
	}
	if in.Modules == nil {
		in.Modules = []string{}
	}
	if !project.ValidModules(in.Modules) {
		f["modules"] = "invalid"
	}
	if in.DefaultModule != "" && !slices.Contains(in.Modules, in.DefaultModule) {
		f["default_module"] = "invalid"
	}
	tags, ok := project.NormalizeTags(in.Tags)
	if in.Tags = tags; !ok {
		f["tags"] = "invalid"
	}
	if in.Needs == nil {
		in.Needs = []Need{}
	}
	if len(in.Needs) > maxNeeds {
		f["needs"] = "max"
	}
	for i, n := range in.Needs {
		in.Needs[i].Unit = cmp.Or(n.Unit, work.DefaultUnit)
		if work.CheckNeed(in.Needs[i].Patch()) != nil {
			f["needs"] = "invalid"
		}
	}
	return problem.Invalid(f)
}

// Patch returns the fields of the project need made from n.
func (n Need) Patch() work.NeedPatch {
	return work.NeedPatch{Kind: &n.Kind, Description: &n.Description, Quantity: &n.Quantity, Unit: &n.Unit}
}

// Service handles presets.
type Service struct {
	Store *store.Store
	Clock clock.Func
}

func notFound() error { return problem.NotFound("preset_not_found", "preset not found") }

// Load returns a preset.
func (s *Service) Load(ctx context.Context, id string) (Preset, error) {
	if !ids.Valid(id) {
		return Preset{}, notFound()
	}
	return store.Load[Preset](ctx, s.Store.Presets, mongox.ByID(id), notFound())
}

// List returns up to limit presets after the given one, by position then name.
func (s *Service) List(ctx context.Context, purpose, after string, limit int) ([]Preset, error) {
	all, err := store.Find[Preset](ctx, s.Store.Presets, store.Where("purpose", purpose))
	if err != nil {
		return nil, err
	}
	slices.SortFunc(all, func(a, b Preset) int {
		return cmp.Or(cmp.Compare(a.Position, b.Position), strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)), strings.Compare(a.ID, b.ID))
	})
	// There are at most MaxPresets of them: the page is cut in memory.
	if i := slices.IndexFunc(all, func(p Preset) bool { return p.ID == after }); i >= 0 {
		all = all[i+1:]
	}
	return all[:min(limit, len(all))], nil
}

func (s *Service) effect(ctx context.Context, action, event string, p Preset) docstore.Effects {
	return s.Store.Effect(ctx, docstore.Event{Type: "projects.preset." + event, Subject: p.ID,
		Data: map[string]any{"preset_id": p.ID, "name": p.Name, "purpose": p.Purpose, "is_default": p.IsDefault}},
		"projects.preset."+action, ARN(p.ID).String())
}

// put stores p; a new default takes the place of the previous one.
func (s *Service) put(ctx context.Context, p Preset) error {
	if p.IsDefault {
		if _, err := s.Store.Presets.UpdateMany(ctx,
			bson.D{{Key: "purpose", Value: p.Purpose}, {Key: "is_default", Value: true}, {Key: "_id", Value: store.By("$ne", p.ID)}},
			bson.D{{Key: "$set", Value: bson.D{{Key: "is_default", Value: false}, {Key: "updated_at", Value: p.UpdatedAt}}},
				{Key: "$inc", Value: store.By("version", 1)}}); err != nil {
			return store.Unavailable(err)
		}
	}
	return store.Put(ctx, s.Store.Presets, p.ID, p.Version, p)
}

// Create adds a preset.
func (s *Service) Create(ctx context.Context, in Input) (Preset, error) {
	if err := in.validate(); err != nil {
		return Preset{}, err
	}
	now := s.Clock.Now()
	p := Preset{ID: ids.New(), Version: 1, Input: in, CreatedAt: now, UpdatedAt: now}
	return p, s.Store.Write(ctx, Type, func(ctx context.Context) (docstore.Effects, error) {
		n, err := s.Store.Presets.CountDocuments(ctx, bson.D{})
		if err != nil {
			return docstore.Effects{}, store.Unavailable(err)
		}
		if n >= MaxPresets {
			return docstore.Effects{}, problem.Conflict("too_many_presets", "delete a preset before adding another one")
		}
		return s.effect(ctx, "create", "created", p), s.put(ctx, p)
	})
}

// Replace changes every field of a preset; version is the one the caller read (0 to skip the check).
func (s *Service) Replace(ctx context.Context, p Preset, version int64, in Input) (Preset, error) {
	if err := in.validate(); err != nil {
		return p, err
	}
	if version != 0 && version != p.Version {
		return p, problem.Conflict("concurrent_modification", "the preset was modified concurrently, retry")
	}
	if p.IsDefault && (!in.IsDefault || in.Purpose != p.Purpose) {
		return p, problem.Conflict("default_preset", "choose another default preset first")
	}
	p.Input, p.UpdatedAt = in, s.Clock.Now()
	p.Version++
	return p, s.Store.Write(ctx, Type, func(ctx context.Context) (docstore.Effects, error) {
		return s.effect(ctx, "update", "updated", p), s.put(ctx, p)
	})
}

// Delete removes a preset, unless it is a default one. The projects made from it do not change.
func (s *Service) Delete(ctx context.Context, p Preset) error {
	return s.Store.Write(ctx, Type, func(ctx context.Context) (docstore.Effects, error) {
		res, err := s.Store.Presets.DeleteOne(ctx, bson.D{{Key: "_id", Value: p.ID}, {Key: "is_default", Value: false}})
		if err != nil {
			return docstore.Effects{}, store.Unavailable(err)
		}
		if res.DeletedCount == 0 {
			if _, err := s.Load(ctx, p.ID); err != nil {
				return docstore.Effects{}, err
			}
			return docstore.Effects{}, problem.Conflict("default_preset", "choose another default preset first")
		}
		return s.effect(ctx, "delete", "deleted", p), nil
	})
}

// Apply completes the fields of a new project with its preset: the asked one or, without modules, the
// default one of its purpose. It returns the needs to add to the project.
func (s *Service) Apply(ctx context.Context, in *project.Input) ([]work.NeedPatch, error) {
	var p Preset
	switch {
	case in.PresetID != "":
		var err error
		if p, err = s.Load(ctx, in.PresetID); err != nil {
			if problem.From(err).Status == 404 {
				return nil, problem.Validation(map[string]string{"preset_id": "invalid"})
			}
			return nil, err
		}
	case in.Modules != nil:
		return nil, nil
	default:
		purpose := General
		if in.OrderID != "" {
			purpose = Sales
		}
		found, err := store.Find[Preset](ctx, s.Store.Presets, bson.D{{Key: "purpose", Value: purpose}, {Key: "is_default", Value: true}})
		if err != nil || len(found) == 0 {
			return nil, err
		}
		p = found[0]
	}
	in.PresetID, in.DefaultModule = p.ID, p.DefaultModule
	if in.Modules == nil {
		in.Modules = append([]string{}, p.Modules...)
	}
	for _, t := range p.Tags {
		if !slices.Contains(in.Tags, t) {
			in.Tags = append(in.Tags, t)
		}
	}
	needs := make([]work.NeedPatch, len(p.Needs))
	for i, n := range p.Needs {
		needs[i] = n.Patch()
	}
	return needs, nil
}
