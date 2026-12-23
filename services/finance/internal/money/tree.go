package money

import (
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/Atelier-Epita/intranet/pkg/ids"
)

// Limits of the line tree and of the personalisation.
const (
	// MaxDepth is the number of levels below a root line.
	MaxDepth = 4
	// MaxFiles bounds the different files of a document.
	MaxFiles   = 200
	maxRef     = 64
	maxFields  = 20
	maxPerItem = 10
	maxLabel   = 100
	maxText    = 2000
	// maxTexts bounds the texts of a document, in bytes.
	maxTexts = 1 << 20
)

// Types of personalisation.
const (
	TypeText  = "text"
	TypeFile  = "file"
	TypeImage = "image"
)

var keyRe = regexp.MustCompile(`^[a-z][a-z0-9_]{0,39}$`)

// Personalization is a field filled for a line: a text, files or pictures.
type Personalization struct {
	Key   string `bson:"key" json:"key"`
	Label string `bson:"label" json:"label"`
	Type  string `bson:"type" json:"type"`
	Text  string `bson:"text,omitempty" json:"text,omitempty"`
	Files []File `bson:"files,omitempty" json:"files,omitempty"`
}

// File is a file of the files service. Only its ID comes from the client.
type File struct {
	ID          string `bson:"id" json:"id"`
	Name        string `bson:"name" json:"name"`
	ContentType string `bson:"content_type" json:"content_type"`
	SHA256      string `bson:"sha256" json:"sha256"`
}

// AssignIDs gives an ID to the lines that have none.
func AssignIDs(lines []Line) {
	for i := range lines {
		if lines[i].ID == "" {
			lines[i].ID = ids.New()
		}
	}
}

// EachFile calls fn with every file of lines and the key of its field ("lines[0].personalization.design").
func EachFile(lines []Line, fn func(key string, f *File)) {
	for i, l := range lines {
		for _, p := range l.Personalization {
			for j := range p.Files {
				fn(fieldKey(i, p.Key), &p.Files[j])
			}
		}
	}
}

func fieldKey(line int, key string) string {
	return "lines[" + strconv.Itoa(line) + "].personalization." + key
}

// validateTree checks the parents and the personalisation of lines, recording the errors in f.
func validateTree(lines []Line, f map[string]string) {
	depth := make(map[string]int, len(lines))
	seen, files, texts := make(map[string]bool, len(lines)), map[string]bool{}, 0
	for i := range lines {
		l := &lines[i]
		key := "lines[" + strconv.Itoa(i) + "]."
		level := 0
		if l.ParentID != "" {
			parent, ok := depth[l.ParentID] // only the lines before this one
			level = parent + 1
			switch {
			case !ok || l.Kind == KindAdjustment:
				f[key+"parent_id"] = "invalid"
			case level > MaxDepth:
				f[key+"parent_id"] = "depth"
			}
		}
		if l.ID != "" {
			if seen[l.ID] || !ids.Valid(l.ID) {
				f[key+"id"] = "invalid"
			}
			seen[l.ID] = true
			if l.Kind != KindAdjustment { // an adjustment has no children
				depth[l.ID] = level
			}
		}
		if len(l.ProductID) > maxRef {
			f[key+"product_id"] = "max"
		}
		if len(l.OrderLineID) > maxRef {
			f[key+"order_line_id"] = "max"
		}
		if len(l.Personalization) > maxFields {
			f[key+"personalization"] = "max"
		}
		texts += validateFields(i, l.Personalization, files, f)
	}
	if len(files) > MaxFiles {
		f["lines"] = "files_max"
	}
	if texts > maxTexts {
		f["lines"] = "texts_max"
	}
}

// validateFields checks the personalisation of a line, adds its files to files and returns the size of its texts.
func validateFields(line int, ps []Personalization, files map[string]bool, f map[string]string) int {
	size := 0
	seen := make(map[string]bool, len(ps))
	for j := range ps {
		p := &ps[j]
		key := fieldKey(line, p.Key)
		p.Label, p.Text = strings.TrimSpace(p.Label), strings.TrimSpace(p.Text)
		size += len(p.Text)
		if !keyRe.MatchString(p.Key) || seen[p.Key] {
			f["lines["+strconv.Itoa(line)+"].personalization"] = "invalid"
			continue
		}
		seen[p.Key] = true
		switch {
		case !slices.Contains([]string{TypeText, TypeFile, TypeImage}, p.Type):
			f[key] = "oneof"
		case p.Label == "":
			f[key] = "required"
		case len([]rune(p.Label)) > maxLabel || len([]rune(p.Text)) > maxText || len(p.Files) > maxPerItem:
			f[key] = "max"
		case p.Type == TypeText && len(p.Files) > 0:
			f[key] = "invalid"
		}
		for _, file := range p.Files {
			if !ids.Valid(file.ID) {
				f[key] = "invalid"
			}
			files[file.ID] = true
		}
	}
	return size
}
