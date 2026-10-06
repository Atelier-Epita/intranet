// Package ics renders RFC 5545 calendars (VCALENDAR, VTIMEZONE, VEVENT).
package ics

import (
	"bufio"
	"io"
	"strings"
	"unicode/utf8"
)

// maxLine is the maximum content line length in octets, excluding CRLF.
const maxLine = 75

// writer emits folded content lines; the first error sticks.
type writer struct {
	w   *bufio.Writer
	err error
}

func newWriter(w io.Writer) *writer { return &writer{w: bufio.NewWriter(w)} }

// prop writes "NAME[;PARAMS]:VALUE" with folding; value must already be escaped.
func (w *writer) prop(name, value string, params ...string) {
	var b strings.Builder
	b.WriteString(name)
	for _, p := range params {
		b.WriteByte(';')
		b.WriteString(p)
	}
	b.WriteByte(':')
	b.WriteString(value)
	w.raw(fold(b.String()))
}

// text writes a TEXT property, escaped; empty values are skipped.
func (w *writer) text(name, value string) {
	if value != "" {
		w.prop(name, Escape(value))
	}
}

func (w *writer) raw(s string) {
	if w.err == nil {
		_, w.err = w.w.WriteString(s + "\r\n")
	}
}

func (w *writer) flush() error {
	if w.err != nil {
		return w.err
	}
	return w.w.Flush()
}

// fold splits a line into chunks of at most 75 octets without breaking UTF-8 sequences.
func fold(line string) string {
	if len(line) <= maxLine {
		return line
	}
	var b strings.Builder
	limit := maxLine
	for len(line) > limit {
		cut := limit
		for cut > 0 && !utf8.RuneStart(line[cut]) {
			cut--
		}
		b.WriteString(line[:cut])
		b.WriteString("\r\n ")
		line = line[cut:]
		limit = maxLine - 1
	}
	b.WriteString(line)
	return b.String()
}

// Escape escapes a TEXT value (backslash, semicolon, comma, newlines).
func Escape(s string) string {
	r := strings.NewReplacer(`\`, `\\`, ";", `\;`, ",", `\,`, "\r\n", `\n`, "\n", `\n`, "\r", `\n`)
	return r.Replace(s)
}
