// Package problem implements RFC 9457 problem details errors.
package problem

import (
	"errors"
	"fmt"
	"net/http"
)

// Problem is an error rendered as application/problem+json.
type Problem struct {
	Type     string            `json:"type,omitempty"`
	Title    string            `json:"title"`
	Status   int               `json:"status"`
	Code     string            `json:"code"`
	Detail   string            `json:"detail,omitempty"`
	Instance string            `json:"instance,omitempty"`
	Fields   map[string]string `json:"fields,omitempty"`
	cause    error
}

func (p *Problem) Error() string {
	if p.Detail != "" {
		return fmt.Sprintf("%s: %s", p.Code, p.Detail)
	}
	return p.Code
}

func (p *Problem) Unwrap() error { return p.cause }

// Wrap attaches an internal cause, never exposed to clients.
func (p *Problem) Wrap(err error) *Problem {
	c := *p
	c.cause = err
	return &c
}

func newProblem(status int, code, detail string) *Problem {
	return &Problem{Title: http.StatusText(status), Status: status, Code: code, Detail: detail}
}

// BadRequest is returned for malformed input.
func BadRequest(code, detail string) *Problem { return newProblem(http.StatusBadRequest, code, detail) }

// Validation is returned when fields are invalid.
func Validation(fields map[string]string) *Problem {
	p := newProblem(http.StatusUnprocessableEntity, "validation_failed", "one or more fields are invalid")
	p.Fields = fields
	return p
}

// Unauthorized is returned when authentication is missing or invalid.
func Unauthorized(detail string) *Problem {
	return newProblem(http.StatusUnauthorized, "unauthenticated", detail)
}

// Forbidden is returned when the principal lacks a permission.
func Forbidden(detail string) *Problem { return newProblem(http.StatusForbidden, "forbidden", detail) }

// NotFound is returned when a resource does not exist or is not visible.
func NotFound(code, detail string) *Problem { return newProblem(http.StatusNotFound, code, detail) }

// Conflict is returned on concurrent modification or duplicates.
func Conflict(code, detail string) *Problem { return newProblem(http.StatusConflict, code, detail) }

// TooManyRequests is returned when a rate limit is hit.
func TooManyRequests() *Problem {
	return newProblem(http.StatusTooManyRequests, "rate_limited", "too many requests")
}

// Unavailable is returned when a dependency is down.
func Unavailable(detail string) *Problem {
	return newProblem(http.StatusServiceUnavailable, "unavailable", detail)
}

// Internal is returned for unexpected errors; the cause is kept for logs only.
func Internal(err error) *Problem {
	return newProblem(http.StatusInternalServerError, "internal", "").Wrap(err)
}

// From converts any error to a Problem.
func From(err error) *Problem {
	var p *Problem
	if errors.As(err, &p) {
		return p
	}
	return Internal(err)
}
