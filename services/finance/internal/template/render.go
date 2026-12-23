// Package template prints quotes with versioned Typst templates: staff publish a zip archive, the
// intranet checks it on sample quotes, and a sent quote keeps the version it was sent with.
package template

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/signing"
)

const (
	// timeout bounds a render, memory the heap of its process.
	timeout = 15 * time.Second
	memory  = 256 << 20
	// parallel bounds the Typst processes: renders take about 0.1 s.
	parallel  = 2
	maxStderr = 4000
	// fieldFont is the size of the text Documenso writes in the date and city fields.
	fieldFont = 8
)

// Renderer runs Typst.
//
// Templates come from staff, but the process is confined anyway: a private folder as root, no
// environment, no package download (unreachable proxy), a time and a memory limit.
type Renderer struct {
	// Bin is the path or name of the typst executable.
	Bin   string
	slots chan struct{}
}

// NewRenderer returns a renderer using the executable bin.
func NewRenderer(bin string) (*Renderer, error) {
	path, err := exec.LookPath(bin)
	if err != nil {
		return nil, fmt.Errorf("template: typst: %w", err)
	}
	return &Renderer{Bin: path, slots: make(chan struct{}, parallel)}, nil
}

// compileError is an error of the template itself, with the message of Typst.
type compileError struct{ message string }

func (e compileError) Error() string { return "template: typst: " + e.message }

// Render returns the PDF of v printed with b.
func (r *Renderer) Render(ctx context.Context, b Bundle, v View) ([]byte, error) {
	var out []byte
	err := r.in(ctx, b, v, func(ctx context.Context, dir string) error {
		var err error
		out, err = r.compile(ctx, dir)
		return err
	})
	return out, err
}

// RenderForSignature also returns the fields the customer fills.
func (r *Renderer) RenderForSignature(ctx context.Context, b Bundle, v View) ([]byte, []signing.Field, error) {
	var out []byte
	var fields []signing.Field
	err := r.in(ctx, b, v, func(ctx context.Context, dir string) error {
		var err error
		if out, err = r.compile(ctx, dir); err != nil {
			return err
		}
		fields, err = r.fields(ctx, dir)
		return err
	})
	return out, fields, err
}

func (r *Renderer) compile(ctx context.Context, dir string) ([]byte, error) {
	// Fixed dates keep the output deterministic.
	return r.typst(ctx, dir, "compile", "--creation-timestamp", "0", "--format", "pdf", "entry.typ", "-")
}

func (r *Renderer) fields(ctx context.Context, dir string) ([]signing.Field, error) {
	raw, err := r.typst(ctx, dir, "eval", "query(<atelier-field>).map(it => it.value)", "--in", "entry.typ")
	if err != nil {
		return nil, err
	}
	var fields []signing.Field
	if err := json.Unmarshal(raw, &fields); err != nil {
		return nil, compileError{"unreadable signature fields"}
	}
	return checkFields(fields)
}

// checkFields wants one field of each kind, inside its page; it returns the signature first.
func checkFields(fields []signing.Field) ([]signing.Field, error) {
	names := map[string]string{signing.FieldSignature: "signature-field", signing.FieldDate: "date-field", signing.FieldText: "city-field"}
	seen := map[string]int{}
	for i := range fields {
		f := &fields[i]
		name, ok := names[f.Type]
		switch {
		case !ok:
			return nil, compileError{"unknown signature field"}
		case f.X < 0 || f.Y < 0 || f.Width <= 0 || f.Height <= 0 || f.X+f.Width > 100 || f.Y+f.Height > 100:
			return nil, compileError{name + " is outside the page"}
		}
		seen[f.Type]++
		if f.Type != signing.FieldSignature {
			f.FontSize = fieldFont
		}
		if f.Type == signing.FieldText {
			f.Label = "Ville de signature"
		}
	}
	order := []string{signing.FieldSignature, signing.FieldDate, signing.FieldText}
	for _, typ := range order {
		if seen[typ] != 1 {
			return nil, compileError{fmt.Sprintf("the template must use %s once (found %d)", names[typ], seen[typ])}
		}
	}
	slices.SortFunc(fields, func(a, b signing.Field) int { return slices.Index(order, a.Type) - slices.Index(order, b.Type) })
	return fields, nil
}

// in runs fn in a temporary folder holding the files of b, the helpers and the data.
func (r *Renderer) in(ctx context.Context, b Bundle, v View, fn func(ctx context.Context, dir string) error) error {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	select {
	case r.slots <- struct{}{}:
		defer func() { <-r.slots }()
	case <-ctx.Done():
		return fmt.Errorf("template: %w", ctx.Err())
	}
	data, err := json.Marshal(v)
	if err != nil {
		return fmt.Errorf("template: %w", err)
	}
	dir, err := os.MkdirTemp("", "quote-")
	if err != nil {
		return fmt.Errorf("template: %w", err)
	}
	defer func() { _ = os.RemoveAll(dir) }()
	if err := write(dir, b.with(lib).with(v.pictures()).with(Bundle{dataFile: data})); err != nil {
		return fmt.Errorf("template: %w", err)
	}
	return fn(ctx, dir)
}

// write stores the files under dir; os.Root refuses any path out of it.
func write(dir string, b Bundle) error {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer func() { _ = root.Close() }()
	for name, data := range b {
		if err := root.MkdirAll(filepath.Dir(name), 0o700); err != nil {
			return err
		}
		if err := root.WriteFile(name, data, 0o600); err != nil {
			return err
		}
	}
	return nil
}

func (r *Renderer) typst(ctx context.Context, dir, command string, args ...string) ([]byte, error) {
	args = append([]string{command, "--root", ".", "--font-path", ".", "--ignore-system-fonts", "--jobs", "2"}, args...)
	cmd := exec.CommandContext(ctx, r.Bin, args...) //nolint:gosec // configured executable, constant arguments
	var stdout, stderr bytes.Buffer
	cmd.Dir, cmd.Stdout, cmd.Stderr = dir, &stdout, &stderr
	// Nothing listens on the proxy: "@preview" packages must be part of the archive.
	cmd.Env = []string{"HOME=" + dir, "HTTPS_PROXY=http://127.0.0.1:9", "HTTP_PROXY=http://127.0.0.1:9"}
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("template: typst: %w", err)
	}
	limitMemory(cmd.Process.Pid, memory)
	err := cmd.Wait()
	var exit *exec.ExitError
	switch {
	case err == nil:
		return stdout.Bytes(), nil
	case errors.Is(ctx.Err(), context.DeadlineExceeded):
		return nil, compileError{"the template takes too long to print"}
	case ctx.Err() != nil:
		return nil, fmt.Errorf("template: %w", ctx.Err())
	case errors.As(err, &exit) && exit.ExitCode() == 1:
		msg := strings.ToValidUTF8(strings.ReplaceAll(stderr.String(), dir, ""), "")
		return nil, compileError{strings.TrimSpace(msg[:min(len(msg), maxStderr)])}
	case errors.As(err, &exit): // killed or out of memory
		return nil, compileError{"the template needs too many resources"}
	}
	return nil, fmt.Errorf("template: typst: %w", err)
}
