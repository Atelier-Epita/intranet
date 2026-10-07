package testenv

import (
	"context"
	"sync"

	"github.com/Atelier-Epita/intranet/services/members/internal/provision"
)

// Workspace is a recording Workspace fake with failure injection.
type Workspace struct {
	mu          sync.Mutex
	Users       map[string]string
	Suspended   map[string]bool
	Taken       map[string]bool
	FailCreate  error
	FailSuspend error
	FailExists  error
}

// NewWorkspace returns an empty fake.
func NewWorkspace() *Workspace {
	return &Workspace{Users: map[string]string{}, Suspended: map[string]bool{}, Taken: map[string]bool{}}
}

// Exists implements provision.Workspace.
func (w *Workspace) Exists(_ context.Context, email string) (bool, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	_, ok := w.Users[email]
	return ok || w.Taken[email], w.FailExists
}

// CreateUser implements provision.Workspace.
func (w *Workspace) CreateUser(_ context.Context, u provision.NewUser) (string, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.FailCreate != nil {
		return "", w.FailCreate
	}
	if id, ok := w.Users[u.Email]; ok {
		return id, nil
	}
	id := "g-" + provision.NewUUID()
	w.Users[u.Email] = id
	return id, nil
}

// SetSuspended implements provision.Workspace.
func (w *Workspace) SetSuspended(_ context.Context, email string, suspended bool) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.FailSuspend != nil {
		return w.FailSuspend
	}
	w.Suspended[email] = suspended
	return nil
}

// IsSuspended reports the recorded state.
func (w *Workspace) IsSuspended(email string) bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.Suspended[email]
}

// Directory is a recording Directory fake with failure injection.
type Directory struct {
	mu         sync.Mutex
	Users      map[string]provision.User
	Enabled    map[string]bool
	Links      map[string]string
	FailCreate error
	FailLink   error
	FailEnable error
	FailDelete error
	FailGet    error
}

// NewDirectory returns an empty fake.
func NewDirectory() *Directory {
	return &Directory{Users: map[string]provision.User{}, Enabled: map[string]bool{}, Links: map[string]string{}}
}

// CreateUser implements provision.Directory.
func (d *Directory) CreateUser(_ context.Context, u provision.NewUser) (string, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.FailCreate != nil {
		return "", d.FailCreate
	}
	for id, x := range d.Users {
		if x.Email == u.Email {
			return id, nil
		}
	}
	id := provision.NewUUID()
	d.Users[id] = provision.User{ID: id, Email: u.Email, FirstName: u.FirstName, LastName: u.LastName}
	d.Enabled[id] = true
	return id, nil
}

// Add registers an existing account.
func (d *Directory) Add(u provision.User) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.Users[u.ID], d.Enabled[u.ID] = u, true
}

// LinkGoogle implements provision.Directory.
func (d *Directory) LinkGoogle(_ context.Context, id, googleUserID, _ string) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.FailLink != nil {
		return d.FailLink
	}
	d.Links[id] = googleUserID
	return nil
}

// SetEnabled implements provision.Directory.
func (d *Directory) SetEnabled(_ context.Context, id string, enabled bool) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.FailEnable != nil {
		return d.FailEnable
	}
	d.Enabled[id] = enabled
	return nil
}

// IsEnabled reports the recorded state.
func (d *Directory) IsEnabled(id string) bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.Enabled[id]
}

// DeleteUser implements provision.Directory.
func (d *Directory) DeleteUser(_ context.Context, id string) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.FailDelete != nil {
		return d.FailDelete
	}
	delete(d.Users, id)
	return nil
}

// GetUser implements provision.Directory.
func (d *Directory) GetUser(_ context.Context, id string) (provision.User, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.FailGet != nil {
		return provision.User{}, d.FailGet
	}
	u, ok := d.Users[id]
	if !ok {
		return provision.User{}, provision.ErrNotFound
	}
	return u, nil
}
