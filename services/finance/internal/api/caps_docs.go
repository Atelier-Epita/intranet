package api

import (
	"github.com/Atelier-Epita/intranet/services/finance/internal/access"
	"github.com/Atelier-Epita/intranet/services/finance/internal/budget"
	"github.com/Atelier-Epita/intranet/services/finance/internal/einvoice"
	"github.com/Atelier-Epita/intranet/services/finance/internal/expense"
	"github.com/Atelier-Epita/intranet/services/finance/internal/invoice"
	"github.com/Atelier-Epita/intranet/services/finance/internal/purchase"
	"github.com/Atelier-Epita/intranet/services/finance/internal/quote"
)

// paymentRecord is the getter of finance.payment.record on the site of a document.
func paymentRecord(p *planner, site string) func([]bool) bool {
	return p.want(access.PaymentRecord, access.Collection(access.TypePayment, site))
}

// quoteCaps: edit, delete (drafts), change_status, convert (signed, not
// converted yet), request_signature (sent), sign (follow or withdraw the request in progress).
func quoteCaps(p *planner, q *quote.Quote) func([]bool) {
	upd := p.want(access.QuoteUpdate, q.ARN(), q.Parents()...)
	del := p.want(access.QuoteDelete, q.ARN(), q.Parents()...)
	conv := never
	if q.Status == quote.StatusSigned && q.InvoiceID == "" {
		conv = p.want(access.InvoiceCreate, access.ARN(access.TypeInvoice, q.SiteID, q.ID), q.Parents()...)
	}
	return func(r []bool) {
		draft := q.Status == quote.StatusDraft
		q.Capabilities = access.Capabilities{
			"edit": draft && upd(r), "delete": draft && del(r),
			"change_status": len(q.Transitions()) > 0 && upd(r), "convert": upd(r) && conv(r),
			"request_signature": q.Status == quote.StatusSent && q.Signing == nil && p.session && upd(r),
			"sign":              q.Signing != nil && upd(r),
		}
	}
}

// invoiceCaps: edit, delete, issue (drafts), archive (pending PDF), credit (issued invoices not
// fully credited), record_payment (issued documents with an amount due), transmit (to the approved
// platform: not sent yet, or rejected).
func invoiceCaps(p *planner, inv *invoice.Invoice) func([]bool) {
	upd := p.want(access.InvoiceUpdate, inv.ARN(), inv.Parents()...)
	del := p.want(access.InvoiceDelete, inv.ARN(), inv.Parents()...)
	issue := p.want(access.InvoiceIssue, inv.ARN(), inv.Parents()...)
	create := p.want(access.InvoiceCreate, inv.ARN(), inv.Parents()...)
	pay := never
	if inv.Issued() && inv.DueCents() > 0 {
		pay = paymentRecord(p, inv.SiteID)
	}
	return func(r []bool) {
		draft := !inv.Issued()
		inv.Capabilities = access.Capabilities{
			"edit": draft && upd(r), "delete": draft && del(r), "issue": draft && issue(r),
			"archive":        inv.Issued() && inv.PDF != nil && inv.PDF.State != invoice.PDFReady && issue(r),
			"credit":         inv.Issued() && inv.Kind == invoice.KindInvoice && inv.CreditedCents < inv.Totals.GrossCents && create(r),
			"record_payment": pay(r), "transmit": p.platform && inv.Transmittable() && issue(r),
		}
	}
}

// purchaseCaps: edit, approve, refuse (approvers, never the requester), order, receive, cancel, attach_invoice, record_payment.
func purchaseCaps(p *planner, pu *purchase.Purchase) func([]bool) {
	approver := p.want(access.PurchaseApprove, pu.ARN(), pu.Parents()...)
	request := never
	if pu.RequestedBy != "" && pu.RequestedBy == p.uid {
		request = p.want(access.PurchaseRequest, pu.ARN(), pu.Parents()...)
	}
	decide := never
	if pu.RequestedBy != p.uid && pu.RequestedBy != p.id {
		decide = approver
	}
	pay := never
	if pu.Status == purchase.StatusInvoiced && pu.GrossCents > pu.PaidCents {
		pay = paymentRecord(p, pu.SiteID)
	}
	return func(r []bool) {
		actor, s := request(r) || approver(r), pu.Status
		pending := s == purchase.StatusRequested
		pu.Capabilities = access.Capabilities{
			"edit": pending && actor, "approve": pending && decide(r), "refuse": pending && decide(r),
			"order":          s == purchase.StatusApproved && actor,
			"receive":        pu.Receivable() && actor,
			"cancel":         (pending || s == purchase.StatusApproved || s == purchase.StatusOrdered) && actor,
			"attach_invoice": s == purchase.StatusReceived && approver(r),
			"record_payment": pay(r),
		}
	}
}

// expenseCaps: edit, delete, submit (requester), approve, refuse (approvers, never the
// requester), record_payment.
func expenseCaps(p *planner, e *expense.Expense) func([]bool) {
	mine := e.RequesterID == p.uid
	submit, approve := never, never
	if mine {
		submit = p.want(access.ExpenseSubmit, e.ARN(), e.Parents()...)
	} else {
		approve = p.want(access.ExpenseApprove, e.ARN(), e.Parents()...)
	}
	pay := never
	if e.Status == expense.StatusApproved && e.AmountCents > e.PaidCents {
		pay = paymentRecord(p, e.SiteID)
	}
	return func(r []bool) {
		own := mine && (p.session || submit(r)) // API keys act as the requester with the submit scope only
		decide := e.Status == expense.StatusSubmitted && approve(r)
		e.Capabilities = access.Capabilities{
			"edit": own && e.Editable(), "delete": own && (e.Status == expense.StatusDraft || e.Status == expense.StatusRefused),
			"submit": mine && e.Status == expense.StatusDraft && submit(r), "approve": decide, "refuse": decide,
			"record_payment": pay(r),
		}
	}
}

// budgetCaps: edit, delete (finance.budget.manage).
func budgetCaps(p *planner, b *budget.Budget) func([]bool) {
	manage := p.want(access.BudgetManage, b.ARN(), b.Parents()...)
	return func(r []bool) { b.Capabilities = access.Capabilities{"edit": manage(r), "delete": manage(r)} }
}

// receivedCaps: answer (approve, dispute, refuse), attach (to a purchase).
func receivedCaps(p *planner, r *einvoice.Received) func([]bool) {
	process := p.want(access.ReceivedProcess, r.ARN())
	return func(res []bool) {
		r.Capabilities = access.Capabilities{"answer": r.Open() && process(res), "attach": r.Attachable() && process(res)}
	}
}
