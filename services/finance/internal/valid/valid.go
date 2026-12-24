// Package valid collects the field errors of an input.
package valid

import (
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/problem"
)

// Fields maps the invalid fields to the reason of their refusal.
type Fields map[string]string

// Check records reason for key unless ok.
func (f Fields) Check(ok bool, key, reason string) {
	if !ok {
		f[key] = reason
	}
}

// Err returns the validation problem, or nil without invalid field.
func (f Fields) Err() error { return problem.Invalid(f) }

// Date reports whether s is an ISO date (YYYY-MM-DD).
func Date(s string) bool {
	_, err := time.Parse(time.DateOnly, s)
	return err == nil
}

// OptionalID reports whether s is empty or a ULID.
func OptionalID(s string) bool { return s == "" || ids.Valid(s) }

// Max reports whether s has at most n characters.
func Max(s string, n int) bool { return utf8.RuneCountInString(s) <= n }

// Required reports whether s has between 1 and n characters.
func Required(s string, n int) bool { return s != "" && Max(s, n) }

var electronicRe = regexp.MustCompile(`^\d{9}(_[A-Za-z0-9_.-]{1,100})?$`)

// ElectronicAddress reports whether s is an address of the French e-invoicing directory: the SIREN of
// an organisation (siren, or any when empty), alone or followed by "_" and a suffix.
func ElectronicAddress(s, siren string) bool {
	return electronicRe.MatchString(s) && strings.HasPrefix(s, siren)
}
