package sources

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/cloudevent"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/catalog"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/clients"
)

const (
	u1 = "00000000-0000-4000-8000-0000000000a1"
	u2 = "00000000-0000-4000-8000-0000000000b2"
)

func TestHandlerSources(t *testing.T) {
	due := time.Date(2026, 10, 9, 8, 0, 0, 0, time.UTC)
	cases := []struct {
		name, typ, subject, site string
		data                     any
		holders                  map[string][]string
		wantType, wantTarget     string
		wantUsers                []string
		wantParam                [2]string
	}{
		{name: "due soon", typ: "borrowing.reminder.due_soon", data: map[string]any{"sheet_id": "S1", "site_id": "paris",
			"borrower_kind": "member", "member_id": u1, "due_at": due, "item_ids": []string{"a", "b"}},
			wantType: catalog.BorrowingDueSoon, wantUsers: []string{u1}, wantParam: [2]string{"items", "2"}},
		{name: "overdue", typ: "borrowing.reminder.overdue", data: map[string]any{"sheet_id": "S1", "borrower_kind": "member", "member_id": u1},
			wantType: catalog.BorrowingOverdue, wantUsers: []string{u1}},
		{name: "approval", typ: "borrowing.sheet.submitted", site: "paris", data: map[string]any{"sheet_id": "S1"},
			holders: map[string][]string{"borrowing.sheet.approve": {u2}}, wantType: catalog.BorrowingApproval, wantUsers: []string{u2},
			wantTarget: "borrowing.sheet.approve atl:borrowing:paris:sheet/S1 atl:settings:paris:site/paris"},
		{name: "low stock", typ: "inventory.stock.low", data: map[string]any{"item_id": "I1", "site_id": "paris", "quantity": 1.5, "threshold": 2, "unit": "kg"},
			holders: map[string][]string{"inventory.issue.handle": {u2}}, wantType: catalog.InventoryStockLow, wantUsers: []string{u2},
			wantTarget: "inventory.issue.handle atl:inventory:paris:issue/* atl:settings:paris:site/paris", wantParam: [2]string{"quantity", "1.5"}},
		{name: "issue", typ: "inventory.issue.reported", subject: "IS1", site: "paris", data: map[string]any{"item_id": "I1", "title": "Saw"},
			holders: map[string][]string{"inventory.issue.handle": {u2}}, wantType: catalog.InventoryIssue, wantUsers: []string{u2},
			wantParam: [2]string{"title", "Saw"}},
		{name: "maintenance", typ: "inventory.maintenance.task_due", subject: "P1", site: "paris", data: map[string]any{"item_id": "I1",
			"due_at": due, "assignee_id": u1}, holders: map[string][]string{"inventory.maintenance.manage": {u2}},
			wantType: catalog.InventoryMaintenance, wantUsers: []string{u2, u1}},
		{name: "purchase requested", typ: "finance.purchase.requested", data: map[string]any{"purchase_id": "PU1", "site_id": "paris",
			"project_id": "PR1", "gross_cents": 1200}, holders: map[string][]string{"finance.purchase.approve": {u2}},
			wantType: catalog.FinancePurchaseReq, wantUsers: []string{u2}, wantParam: [2]string{"amount_cents", "1200"},
			wantTarget: "finance.purchase.approve atl:finance:paris:purchase/PU1 atl:settings:paris:site/paris atl:projects:paris:project/PR1"},
		{name: "purchase approved", typ: "finance.purchase.approved", data: map[string]any{"purchase_id": "PU1", "requested_by": u1},
			wantType: catalog.FinancePurchaseDone, wantUsers: []string{u1}, wantParam: [2]string{"decision", "approved"}},
		{name: "purchase refused", typ: "finance.purchase.refused", data: map[string]any{"purchase_id": "PU1", "requested_by": u1},
			wantType: catalog.FinancePurchaseDone, wantUsers: []string{u1}, wantParam: [2]string{"decision", "rejected"}},
		{name: "expense submitted", typ: "finance.expense.submitted", data: map[string]any{"expense_id": "E1", "site_id": "paris", "amount_cents": 990},
			holders: map[string][]string{"finance.expense.approve": {u2}}, wantType: catalog.FinanceExpenseReq, wantUsers: []string{u2}},
		{name: "expense approved", typ: "finance.expense.approved", data: map[string]any{"expense_id": "E1", "requester_id": u1},
			wantType: catalog.FinanceExpenseDone, wantUsers: []string{u1}},
		{name: "expense refused", typ: "finance.expense.refused", data: map[string]any{"expense_id": "E1", "requester_id": u1},
			wantType: catalog.FinanceExpenseDone, wantUsers: []string{u1}},
		{name: "consent expiring", typ: "bank.connection.consent_expiring", data: map[string]any{"site_id": "paris", "provider": "wise", "expires_at": due},
			holders: map[string][]string{"finance.account.manage": {u2}}, wantType: catalog.BankConsentExpiring, wantUsers: []string{u2},
			wantParam: [2]string{"expires_at", "2026-10-09T08:00:00Z"}},
		{name: "consent expired", typ: "bank.connection.consent_expired", data: map[string]any{"site_id": "paris", "provider": "wise"},
			holders: map[string][]string{"finance.account.manage": {u2}}, wantType: catalog.BankConsentExpired, wantUsers: []string{u2}},
		{name: "member added", typ: "projects.project.member_added", data: map[string]any{"project_id": "PR1", "site_id": "paris", "user_id": u1},
			wantType: catalog.ProjectsMemberAdded, wantUsers: []string{u1}},
		{name: "public event", typ: "events.event.created", subject: "EV1", data: map[string]any{"title": "Expo", "visibility": "public", "starts_at": due},
			wantType: catalog.EventsPublicCreated, wantUsers: []string{u1}, wantParam: [2]string{"title", "Expo"}},
		{name: "broadcast", typ: "notifications.broadcast.created", subject: "B1", data: map[string]any{"title": "Hello", "body": "World", "link": "/app"},
			wantType: catalog.Broadcast, wantUsers: []string{u1, u2}, wantParam: [2]string{"body", "World"}},
		{name: "document", typ: "members.document.published", subject: "D1", data: map[string]any{"title": "Charte", "requires_signature": true},
			wantType: catalog.MembersDocument, wantUsers: []string{u1, u2}, wantParam: [2]string{"document", "Charte"}},
	}
	for _, c := range cases {
		h, d, hs, m := newHandler()
		m.optIns, m.active = []string{u1}, []string{u1, u2}
		if c.holders != nil {
			hs.users = c.holders
		}
		if err := h.Handle(context.Background(), event(t, c.typ, c.subject, c.site, "", c.data)); err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if len(d.reqs) != 1 {
			t.Fatalf("%s: %d requests", c.name, len(d.reqs))
		}
		r := d.reqs[0]
		if r.Message.Type != c.wantType || strings.Join(r.Users, ",") != strings.Join(c.wantUsers, ",") || r.Message.EventID == "" {
			t.Errorf("%s: %+v", c.name, r)
		}
		if c.wantParam[0] != "" && r.Message.Params[c.wantParam[0]] != c.wantParam[1] {
			t.Errorf("%s: params %v", c.name, r.Message.Params)
		}
		if c.wantTarget != "" && (len(hs.targets) != 1 || hs.targets[0] != c.wantTarget) {
			t.Errorf("%s: target %v", c.name, hs.targets)
		}
	}
}

