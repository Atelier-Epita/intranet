package provision

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"

	"golang.org/x/oauth2/google"
	admin "google.golang.org/api/admin/directory/v1"
	"google.golang.org/api/googleapi"
	"google.golang.org/api/option"
)

// Google implements Workspace with the Admin SDK Directory API.
type Google struct {
	svc *admin.Service
}

// NewGoogle builds a client from a service account key with domain-wide delegation
// impersonating subject (a Workspace admin).
func NewGoogle(ctx context.Context, saJSONFile, subject string) (*Google, error) {
	key, err := os.ReadFile(filepath.Clean(saJSONFile)) // #nosec G304 -- operator-provided path
	if err != nil {
		return nil, fmt.Errorf("provision: read service account: %w", err)
	}
	conf, err := google.JWTConfigFromJSON(key, admin.AdminDirectoryUserScope)
	if err != nil {
		return nil, fmt.Errorf("provision: service account: %w", err)
	}
	conf.Subject = subject
	return NewGoogleWithOptions(ctx, option.WithHTTPClient(conf.Client(ctx)))
}

// NewGoogleWithOptions builds a client with explicit options (tests use a fake endpoint).
func NewGoogleWithOptions(ctx context.Context, opts ...option.ClientOption) (*Google, error) {
	svc, err := admin.NewService(ctx, opts...)
	if err != nil {
		return nil, fmt.Errorf("provision: admin service: %w", err)
	}
	return &Google{svc: svc}, nil
}

func googleStatus(err error) int {
	var gerr *googleapi.Error
	if errors.As(err, &gerr) {
		return gerr.Code
	}
	return 0
}

// Exists implements Workspace.
func (g *Google) Exists(ctx context.Context, email string) (bool, error) {
	_, err := g.svc.Users.Get(email).Fields("id").Context(ctx).Do()
	switch {
	case err == nil:
		return true, nil
	case googleStatus(err) == http.StatusNotFound:
		return false, nil
	}
	return false, fmt.Errorf("provision: workspace get: %w", err)
}

// CreateUser implements Workspace.
func (g *Google) CreateUser(ctx context.Context, u NewUser) (string, error) {
	user := &admin.User{
		PrimaryEmail: u.Email, Password: u.Password, ChangePasswordAtNextLogin: true,
		Name: &admin.UserName{GivenName: u.FirstName, FamilyName: u.LastName}, RecoveryEmail: u.RecoveryEmail,
	}
	created, err := g.svc.Users.Insert(user).Context(ctx).Do()
	if err == nil {
		return created.Id, nil
	}
	if googleStatus(err) != http.StatusConflict {
		return "", fmt.Errorf("provision: workspace insert: %w", err)
	}
	existing, err := g.svc.Users.Get(u.Email).Fields("id").Context(ctx).Do()
	if err != nil {
		return "", fmt.Errorf("provision: workspace get: %w", err)
	}
	return existing.Id, nil
}

// SetSuspended implements Workspace.
func (g *Google) SetSuspended(ctx context.Context, email string, suspended bool) error {
	_, err := g.svc.Users.Update(email, &admin.User{Suspended: suspended, ForceSendFields: []string{"Suspended"}}).
		Context(ctx).Do()
	if err != nil {
		return fmt.Errorf("provision: workspace suspend: %w", err)
	}
	return nil
}
