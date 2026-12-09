package store

import (
	"errors"

	"github.com/Atelier-Epita/intranet/pkg/problem"
)

// Unavailable wraps a storage failure; a nil error stays nil so that it can wrap a result unconditionally.
func Unavailable(err error) error {
	if err == nil {
		return nil
	}
	return problem.Unavailable("sales store unavailable").Wrap(err)
}

// WriteError maps a write error on a document of type typ to a problem: concurrent changes and
// duplicate unique keys are conflicts, problems pass through, anything else is unavailability.
func WriteError(typ string, err error) error {
	var p *problem.Problem
	switch {
	case err == nil:
		return nil
	case errors.Is(err, ErrConflict):
		return problem.Conflict("concurrent_modification", typ+" was modified concurrently, retry")
	case errors.Is(err, ErrDuplicate):
		return problem.Conflict(typ+"_exists", "a "+typ+" with the same unique key already exists")
	case errors.As(err, &p):
		return p
	}
	return Unavailable(err)
}