func TestHandlerSkipsAndErrors(t *testing.T) {
	h, d, hs, m := newHandler()
	ctx := context.Background()
	skipped := []cloudevent.Event{
		{Type: "borrowing.sheet.submitted", Site: "paris", Data: []byte(`{"sheet_id":"S1"}`)}, // no ID
		event(t, "unrelated.event.type", "", "", "", nil),
		event(t, "borrowing.reminder.due_soon", "", "", "", map[string]any{"sheet_id": "S1", "borrower_kind": "external", "person_id": "P"}),
		event(t, "borrowing.sheet.submitted", "", "", "", map[string]any{"sheet_id": "S1"}),
		event(t, "inventory.stock.low", "", "", "", "not an object"),
		event(t, "events.event.created", "EV1", "", "", map[string]any{"visibility": "private"}),
		event(t, "finance.invoice.payment_applied", "", "", "", map[string]any{"invoice_id": "F1", "status": "partially_paid", "kind": "invoice"}),
		event(t, "finance.purchase.approved", "", "", "", map[string]any{"purchase_id": "../x", "requested_by": u1}),
		event(t, "members.member.erased", "not-a-uuid", "", "", nil),
		event(t, "notifications.broadcast.created", "B1", "", "", map[string]any{"title": ""}),
		event(t, "members.document.published", "D1", "", "", map[string]any{"title": "Charte", "requires_signature": false}),
	}
	for i, ev := range skipped {
		if err := h.Handle(ctx, ev); err != nil || len(d.reqs) != 0 {
			t.Fatalf("event %d: %v %d", i, err, len(d.reqs))
		}
	}
	// Invoice creators are remembered from the created event, then notified when paid.
	_ = h.Handle(ctx, event(t, "finance.invoice.created", "F1", "paris", u1, map[string]any{"invoice_id": "F1"}))
	_ = h.Handle(ctx, event(t, "finance.invoice.created", "F2", "paris", "", map[string]any{"invoice_id": "F2"}))
	if m.creators["F1"] != u1 || m.creators["F2"] != "" {
		t.Fatalf("creators: %v", m.creators)
	}
	_ = h.Handle(ctx, event(t, "finance.invoice.payment_applied", "F2", "paris", "", map[string]any{"invoice_id": "F2", "status": "paid", "kind": "invoice"}))
	if len(d.reqs) != 0 {
		t.Fatal("unknown creator must be skipped")
	}
	paid := event(t, "finance.invoice.payment_applied", "F1", "paris", u2, map[string]any{"invoice_id": "F1", "status": "paid", "kind": "invoice", "number": "F-1"})
	if err := h.Handle(ctx, paid); err != nil || len(d.reqs) != 1 || d.reqs[0].Users[0] != u1 || d.reqs[0].Message.ActorID != u2 {
		t.Fatalf("invoice paid: %+v %v", d.reqs, err)
	}
	if err := h.Handle(ctx, event(t, "members.member.erased", u1, "", "", nil)); err != nil || m.erased[0] != u1 {
		t.Fatal("erasure by subject")
	}
	_ = h.Handle(ctx, event(t, "members.member.erased", "", "", "", map[string]string{"id": u2}))
	if len(m.erased) != 2 {
		t.Fatal("erasure by data id")
	}
	m.forgot = nil
	for _, typ := range []string{"members.member.deleted", "members.member.restored"} {
		if err := h.Handle(ctx, event(t, typ, u1, "", "", nil)); err != nil {
			t.Fatal(err)
		}
	}
	if len(m.forgot) != 2 || m.forgot[0] != u1 || len(m.erased) != 2 {
		t.Fatalf("a deletion must only refresh the contact: forgot %v, erased %v", m.forgot, m.erased)
	}
	hs.err = errDown
	if err := h.Handle(ctx, event(t, "inventory.issue.reported", "IS1", "paris", "", map[string]any{"item_id": "I1"})); !errors.Is(err, errDown) {
		t.Fatalf("holder errors are retried: %v", err)
	}
	m.err = errDown
	for _, typ := range []string{"events.event.created", "notifications.broadcast.created", "members.document.published"} {
		if err := h.Handle(ctx, event(t, typ, "X1", "", "", map[string]any{"title": "t", "visibility": "public", "requires_signature": true})); !errors.Is(err, errDown) {
			t.Fatalf("%s errors are retried: %v", typ, err)
		}
	}
}

