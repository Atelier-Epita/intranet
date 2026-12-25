package order_test

import (
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/services/sales/internal/order"
	"github.com/Atelier-Epita/intranet/services/sales/internal/testenv"
)

func TestStatusWorkflow(t *testing.T) {
	s := newShop(t)
	o := s.create(t, s.input(s.poloLine("POLO-M", 1)))
	code(t, mustFail(s.Orders.ChangeStatus(ctx, o, order.StatusReady)), "invalid_transition")
	field(t, mustFail(s.Orders.ChangeStatus(ctx, o, "bogus")), "status", "oneof")

	empty := s.create(t, order.Input{SiteID: "paris"})
	err := mustFail(s.Orders.ChangeStatus(ctx, empty, order.StatusConfirmed))
	field(t, err, "customer_id", "required")
	field(t, err, "lines", "count")

	for _, to := range []string{order.StatusConfirmed, order.StatusInProduction, order.StatusReady, order.StatusDelivered, order.StatusClosed} {
		var err error
		if o, err = s.Orders.ChangeStatus(ctx, o, to); err != nil || o.Status != to {
			t.Fatalf("to %s: %v", to, err)
		}
		if o.CanMove(order.StatusCancelled) != (to != order.StatusDelivered && to != order.StatusClosed) {
			t.Fatalf("cancellation of a %s order", to)
		}
		if to == order.StatusDelivered { // its stock is consumed
			code(t, mustFail(s.Orders.ChangeStatus(ctx, o, order.StatusCancelled)), "invalid_transition")
		}
	}
	if o.ConfirmedAt == nil || o.Version != 6 {
		t.Fatalf("confirmed at %v version %d", o.ConfirmedAt, o.Version)
	}
	for _, to := range []string{order.StatusCancelled, order.StatusConfirmed} {
		code(t, mustFail(s.Orders.ChangeStatus(ctx, o, to)), "invalid_transition")
	}
	code(t, mustFail(s.Orders.Update(ctx, o, s.input(s.poloLine("POLO-M", 1)))), "order_locked")
	if len(s.Audits(t, "sales.order.confirm")) != 1 || len(s.Audits(t, "sales.order.status")) != 4 ||
		len(s.Published(t, "sales.order.v1", "sales.order.status_changed")) != 4 || len(s.Published(t, "sales.order.v1", "sales.order.confirmed")) != 1 {
		t.Fatal("transitions not audited or published")
	}
	if got := order.TransitionPermission(order.StatusConfirmed); got != order.PermConfirm ||
		order.TransitionPermission(order.StatusCancelled) != order.PermCancel || order.TransitionPermission(order.StatusReady) != order.PermUpdate {
		t.Errorf("permissions %s", got)
	}

	c := s.confirmed(t, s.input(s.poloLine("POLO-M", 1)))
	c, err = s.Orders.ChangeStatus(ctx, c, order.StatusCancelled)
	if err != nil || c.Status != order.StatusCancelled || len(s.Published(t, "sales.order.v1", "sales.order.cancelled")) != 1 {
		t.Fatalf("cancel %v", err)
	}
	code(t, mustFail(s.Orders.ChangeStatus(ctx, c, order.StatusCancelled)), "invalid_transition")
}

func TestAmendingAConfirmedOrderKeepsRevisions(t *testing.T) {
	s := newShop(t)
	o := s.confirmed(t, s.input(s.poloLine("POLO-M", 10)))
	line := o.Lines[0]
	in := s.input(order.LineInput{ID: line.ID, ProductID: s.Polo.ID, VariantSKU: "POLO-M", Quantity: 12})
	field(t, mustFail(s.Orders.Update(ctx, o, in)), "reason", "required")

	in.Reason = " Le club en veut deux de plus "
	amended, err := s.Orders.Update(ctx, o, in)
	if err != nil || amended.Revision != 1 || amended.Lines[0].Quantity != 12 || amended.Lines[0].ID != line.ID || amended.Status != order.StatusConfirmed {
		t.Fatalf("amend %v %+v", err, amended)
	}
	revs, err := s.Orders.Revisions(ctx, amended)
	if err != nil || len(revs) != 1 || revs[0].Revision != 0 || revs[0].Reason != "Le club en veut deux de plus" ||
		revs[0].Order.Lines[0].Quantity != 10 || revs[0].CreatedBy != testenv.Seller {
		t.Fatalf("revisions %v %+v", err, revs)
	}
	in.Lines[0].Quantity, in.Reason = 8, "Retour à 8"
	again, err := s.Orders.Update(ctx, amended, in)
	if err != nil || again.Revision != 2 {
		t.Fatalf("second amendment %v", err)
	}
	if revs, _ = s.Orders.Revisions(ctx, again); len(revs) != 2 || revs[0].Revision != 1 {
		t.Fatalf("latest revision first: %+v", revs)
	}
	if len(s.Audits(t, "sales.order.amend")) != 2 || len(s.Published(t, "sales.order.v1", "sales.order.amended")) != 2 {
		t.Fatal("amendments not audited or published")
	}
	d := s.create(t, s.input(s.poloLine("POLO-M", 1)))
	if upd, err := s.Orders.Update(ctx, d, s.input(s.poloLine("POLO-M", 2))); err != nil || upd.Revision != 0 {
		t.Fatalf("draft edits are not revisions: %v", err)
	}
	if revs, _ = s.Orders.Revisions(ctx, d); len(revs) != 0 {
		t.Fatal("draft has revisions")
	}
	code(t, mustFail(s.Orders.Update(ctx, o, in)), "concurrent_modification")
}

