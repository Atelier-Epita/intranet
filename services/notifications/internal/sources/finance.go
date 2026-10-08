package sources

import (
	"context"
	"regexp"
	"slices"
	"strconv"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/cloudevent"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/catalog"
)

// Finance, bank and broadcast sources.

var memberRe = regexp.MustCompile(`^[0-9a-f-]{36}$`)

type financeData struct {
	PurchaseID  string `json:"purchase_id"`
	ExpenseID   string `json:"expense_id"`
	InvoiceID   string `json:"invoice_id"`
	SiteID      string `json:"site_id"`
	ProjectID   string `json:"project_id"`
	Status      string `json:"status"`
	Kind        string `json:"kind"`
	Number      string `json:"number"`
	RequestedBy string `json:"requested_by"`
	RequesterID string `json:"requester_id"`
	GrossCents  int64  `json:"gross_cents"`
	AmountCents int64  `json:"amount_cents"`
}

func amount(c int64) string { return strconv.FormatInt(c, 10) }

// approvalRequested notifies the approvers of a purchase or expense claim.
func approvalRequested(typ, kind, permission string) mapper {
	return func(ctx context.Context, h *Handler, ev cloudevent.Event) error {
		var d financeData
		if !h.decode(ctx, ev, &d) {
			return nil
		}
		id, cents, link := d.PurchaseID, d.GrossCents, "/app/finance/purchases/"
		if kind == "expense" {
			id, cents, link = d.ExpenseID, d.AmountCents, "/app/finance/expenses/"
		}
		if !validID(id) || !validSite(d.SiteID) {
			return nil
		}
		m := message(ev, typ, d.SiteID, link+id, map[string]string{"amount_cents": amount(cents)})
		return h.toHolders(ctx, m, permission, arn.New("finance", d.SiteID, kind, id), parents(d.SiteID, d.ProjectID))
	}
}

// decided notifies the requester of an approval or refusal.
func decided(typ, kind, decision string) mapper {
	return func(ctx context.Context, h *Handler, ev cloudevent.Event) error {
		var d financeData
		if !h.decode(ctx, ev, &d) {
			return nil
		}
		id, user, cents, link := d.PurchaseID, d.RequestedBy, d.GrossCents, "/app/finance/purchases/"
		if kind == "expense" {
			id, user, cents, link = d.ExpenseID, d.RequesterID, d.AmountCents, "/app/finance/expenses/"
		}
		if !validID(id) || user == "" {
			return nil
		}
		m := message(ev, typ, d.SiteID, link+id, map[string]string{"decision": decision, "amount_cents": amount(cents)})
		return h.toUsers(ctx, m, user)
	}
}

func invoiceCreated(ctx context.Context, h *Handler, ev cloudevent.Event) error {
	var d financeData
	if !h.decode(ctx, ev, &d) || !validID(d.InvoiceID) || ev.ActorKind != string(principal.KindUser) || ev.ActorID == "" {
		return nil
	}
	return h.Creators.SetCreator(ctx, d.InvoiceID, ev.ActorID)
}

func invoicePaid(ctx context.Context, h *Handler, ev cloudevent.Event) error {
	var d financeData
	if !h.decode(ctx, ev, &d) || !validID(d.InvoiceID) || !slices.Contains([]string{"paid", "payee"}, d.Status) ||
		!slices.Contains([]string{"invoice", "facture"}, d.Kind) {
		return nil
	}
	creator, err := h.Creators.Creator(ctx, d.InvoiceID)
	if err != nil || creator == "" {
		return err
	}
	m := message(ev, catalog.FinanceInvoicePaid, d.SiteID, "/app/finance/invoices/"+d.InvoiceID,
		map[string]string{"number": d.Number, "amount_cents": amount(d.GrossCents)})
	return h.toUsers(ctx, m, creator)
}

func consent(typ string) mapper {
	return func(ctx context.Context, h *Handler, ev cloudevent.Event) error {
		var d struct {
			ConnectionID string     `json:"connection_id"`
			SiteID       string     `json:"site_id"`
			Provider     string     `json:"provider"`
			ExpiresAt    *time.Time `json:"expires_at"`
		}
		if !h.decode(ctx, ev, &d) || !validSite(d.SiteID) {
			return nil
		}
		params := map[string]string{"provider": d.Provider}
		if d.ExpiresAt != nil {
			params["expires_at"] = rfc3339(*d.ExpiresAt)
		}
		m := message(ev, typ, d.SiteID, "/app/finance/bank", params)
		return h.toHolders(ctx, m, "finance.account.manage", arn.New("finance", d.SiteID, "account", arn.Wildcard), parents(d.SiteID, ""))
	}
}

func broadcastCreated(ctx context.Context, h *Handler, ev cloudevent.Event) error {
	var d struct {
		Title string `json:"title"`
		Body  string `json:"body"`
		Link  string `json:"link"`
	}
	if !h.decode(ctx, ev, &d) || d.Title == "" {
		return nil
	}
	users, err := h.Directory.ActiveIDs(ctx, h.MaxBroadcast)
	if err != nil {
		return err
	}
	m := message(ev, catalog.Broadcast, "", d.Link, map[string]string{"title": d.Title, "body": d.Body})
	m.Params["body"] = clip(d.Body, 4000)
	return h.toUsers(ctx, m, users...)
}

func init() {
	on("finance.purchase.requested", approvalRequested(catalog.FinancePurchaseReq, "purchase", "finance.purchase.approve"))
	on("finance.purchase.approved", decided(catalog.FinancePurchaseDone, "purchase", "approved"))
	on("finance.purchase.refused", decided(catalog.FinancePurchaseDone, "purchase", "rejected"))
	on("finance.expense.submitted", approvalRequested(catalog.FinanceExpenseReq, "expense", "finance.expense.approve"))
	on("finance.expense.approved", decided(catalog.FinanceExpenseDone, "expense", "approved"))
	on("finance.expense.refused", decided(catalog.FinanceExpenseDone, "expense", "rejected"))
	on("finance.invoice.created", invoiceCreated)
	on("finance.invoice.payment_applied", invoicePaid)
	on("bank.connection.consent_expiring", consent(catalog.BankConsentExpiring))
	on("bank.connection.consent_expired", consent(catalog.BankConsentExpired))
	on("notifications.broadcast.created", broadcastCreated)
}
