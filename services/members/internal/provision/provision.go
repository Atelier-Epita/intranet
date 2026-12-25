// Package provision creates and manages member accounts in Google Workspace and Keycloak.
package provision

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
)

// withoutURL drops the *url.Error layers of err: the URLs called hold e-mail addresses, and these
// errors are logged.
func withoutURL(err error) error {
	var ue *url.Error
	for errors.As(err, &ue) {
		err = ue.Err
	}
	return err
}

// ErrNotFound is returned when an account does not exist.
var ErrNotFound = errors.New("provision: account not found")

// NewUser is an account to create.
type NewUser struct {
	Email         string
	FirstName     string
	LastName      string
	RecoveryEmail string
	Password      string
}

// User is an existing directory account.
type User struct {
	ID        string
	Email     string
	FirstName string
	LastName  string
}

// Workspace manages Google Workspace accounts, keyed by primary email.
type Workspace interface {
	// Exists reports whether the address is taken.
	Exists(ctx context.Context, email string) (bool, error)
	// CreateUser creates the account, or returns the ID of an existing one with the same email.
	CreateUser(ctx context.Context, u NewUser) (string, error)
	// SetSuspended suspends or reactivates the account.
	SetSuspended(ctx context.Context, email string, suspended bool) error
}

// Directory manages Keycloak users, keyed by Keycloak ID.
type Directory interface {
	// CreateUser creates the user, or returns the ID of an existing one with the same username.
	CreateUser(ctx context.Context, u NewUser) (string, error)
	// LinkGoogle links the user to its Google identity (idempotent).
	LinkGoogle(ctx context.Context, id, googleUserID, email string) error
	// SetEnabled enables or disables the user.
	SetEnabled(ctx context.Context, id string, enabled bool) error
	// DeleteUser removes the user; a missing user is not an error.
	DeleteUser(ctx context.Context, id string) error
	// GetUser returns the user or ErrNotFound.
	GetUser(ctx context.Context, id string) (User, error)
}

// DevAdminID is the fixed ID of the local dev login user.
const DevAdminID = "00000000-0000-4000-8000-000000000001"

// NewUUID returns a random (version 4) UUID.
func NewUUID() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:])
}

// NewPassword returns a random initial password.
func NewPassword() string {
	var b [18]byte
	_, _ = rand.Read(b[:])
	return base64.RawURLEncoding.EncodeToString(b[:])
}

// FakeWorkspace is used when Workspace is not configured: it only logs.
type FakeWorkspace struct{ Log *slog.Logger }

// Exists implements Workspace.
func (FakeWorkspace) Exists(context.Context, string) (bool, error) { return false, nil }

// CreateUser implements Workspace.
func (f FakeWorkspace) CreateUser(ctx context.Context, u NewUser) (string, error) {
	f.Log.InfoContext(ctx, "fake workspace: user created")
	return "fake-" + NewUUID(), nil
}

// SetSuspended implements Workspace.
func (f FakeWorkspace) SetSuspended(ctx context.Context, _ string, suspended bool) error {
	f.Log.InfoContext(ctx, "fake workspace: suspension changed", "suspended", suspended)
	return nil
}

// FakeDirectory is used when Keycloak is not configured: it generates IDs and logs.
type FakeDirectory struct {
	Log    *slog.Logger
	Domain string
}

// CreateUser implements Directory.
func (f FakeDirectory) CreateUser(ctx context.Context, _ NewUser) (string, error) {
	id := NewUUID()
	f.Log.InfoContext(ctx, "fake keycloak: user created", "id", id)
	return id, nil
}

// LinkGoogle implements Directory.
func (f FakeDirectory) LinkGoogle(ctx context.Context, id, _, _ string) error {
	f.Log.InfoContext(ctx, "fake keycloak: google identity linked", "id", id)
	return nil
}

// SetEnabled implements Directory.
func (f FakeDirectory) SetEnabled(ctx context.Context, id string, enabled bool) error {
	f.Log.InfoContext(ctx, "fake keycloak: user enabled changed", "id", id, "enabled", enabled)
	return nil
}

// DeleteUser implements Directory.
func (f FakeDirectory) DeleteUser(ctx context.Context, id string) error {
	f.Log.InfoContext(ctx, "fake keycloak: user deleted", "id", id)
	return nil
}

// GetUser implements Directory; only the dev admin is known.
func (f FakeDirectory) GetUser(_ context.Context, id string) (User, error) {
	if id == DevAdminID {
		return User{ID: id, Email: "admin@" + f.Domain, FirstName: "Admin", LastName: "Dev"}, nil
	}
	return User{}, ErrNotFound
}
