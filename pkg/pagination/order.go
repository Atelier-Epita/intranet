package pagination

import (
	"strconv"
	"strings"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/problem"
)

// SortField is a public sort name of a list and the stored field it compares.
type SortField struct {
	Key string
	// Text compares without case nor accents.
	Text bool
	// Missing stands for the value of the items whose field is absent or empty (nil: before every value).
	Missing any
}

// Sortable maps the sort names a list accepts to their fields.
type Sortable map[string]SortField

// Order is the order asked for a list, and its position in it. A nil Order is the ID order.
type Order struct {
	SortField
	Desc bool
	// After is the cursor of the previous page, nil on the first one, and Seek its sort value.
	After *Cursor
	Seek  any
	// Next is set by the store when another page follows.
	Next *Cursor
	name string
}

// Parse reads a "sort" query value: a name of s, prefixed with "-" for the descending order. An
// empty value yields a nil order. The cursor must come from a list sorted the same way.
func (s Sortable) Parse(raw string, after *Cursor) (*Order, error) {
	if raw == "" {
		if after != nil && after.Sort != "" {
			return nil, errCursorOrder
		}
		return nil, nil
	}
	name, desc := strings.CutPrefix(raw, "-")
	f, ok := s[name]
	if !ok {
		return nil, problem.Validation(map[string]string{"sort": "oneof"})
	}
	if after != nil && after.Sort != raw {
		return nil, errCursorOrder
	}
	o := &Order{SortField: f, Desc: desc, After: after, name: raw}
	if after != nil {
		if o.Seek, ok = decodeValue(after.Key); !ok {
			return nil, problem.BadRequest("invalid_cursor", "cursor is malformed")
		}
	}
	return o, nil
}

// SetNext records the position of the last item of the page: its ID and its sort value (nil, string,
// bool, int64, float64 or time.Time).
func (o *Order) SetNext(id string, value any) {
	o.Next = &Cursor{ID: id, Key: encodeValue(value), Sort: o.name}
}

func encodeValue(value any) string {
	switch v := value.(type) {
	case string:
		return "s" + v
	case bool:
		return "b" + strconv.FormatBool(v)
	case int64:
		return "i" + strconv.FormatInt(v, 10)
	case float64:
		return "f" + strconv.FormatFloat(v, 'g', -1, 64)
	case time.Time:
		return "t" + strconv.FormatInt(v.UnixMilli(), 10)
	}
	return "n"
}

func decodeValue(s string) (any, bool) {
	if s == "" {
		return nil, false
	}
	kind, raw := s[0], s[1:]
	switch kind {
	case 'n':
		return nil, raw == ""
	case 's':
		return raw, true
	case 'b':
		v, err := strconv.ParseBool(raw)
		return v, err == nil
	case 'f':
		v, err := strconv.ParseFloat(raw, 64)
		return v, err == nil
	case 'i', 't':
		v, err := strconv.ParseInt(raw, 10, 64)
		if kind == 't' {
			return time.UnixMilli(v), err == nil
		}
		return v, err == nil
	}
	return nil, false
}

var errCursorOrder = problem.BadRequest("invalid_cursor", "cursor does not match the sort order")
