// Package pagination implements opaque cursor-based pagination.
package pagination

import (
	"encoding/base64"
	"encoding/json"
	"strconv"

	"github.com/Atelier-Epita/intranet/pkg/problem"
)

const (
	// DefaultLimit is used when the client gives no limit.
	DefaultLimit = 25
	// MaxLimit caps the page size.
	MaxLimit = 200
)

// Cursor marks the position after the last returned item.
// Key holds the sort value when sorting on another field than the ID.
type Cursor struct {
	ID  string `json:"i"`
	Key string `json:"k,omitempty"`
	// Sort is the "sort" value of the list Key belongs to.
	Sort string `json:"s,omitempty"`
}

// Encode returns the opaque string form of c.
func (c Cursor) Encode() string {
	b, _ := json.Marshal(c)
	return base64.RawURLEncoding.EncodeToString(b)
}

// Decode parses an opaque cursor; an empty string yields a nil cursor.
func Decode(s string) (*Cursor, error) {
	if s == "" {
		return nil, nil
	}
	b, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil {
		return nil, problem.BadRequest("invalid_cursor", "cursor is malformed")
	}
	var c Cursor
	if err := json.Unmarshal(b, &c); err != nil || c.ID == "" {
		return nil, problem.BadRequest("invalid_cursor", "cursor is malformed")
	}
	return &c, nil
}

// Params are the pagination inputs of a list request.
type Params struct {
	Limit int
	After *Cursor
}

// Parse validates raw "limit" and "cursor" query values.
func Parse(limit, cursor string) (Params, error) {
	p := Params{Limit: DefaultLimit}
	if limit != "" {
		n, err := strconv.Atoi(limit)
		if err != nil || n < 1 {
			return p, problem.BadRequest("invalid_limit", "limit must be a positive integer")
		}
		p.Limit = min(n, MaxLimit)
	}
	c, err := Decode(cursor)
	if err != nil {
		return p, err
	}
	p.After = c
	return p, nil
}

// Page is a page of results.
type Page[T any] struct {
	Items      []T    `json:"items"`
	NextCursor string `json:"next_cursor,omitempty"`
}

// NewPage builds a page from up to limit+1 fetched items; the extra item
// signals that a next page exists. cursorOf returns the cursor of an item.
func NewPage[T any](items []T, limit int, cursorOf func(T) Cursor) Page[T] {
	if items == nil {
		items = []T{}
	}
	if len(items) <= limit {
		return Page[T]{Items: items}
	}
	items = items[:limit]
	return Page[T]{Items: items, NextCursor: cursorOf(items[limit-1]).Encode()}
}
