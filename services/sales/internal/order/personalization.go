package order

import (
	"context"
	"slices"
	"strconv"
	"strings"

	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/sales/internal/catalog"
)

// File is a file as it was when it was attached to a line.
type File struct {
	ID          string `bson:"id" json:"id"`
	Name        string `bson:"name" json:"name"`
	ContentType string `bson:"content_type" json:"content_type"`
	SHA256      string `bson:"sha256" json:"sha256"`
}

// Personalization is a personalisation field filled on a line, with its label and type at the time.
type Personalization struct {
	Key   string             `bson:"key" json:"key"`
	Label string             `bson:"label" json:"label"`
	Type  string             `bson:"type" json:"type"`
	Text  string             `bson:"text,omitempty" json:"text"`
	Files catalog.List[File] `bson:"files,omitempty" json:"files"`
}

// PersonalizationInput fills a personalisation field.
type PersonalizationInput struct {
	Key     string   `json:"key"`
	Text    string   `json:"text"`
	FileIDs []string `json:"file_ids"`
}

// Files reads the metadata of files on behalf of the caller, a 404 problem when the caller may not
// read them.
type Files interface {
	Stat(ctx context.Context, id string) (File, error)
}

// fileCheck resolves the files of an order: those already on it are trusted, the others must be
// readable by the caller, or an order would open any file to its readers.
type fileCheck struct {
	files Files
	// known holds the files of the order, snapshots those whose metadata is known (nil: unreadable).
	known     map[string]bool
	snapshots map[string]*File
}

func newFileCheck(files Files, lines []Line) *fileCheck {
	c := &fileCheck{files: files, known: map[string]bool{}, snapshots: map[string]*File{}}
	for _, l := range lines {
		for _, id := range slices.Concat(l.FileIDs, l.ReceiptFileIDs) {
			c.known[id] = true
		}
		for _, p := range l.Personalization {
			for _, f := range p.Files {
				c.known[f.ID], c.snapshots[f.ID] = true, &f
			}
		}
	}
	return c
}

// stat returns the file id, nil when the caller cannot read it.
func (c *fileCheck) stat(ctx context.Context, id string) (*File, error) {
	if f, ok := c.snapshots[id]; ok {
		return f, nil
	}
	f, err := c.files.Stat(ctx, id)
	if problem.From(err).Status == 404 {
		c.snapshots[id] = nil
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	c.snapshots[id] = &f
	return &f, nil
}

// readable records an error under key when a file new to the order cannot be read by the caller.
func (c *fileCheck) readable(ctx context.Context, list []string, key string, f map[string]string) error {
	if f[key] != "" {
		return nil
	}
	for _, id := range list {
		if c.known[id] {
			continue
		}
		file, err := c.stat(ctx, id)
		if err != nil {
			return err
		}
		if file == nil {
			f[key] = "not_found"
		}
	}
	return nil
}

// personalize returns the snapshot of the fields filled by in. A field the catalogue no longer has
// can stay on a line already carrying it.
func (b *builder) personalize(ctx context.Context, in []PersonalizationInput, prev Line, fields []catalog.Field, key string) ([]Personalization, error) {
	var out []Personalization
	key += "personalization"
	if len(in) > catalog.MaxFields {
		b.f[key] = "count"
		return nil, nil
	}
	seen := map[string]bool{}
	for _, pi := range in {
		at := key + "." + pi.Key
		def, ok := fieldOf(fields, prev.Personalization, pi.Key)
		pi.Text = strings.TrimSpace(pi.Text)
		switch {
		case pi.Text == "" && len(pi.FileIDs) == 0:
			continue
		case !ok:
			b.f[at] = "unknown"
		case seen[pi.Key]:
			b.f[at] = "duplicate"
		case def.Type == catalog.FieldText && len(pi.FileIDs) > 0, def.Type != catalog.FieldText && pi.Text != "":
			b.f[at] = "invalid"
		case len([]rune(pi.Text)) > def.MaxLength && pi.Text != "":
			b.f[at] = "max"
		case len(pi.FileIDs) > def.MaxFiles:
			b.f[at] = "count"
		}
		seen[pi.Key] = true
		if b.f[at] != "" {
			continue
		}
		p := Personalization{Key: def.Key, Label: def.Label, Type: def.Type, Text: pi.Text}
		for _, id := range pi.FileIDs {
			f, err := b.file(ctx, id, def.Type, at)
			if err != nil {
				return nil, err
			}
			if f != nil {
				p.Files = append(p.Files, *f)
			}
		}
		b.measure(p, at)
		out = append(out, p)
	}
	return out, nil
}

// measure adds p to the totals of the order, refusing what finance could not take.
func (b *builder) measure(p Personalization, key string) {
	before := len(b.fileIDs)
	for _, f := range p.Files {
		b.fileIDs[f.ID] = true
	}
	if len(b.fileIDs) > max(before, MaxOrderFiles) {
		b.f[key] = "files_max"
	}
	if b.texts += len(p.Text); b.texts > MaxOrderTexts {
		b.f[key] = "texts_max"
	}
}

// file returns the snapshot of a file filling a field of type typ, or nil after recording an error.
func (b *builder) file(ctx context.Context, id, typ, key string) (*File, error) {
	if !ids.Valid(id) {
		b.f[key] = "invalid"
		return nil, nil
	}
	f, err := b.files.stat(ctx, id)
	switch {
	case err != nil:
		return nil, err
	case f == nil:
		b.f[key] = "not_found"
	case typ == catalog.FieldImage && !strings.HasPrefix(f.ContentType, "image/"):
		b.f[key] = "type"
		return nil, nil
	}
	return f, nil
}

func fieldOf(fields []catalog.Field, prev []Personalization, key string) (catalog.Field, bool) {
	if i := slices.IndexFunc(fields, func(f catalog.Field) bool { return f.Key == key }); i >= 0 {
		return fields[i], true
	}
	if i := slices.IndexFunc(prev, func(p Personalization) bool { return p.Key == key }); i >= 0 {
		return catalog.Field{Key: key, Label: prev[i].Label, Type: prev[i].Type, MaxLength: catalog.MaxTextLength, MaxFiles: catalog.MaxFieldFiles}, true
	}
	return catalog.Field{}, false
}

// inputKeys returns the key of each line in the field errors: "lines[0]", "lines[0].options[1]".
func (o Order) inputKeys() map[string]string {
	keys, options, roots := map[string]string{}, map[string]int{}, 0
	for _, l := range o.Lines {
		switch {
		case l.Component():
		case l.Option():
			keys[l.ID] = keys[l.ParentLineID] + ".options[" + strconv.Itoa(options[l.ParentLineID]) + "]"
			options[l.ParentLineID]++
		default:
			keys[l.ID] = "lines[" + strconv.Itoa(roots) + "]"
			roots++
		}
	}
	return keys
}
