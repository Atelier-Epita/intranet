package sources

import (
	"encoding/json"
	"net/url"
	"time"

	"github.com/Atelier-Epita/intranet/services/search/internal/model"
)

const (
	maxSubtitle = 160
	maxBody     = 2000
)

// base holds the fields shared by most resources.
type base struct {
	ID        string     `json:"id"`
	SiteID    string     `json:"site_id"`
	ProjectID string     `json:"project_id"`
	DeletedAt *time.Time `json:"deleted_at"`
}

// usable reports whether the resource may be indexed.
func (b base) usable() bool { return model.ValidID(b.ID) && b.DeletedAt == nil }

func (b base) doc(typ, title, url string) model.Document {
	return model.Document{Type: typ, ID: b.ID, Title: model.Clip(title, 200), SiteID: b.SiteID, ProjectID: b.ProjectID, URL: url}
}

// member indexes only the display name (directory card: no private field is ever fetched).
func member(raw json.RawMessage) (model.Document, bool) {
	m, ok := decode[struct {
		base
		DisplayName string `json:"display_name"`
	}](raw)
	if !ok || !m.usable() || m.DisplayName == "" {
		return model.Document{}, false
	}
	return m.doc(model.TypeMember, m.DisplayName, "/app/members/"+m.ID), true
}

func item(raw json.RawMessage) (model.Document, bool) {
	it, ok := decode[struct {
		base
		Name        string   `json:"name"`
		Description string   `json:"description"`
		Category    string   `json:"category"`
		Brand       string   `json:"brand"`
		Model       string   `json:"model"`
		Serial      string   `json:"serial"`
		ShortCode   string   `json:"short_code"`
		Tags        []string `json:"tags"`
	}](raw)
	if !ok || !it.usable() {
		return model.Document{}, false
	}
	d := it.doc(model.TypeItem, it.Name, "/app/inventory/"+it.ID)
	d.Subtitle = model.Clip(model.Join(it.ShortCode, it.Category, model.Join(it.Brand, it.Model)), maxSubtitle)
	d.Keywords = model.Compact(append([]string{it.ShortCode, it.Serial, it.Brand, it.Model, it.Category}, it.Tags...)...)
	d.Body = model.Clip(it.Description, maxBody)
	return d, true
}

func location(raw json.RawMessage) (model.Document, bool) {
	l, ok := decode[struct {
		base
		Name        string `json:"name"`
		Type        string `json:"type"`
		Description string `json:"description"`
		Ancestors   []struct {
			Name string `json:"name"`
		} `json:"ancestors"`
	}](raw)
	if !ok || !l.usable() {
		return model.Document{}, false
	}
	d := l.doc(model.TypeLocation, l.Name, "/app/inventory?site="+url.QueryEscape(l.SiteID)+"&location="+l.ID)
	var path []string
	for _, a := range l.Ancestors {
		path = append(path, a.Name)
	}
	d.Subtitle = model.Clip(joinPath(path), maxSubtitle)
	d.Keywords = model.Compact(l.Type)
	d.Body = model.Clip(l.Description, maxBody)
	return d, true
}

func joinPath(names []string) string {
	out := ""
	for _, n := range model.Compact(names...) {
		if out != "" {
			out += " / "
		}
		out += n
	}
	return out
}

func event(raw json.RawMessage) (model.Document, bool) {
	e, ok := decode[struct {
		base
		Title       string `json:"title"`
		Description string `json:"description"`
		Location    string `json:"location"`
		Visibility  string `json:"visibility"`
		CreatedBy   string `json:"created_by"`
		Busy        bool   `json:"busy"`
		Invitees    struct {
			UserIDs        []string `json:"user_ids"`
			RoleIDs        []string `json:"role_ids"`
			ProjectRoleIDs []string `json:"project_role_ids"`
		} `json:"invitees"`
		ReadPrivate *bool `json:"invite_read_private_holders"`
	}](raw)
	// A busy (redacted) view must never be indexed.
	if !ok || !e.usable() || e.Busy {
		return model.Document{}, false
	}
	d := e.doc(model.TypeEvent, e.Title, "/app/events/"+e.ID)
	d.Subtitle = model.Clip(e.Location, maxSubtitle)
	d.Body = model.Clip(e.Description, maxBody)
	vis := e.Visibility
	if vis != "public" {
		vis = "private"
	}
	d.ACL = model.ACL{Visibility: vis, CreatorID: e.CreatedBy, InviteeIDs: e.Invitees.UserIDs,
		InviteeRoleIDs: e.Invitees.RoleIDs, InviteeProjectRoleIDs: e.Invitees.ProjectRoleIDs,
		ReadPrivateHolders: e.ReadPrivate == nil || *e.ReadPrivate}
	return d, true
}

func project(raw json.RawMessage) (model.Document, bool) {
	p, ok := decode[struct {
		base
		Name        string   `json:"name"`
		Description string   `json:"description"`
		OwnerID     string   `json:"owner_id"`
		MemberIDs   []string `json:"member_ids"`
		Tags        []string `json:"tags"`
	}](raw)
	if !ok || !p.usable() {
		return model.Document{}, false
	}
	// The project scope of authz lists project IDs: a project is its own project.
	p.ProjectID = p.ID
	d := p.doc(model.TypeProject, p.Name, "/app/projects/"+p.ID)
	d.Subtitle = model.Clip(p.Description, maxSubtitle)
	d.Keywords = model.Compact(p.Tags...)
	d.Body = model.Clip(p.Description, maxBody)
	d.ACL.MemberIDs = model.Compact(append(append([]string{}, p.MemberIDs...), p.OwnerID)...)
	return d, true
}

// sheet never indexes external borrowers' names: only member borrowers are named.
func sheet(raw json.RawMessage) (model.Document, bool) {
	s, ok := decode[struct {
		base
		Purpose   string `json:"purpose"`
		CreatedBy string `json:"created_by"`
		Borrower  struct {
			Kind        string `json:"kind"`
			MemberID    string `json:"member_id"`
			DisplayName string `json:"display_name"`
		} `json:"borrower"`
		Lines []struct {
			Name      string `json:"name"`
			ShortCode string `json:"short_code"`
		} `json:"lines"`
	}](raw)
	if !ok || !s.usable() {
		return model.Document{}, false
	}
	title := ""
	if s.Borrower.Kind == "member" {
		title = s.Borrower.DisplayName
	}
	d := s.doc(model.TypeSheet, title, "/app/borrowing/"+s.ID)
	d.Subtitle = model.Clip(s.Purpose, maxSubtitle)
	for _, l := range s.Lines {
		d.Keywords = append(d.Keywords, model.Compact(l.Name, l.ShortCode)...)
	}
	d.ACL = model.ACL{CreatorID: s.CreatedBy}
	if s.Borrower.Kind == "member" {
		d.ACL.BorrowerID = s.Borrower.MemberID
	}
	return d, true
}
