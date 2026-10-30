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
	if !h.decode(ctx, ev, &d) || !validID(d.SheetID) || !validSite(ev.Site) {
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
	if !h.decode(ctx, ev, &d) || !validID(d.ItemID) || !validSite(d.SiteID) {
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
	if !h.decode(ctx, ev, &d) || !validID(ev.Subject) || !validSite(ev.Site) || !validID(d.ItemID) {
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
	if !h.decode(ctx, ev, &d) || !validID(ev.Subject) || !validSite(ev.Site) || !validID(d.ItemID) {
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

// blameChanged only notifies the recipient when a blame is added, not corrected.
func blameChanged(ctx context.Context, h *Handler, ev cloudevent.Event) error {
    var d struct {
        Delta int `json:"delta"`
        To    int `json:"to"`
    }
    if !h.decode(ctx, ev, &d) || d.Delta != 1 || !validID(ev.Subject) || d.To < 1 {
        return nil
    }
    m := message(ev, catalog.MembersBlameReceived, "", "/app/members?panel=member&id="+ev.Subject,
        map[string]string{"count": strconv.Itoa(d.To)})
    return h.toUsers(ctx, m, ev.Subject)
}

func memberErased(ctx context.Context, h *Handler, ev cloudevent.Event) error {
	id := ev.Subject
	if id == "" {
		var d struct {
			ID string `json:"id"`
		}
		_ = ev.Decode(&d)
		id = d.ID
	}
	if !memberRe.MatchString(id) {
		h.Log.WarnContext(ctx, "dropping erasure without member", "event", ev.ID)
		return nil
	}
	return h.Eraser.Erase(ctx, id)
}

func init() {
	on("borrowing.reminder.due_soon", reminder(catalog.BorrowingDueSoon))
	on("borrowing.reminder.overdue", reminder(catalog.BorrowingOverdue))
	on("borrowing.sheet.submitted", sheetSubmitted)
	on("inventory.stock.low", stockLow)
	on("inventory.issue.reported", issueReported)
	on("inventory.maintenance.task_due", maintenanceDue)
	on("projects.project.member_added", memberAdded)
	on("events.event.created", eventCreated)
	on("members.member.erased", memberErased)
	on("members.member.blame_changed", blameChanged)
}
