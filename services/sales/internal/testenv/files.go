package testenv

import (
	"context"
	"sync"

	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/sales/internal/order"
)

// Files is a fake files service: the caller can read the files added to it only.
type Files struct {
	mu    sync.Mutex
	files map[string]order.File
	// Reads counts the calls.
	Reads int
	// Fail makes every call fail.
	Fail error
}

// Add stores a readable file and returns its ID.
func (f *Files) Add(name, contentType string) string {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.files == nil {
		f.files = map[string]order.File{}
	}
	id := ids.New()
	f.files[id] = order.File{ID: id, Name: name, ContentType: contentType, SHA256: "sha-" + name}
	return id
}

// Remove makes a file unreadable.
func (f *Files) Remove(id string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.files, id)
}

// Stat implements order.Files.
func (f *Files) Stat(_ context.Context, id string) (order.File, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.Reads++
	if f.Fail != nil {
		return order.File{}, f.Fail
	}
	file, ok := f.files[id]
	if !ok {
		return file, problem.NotFound("file_not_found", "file not found")
	}
	return file, nil
}
