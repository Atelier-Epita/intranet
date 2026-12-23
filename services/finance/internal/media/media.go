// Package media checks the files of the document lines and reads their pictures for the PDF.
package media

import (
	"context"
	"errors"
	"log/slog"
	"sync"

	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/pkg/svcclient"
	"github.com/Atelier-Epita/intranet/services/finance/internal/money"
)

// parallel bounds the calls to the files service made for one document.
const parallel = 4

// Files reads the files service. Missing and refused files give svcclient.ErrNotFound and
// svcclient.ErrForbidden, any other error is an outage.
type Files interface {
	// Stat returns the metadata of a file the caller may read.
	Stat(ctx context.Context, id string) (money.File, error)
	// Content reads a file with the identity of the service.
	Content(ctx context.Context, id string) ([]byte, error)
}

// Service gives access to the files of the documents.
type Service struct {
	Files Files
	Log   *slog.Logger

	cache cache
	// decoding keeps one large picture in memory at a time.
	decoding sync.Mutex
}

// Resolve sets the name, type and hash of the files of lines. Those of known, the lines they were
// copied from, are kept; the caller must be able to read the others: a PDF shows what is in its files.
func (s *Service) Resolve(ctx context.Context, lines, known []money.Line) error {
	files := map[string]money.File{}
	money.EachFile(known, func(_ string, f *money.File) { files[f.ID] = *f })
	var missing []string
	asked := map[string]bool{}
	money.EachFile(lines, func(_ string, f *money.File) {
		if _, ok := files[f.ID]; !ok && !asked[f.ID] {
			asked[f.ID] = true
			missing = append(missing, f.ID)
		}
	})
	found, errs := make([]money.File, len(missing)), make([]error, len(missing))
	each(len(missing), func(i int) { found[i], errs[i] = s.Files.Stat(ctx, missing[i]) })
	for i, id := range missing {
		switch {
		case errs[i] == nil:
			found[i].ID = id
			files[id] = found[i]
		case !refused(errs[i]):
			return errs[i]
		}
	}
	invalid := map[string]string{}
	money.EachFile(lines, func(key string, f *money.File) {
		file, ok := files[f.ID]
		if !ok {
			invalid[key] = "not_readable"
		}
		*f = file
	})
	return problem.Invalid(invalid)
}

func refused(err error) bool {
	return errors.Is(err, svcclient.ErrNotFound) || errors.Is(err, svcclient.ErrForbidden)
}

// each calls fn for 0 to n-1, a few at a time.
func each(n int, fn func(i int)) {
	var wg sync.WaitGroup
	slots := make(chan struct{}, parallel)
	for i := range n {
		slots <- struct{}{}
		wg.Go(func() {
			defer func() { <-slots }()
			fn(i)
		})
	}
	wg.Wait()
}
