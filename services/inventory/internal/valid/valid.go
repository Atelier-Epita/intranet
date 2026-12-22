// Package valid collects the invalid fields of an input.
package valid

import (
	"strings"
	"unicode/utf8"

	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/problem"
)

// Fields maps invalid fields to the rule they break.
type Fields map[string]string

// Check records field as breaking rule unless ok; the first broken rule of a field wins.
func (f Fields) Check(ok bool, field, rule string) {
	if !ok && f[field] == "" {
		f[field] = rule
	}
}

// Err returns the validation problem, nil when every field is valid.
func (f Fields) Err() error { return problem.Invalid(f) }

// Max reports whether s has at most n characters.
func Max(s string, n int) bool { return utf8.RuneCountInString(s) <= n }

// FileIDs reports whether refs are at most 20 file IDs.
func FileIDs(refs []string) bool {
	for _, r := range refs {
		if !ids.Valid(r) {
			return false
		}
	}
	return len(refs) <= 20
}

// Title reports whether s is not blank and has at most 200 characters.
func Title(s string) bool {
	s = strings.TrimSpace(s)
	return s != "" && Max(s, 200)
}
