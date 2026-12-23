package sources

import (
	"context"
	"strconv"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/cloudevent"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/catalog"
)

// Borrowing, inventory, projects and events sources.

type reminderData struct {
	SheetID      string    `json:"sheet_id"`
	SiteID       string    `json:"site_id"`
	BorrowerKind string    `json:"borrower_kind"`
	MemberID     string    `json:"member_id"`
	DueAt        time.Time `json:"due_at"`
	ItemIDs      []string  `json:"item_ids"`
}

func reminder(typ string) mapper {
	return func(ctx context.Context, h *Handler, ev cloudevent.Event) error {
		var d reminderData
		if !h.decode(ctx, ev, &d) || d.BorrowerKind != "member" || d.MemberID == "" || !validID(d.SheetID) {
			return nil
		}
		m := message(ev, typ, d.SiteID, "/app/borrowing/"+d.SheetID,
			map[string]string{"items": strconv.Itoa(len(d.ItemIDs)), "due_at": rfc3339(d.DueAt)})
		return h.toUsers(ctx, m, d.MemberID)
	}
}

func sheetSubmitted(ctx context.Context, h *Handler, ev cloudevent.Event) error {
	var d struct {
		SheetID string `json:"sheet_id"`
	}
	if !h.decode(ctx, ev, &d) || !validID(d.SheetID) || !arn.ValidSlug(ev.Site) {
		return nil
	}
	m := message(ev, catalog.BorrowingApproval, ev.Site, "/app/borrowing/"+d.SheetID, map[string]string{})
	return h.toHolders(ctx, m, "borrowing.sheet.approve", arn.New("borrowing", ev.Site, "sheet", d.SheetID), parents(ev.Site, ""))
}

func number(f float64) string { return strconv.FormatFloat(f, 'f', -1, 64) }

func stockLow(ctx context.Context, h *Handler, ev cloudevent.Event) error {
	var d struct {
		ItemID    string  `json:"item_id"`
		SiteID    string  `json:"site_id"`
		Quantity  float64 `json:"quantity"`
		Threshold float64 `json:"threshold"`
		Unit      string  `json:"unit"`
	}
	if !h.decode(ctx, ev, &d) || !validID(d.ItemID) || !arn.ValidSlug(d.SiteID) {
		return nil
	}
	m := message(ev, catalog.InventoryStockLow, d.SiteID, "/app/inventory/"+d.ItemID,
		map[string]string{"quantity": number(d.Quantity), "threshold": number(d.Threshold), "unit": d.Unit})
	return h.toHolders(ctx, m, "inventory.issue.handle", arn.New("inventory", d.SiteID, "issue", arn.Wildcard), parents(d.SiteID, ""))
}

func issueReported(ctx context.Context, h *Handler, ev cloudevent.Event) error {
	var d struct {
		ItemID string `json:"item_id"`
		Title  string `json:"title"`
	}
	if !h.decode(ctx, ev, &d) || !validID(ev.Subject) || !arn.ValidSlug(ev.Site) || !validID(d.ItemID) {
		return nil
	}
	m := message(ev, catalog.InventoryIssue, ev.Site, "/app/inventory/"+d.ItemID, map[string]string{"title": d.Title})
	return h.toHolders(ctx, m, "inventory.issue.handle", arn.New("inventory", ev.Site, "issue", ev.Subject), parents(ev.Site, ""))
}

func maintenanceDue(ctx context.Context, h *Handler, ev cloudevent.Event) error {
	var d struct {
		ItemID     string    `json:"item_id"`
		DueAt      time.Time `json:"due_at"`
		Reason     string    `json:"reason"`
		AssigneeID string    `json:"assignee_id"`
	}
	if !h.decode(ctx, ev, &d) || !validID(ev.Subject) || !arn.ValidSlug(ev.Site) || !validID(d.ItemID) {
		return nil
	}
	m := message(ev, catalog.InventoryMaintenance, ev.Site, "/app/inventory/"+d.ItemID,
		map[string]string{"due_at": rfc3339(d.DueAt), "reason": d.Reason})
	return h.toHolders(ctx, m, "inventory.maintenance.manage", arn.New("inventory", ev.Site, "maintenance", ev.Subject),
		parents(ev.Site, ""), d.AssigneeID)
}

func memberAdded(ctx context.Context, h *Handler, ev cloudevent.Event) error {
	var d struct {
		ProjectID string `json:"project_id"`
		SiteID    string `json:"site_id"`
		UserID    string `json:"user_id"`
	}
	if !h.decode(ctx, ev, &d) || !validID(d.ProjectID) || d.UserID == "" {
		return nil
	}
	return h.toUsers(ctx, message(ev, catalog.ProjectsMemberAdded, d.SiteID, "/app/projects/"+d.ProjectID, map[string]string{}), d.UserID)
}

func eventCreated(ctx context.Context, h *Handler, ev cloudevent.Event) error {
	var d struct {
		Title      string    `json:"title"`
		StartsAt   time.Time `json:"starts_at"`
		SiteID     string    `json:"site_id"`
		Visibility string    `json:"visibility"`
	}
	if !h.decode(ctx, ev, &d) || d.Visibility != "public" || !validID(ev.Subject) {
		return nil
	}
	users, err := h.OptIns.OptedIn(ctx, catalog.EventsPublicCreated)
	if err != nil {
		return err
	}
	m := message(ev, catalog.EventsPublicCreated, d.SiteID, "/app/events/"+ev.Subject,
		map[string]string{"title": d.Title, "starts_at": rfc3339(d.StartsAt)})
	return h.toUsers(ctx, m, users...)
}

// memberChanged forgets the cached contact of a deleted, restored or erased member, which decides
// whether e-mails and personal webhooks are sent, and erases the data of the latter.
func memberChanged(ctx context.Context, h *Handler, ev cloudevent.Event) error {
	id := ev.Subject
	if id == "" {
		var d struct {
			ID string `json:"id"`
		}
		_ = ev.Decode(&d)
		id = d.ID
	}
	if !memberRe.MatchString(id) {
		h.Log.WarnContext(ctx, "dropping member event without member", "event", ev.ID, "type", ev.Type)
		return nil
	}
	h.Directory.Forget(id)
	if ev.Type != memberErased {
		return nil
	}
	return h.Eraser.Erase(ctx, id)
}

// documentPublished asks every active member to sign a version that needs their signature.
func documentPublished(ctx context.Context, h *Handler, ev cloudevent.Event) error {
	var d struct {
		Title             string `json:"title"`
		RequiresSignature bool   `json:"requires_signature"`
	}
	if !h.decode(ctx, ev, &d) || !d.RequiresSignature || d.Title == "" {
		return nil
	}
	users, err := h.Directory.ActiveIDs(ctx, h.MaxBroadcast)
	if err != nil {
		return err
	}
	return h.toUsers(ctx, message(ev, catalog.MembersDocument, "", "/app/documents", map[string]string{"document": d.Title}), users...)
}