func TestDelete(t *testing.T) {
	s := newShop(t)
	d := s.create(t, s.input(s.poloLine("POLO-M", 1)))
	if err := s.Orders.Delete(ctx, d); err != nil {
		t.Fatal(err)
	}
	_, err := s.Orders.Load(ctx, d.ID)
	code(t, err, "order_not_found")
	c := s.confirmed(t, s.input(s.poloLine("POLO-M", 1)))
	code(t, s.Orders.Delete(ctx, c), "order_not_draft")
	q := s.create(t, s.input(s.poloLine("POLO-M", 1)))
	q, err = s.Orders.GenerateQuote(ctx, q)
	if err != nil {
		t.Fatal(err)
	}
	code(t, s.Orders.Delete(ctx, q), "order_has_documents")
}

func TestListScopeFiltersAndPages(t *testing.T) {
	s := newShop(t)
	var paris []order.Order
	for range 3 {
		paris = append(paris, s.create(t, s.input(s.poloLine("POLO-M", 1))))
	}
	lyonIn := s.input(s.poloLine("POLO-M", 1))
	lyonIn.SiteID, lyonIn.Subject = "lyon", "Commande Lyon"
	lyon := s.create(t, lyonIn)
	if _, err := s.Orders.ChangeStatus(ctx, paris[0], order.StatusConfirmed); err != nil {
		t.Fatal(err)
	}

	all := authzclient.Scope{All: true}
	list := func(f order.Filter, after string, limit int) []order.Order {
		t.Helper()
		got, err := s.Orders.List(ctx, f, after, limit)
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	if got := list(order.Filter{Scope: all}, "", 10); len(got) != 4 {
		t.Fatalf("all %d", len(got))
	}
	if got := list(order.Filter{Scope: authzclient.Scope{Sites: []string{"lyon"}}}, "", 10); len(got) != 1 || got[0].ID != lyon.ID {
		t.Fatalf("site scope %+v", got)
	}
	if got := list(order.Filter{Scope: authzclient.Scope{IDs: []string{paris[1].ID}}}, "", 10); len(got) != 1 || got[0].ID != paris[1].ID {
		t.Fatalf("id scope %+v", got)
	}
	if got := list(order.Filter{Scope: authzclient.Scope{}}, "", 10); len(got) != 0 {
		t.Fatalf("empty scope sees %d orders", len(got))
	}
	if got := list(order.Filter{Scope: all, Site: "paris", Statuses: []string{order.StatusDraft}}, "", 10); len(got) != 2 {
		t.Fatalf("site and status %d", len(got))
	}
	if got := list(order.Filter{Scope: all, Customer: testenv.Customer, Query: "lyon"}, "", 10); len(got) != 1 {
		t.Fatalf("search %d", len(got))
	}
	if got := list(order.Filter{Scope: all, Query: "C-PARIS-2026-0002"}, "", 10); len(got) != 1 || got[0].ID != paris[1].ID {
		t.Fatalf("search by number %+v", got)
	}
	first := list(order.Filter{Scope: all}, "", 2)
	if rest := list(order.Filter{Scope: all}, first[1].ID, 2); len(first) != 2 || len(rest) != 2 || rest[0].ID == first[1].ID {
		t.Fatalf("pages %d %d", len(first), len(rest))
	}
}
