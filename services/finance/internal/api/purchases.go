package api

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/finance/internal/access"
	"github.com/Atelier-Epita/intranet/services/finance/internal/purchase"
)

// errNoSession rejects ?mine=true for API keys and services.
var errNoSession = problem.Forbidden("a user session is required")

type workflowQuery struct {
	Site    string `form:"site" binding:"max=64"`
	Project string `form:"project" binding:"max=32"`
	Status  string `form:"status" binding:"max=200"`
	Budget  string `form:"budget" binding:"max=32"`
	Mine    bool   `form:"mine"`
	Q       string `form:"q" binding:"max=100"`
}

// requests returns whose documents a list shows: those of the signed-in user and, unless mine is
// set, those of the Lookup scope of perm.
func (h *Handler) requests(ctx context.Context, mine bool, perm string) (user string, scope authzclient.Scope, err error) {
	user = session(ctx)
	if !mine {
		scope, err = h.Authz.Lookup(ctx, perm)
	} else if user == "" {
		err = errNoSession
	}
	return user, scope, err
}

func (h *Handler) purchases() docs[purchase.Purchase] {
	return docs[purchase.Purchase]{h: h, load: h.Purchases.Load, read: h.canReadPurchase,
		notFound: problem.NotFound("purchase_not_found", "purchase not found"), caps: purchaseCaps}
}

func (h *Handler) registerPurchases(g *gin.RouterGroup) {
	d := h.purchases()
	g.GET("", h.listPurchases)
	g.POST("", create(d, can[purchase.Purchase](h, access.PurchaseRequest), h.Purchases.Prepare,
		func(ctx context.Context, p purchase.Purchase, _ purchase.Input) (purchase.Purchase, error) {
			if err := h.mayCharge(ctx, h.purchaseCharge(ctx, p), charge{}); err != nil {
				return p, err
			}
			return h.Purchases.Create(ctx, p)
		}))
	g.GET("/:id", d.get)
	g.PATCH("/:id", change(d, http.StatusOK, required, h.requesterOrApprover,
		func(ctx context.Context, p purchase.Purchase, in purchase.Input) (purchase.Purchase, error) {
			moved := p
			moved.ProjectID = in.ProjectID
			if err := move(ctx, h.requesterOrApprover, moved, p.ProjectID, in.ProjectID); err != nil {
				return p, err
			}
			moved.BudgetID = in.BudgetID
			if err := h.mayCharge(ctx, h.purchaseCharge(ctx, moved), h.purchaseCharge(ctx, p)); err != nil {
				return p, err
			}
			return h.Purchases.Update(ctx, p, in)
		}))
	to := func(status string, allow guard[purchase.Purchase]) gin.HandlerFunc {
		return change(d, http.StatusOK, optional, allow, func(ctx context.Context, p purchase.Purchase, in purchase.Decision) (purchase.Purchase, error) {
			return h.Purchases.Move(ctx, p, status, in)
		})
	}
	decide := func(status string) gin.HandlerFunc {
		return change(d, http.StatusOK, required, h.purchaseApprover, func(ctx context.Context, p purchase.Purchase, in decision) (purchase.Purchase, error) {
			if err := reviewed(in.Version, p.Version); err != nil {
				return p, err
			}
			return h.Purchases.Move(ctx, p, status, purchase.Decision{Comment: in.Comment})
		})
	}
	g.POST("/:id/approve", decide(purchase.StatusApproved))
	g.POST("/:id/refuse", decide(purchase.StatusRefused))
	g.POST("/:id/order", to(purchase.StatusOrdered, h.requesterOrApprover))
	g.POST("/:id/receive", change(d, http.StatusOK, optional, h.requesterOrApprover, h.Purchases.Receive))
	g.POST("/:id/cancel", to(purchase.StatusCancelled, h.requesterOrApprover))
	g.POST("/:id/invoice", change(d, http.StatusOK, required, can[purchase.Purchase](h, access.PurchaseApprove), h.Purchases.AttachInvoice))
}

// purchaseApprover holds finance.purchase.approve and is not the requester (no self-approval).
func (h *Handler) purchaseApprover(ctx context.Context, p purchase.Purchase) error {
	by := principal.FromContext(ctx)
	if p.RequestedBy == by.ID || p.RequestedBy == by.UserID() { //nolint:forbidigo // refuses self-approval, keys included
		return problem.Forbidden("a purchase cannot be approved by its requester").WithCode("self_approval")
	}
	return can[purchase.Purchase](h, access.PurchaseApprove)(ctx, p)
}

// requesterOrApprover lets the requester (still allowed to request) or an approver act.
func (h *Handler) requesterOrApprover(ctx context.Context, p purchase.Purchase) error {
	if p.RequestedBy != "" && p.RequestedBy == principal.FromContext(ctx).UserID() { //nolint:forbidigo // the permission is checked below
		err := can[purchase.Purchase](h, access.PurchaseRequest)(ctx, p)
		if err == nil || !authzclient.Denied(err) {
			return err
		}
	}
	return can[purchase.Purchase](h, access.PurchaseApprove)(ctx, p)
}

func (h *Handler) ownsPurchase(ctx context.Context, p purchase.Purchase) bool {
	return h.owns(ctx, p.RequestedBy, access.PurchaseRequest, p)
}

// canReadPurchase allows the requester and finance.purchase.read holders (project scoped).
func (h *Handler) canReadPurchase(ctx context.Context, p purchase.Purchase) error {
	if h.ownsPurchase(ctx, p) {
		return nil
	}
	return can[purchase.Purchase](h, access.PurchaseRead)(ctx, p)
}

func (h *Handler) listPurchases(c *gin.Context) {
	limit, after, order, ok := httpx.SortParams(c, purchase.Sorts)
	var q workflowQuery
	if !ok || !httpx.BindQuery(c, &q) {
		return
	}
	ctx := c.Request.Context()
	user, scope, err := h.requests(ctx, q.Mine, access.PurchaseRead)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	items, err := h.Purchases.List(ctx, purchase.Filter{Order: order, Scope: scope, UserID: user, Mine: q.Mine, Site: q.Site, Project: q.Project,
		Statuses: statuses(q.Status), Budget: q.Budget, Query: q.Q}, after, limit+1)
	h.purchases().sendPage(c, items, err, limit, order)
}