func TestAlertsAndTrainings(t *testing.T) {
	d, hs, m := &fakeDispatcher{}, &fakeHolders{users: map[string][]string{"notifications.broadcast.send": {u1}}}, &fakeMisc{}
	a := &Alerts{Dispatcher: d, Holders: hs}
	start := time.Date(2026, 10, 7, 10, 0, 0, 0, time.UTC)
	n, err := a.Handle(context.Background(), AlertBatch{Alerts: []Alert{
		{Status: "firing", Labels: map[string]string{"alertname": "Down", "instance": "api"}, Annotations: map[string]string{"description": "d"}, StartsAt: start, Fingerprint: "f1"},
		{Status: "resolved", Labels: map[string]string{"alertname": "Down"}, Annotations: map[string]string{"summary": "s"}, StartsAt: start, EndsAt: start.Add(time.Hour)},
		{Labels: map[string]string{"alertname": "NoTime"}},
	}})
	if err != nil || n != 3 || !d.reqs[0].AlertList || d.reqs[0].Users[0] != u1 || d.reqs[0].Message.Params["summary"] != "d" {
		t.Fatalf("alerts: %d %v %+v", n, err, d.reqs)
	}
	if d.reqs[0].Message.EventID == d.reqs[1].Message.EventID || d.reqs[1].Message.Params["status"] != "resolved" {
		t.Fatal("firing and resolved are distinct events")
	}
	d.err = errDown
	if _, err := a.Handle(context.Background(), AlertBatch{Alerts: []Alert{{}}}); err == nil {
		t.Fatal("dispatch error")
	}
	hs.err = errDown
	if _, err := a.Handle(context.Background(), AlertBatch{}); err == nil {
		t.Fatal("holder error")
	}

	d.err = nil
	d.reqs = nil
	m.expiring = []clients.Expiring{
		{ID: "V1", MemberID: u1, TrainingName: "Laser", ExpiresAt: start, Active: true},
		{ID: "V2", MemberID: u1, Active: false},
	}
	tr := &Trainings{Members: m, Dispatcher: d, Within: time.Hour}
	if n, err := tr.Run(context.Background()); err != nil || n != 1 || d.reqs[0].Message.Params["training"] != "Laser" {
		t.Fatalf("trainings: %d %v", n, err)
	}
	d.err = errDown
	if _, err := tr.Run(context.Background()); err == nil {
		t.Fatal("dispatch error")
	}
	m.err = errDown
	if _, err := tr.Run(context.Background()); err == nil {
		t.Fatal("members error")
	}
}
