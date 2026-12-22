package sheet

import (
	"context"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/eventstore"
	"github.com/Atelier-Epita/intranet/pkg/lease"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
)

// Checkouts are saved one at a time across replicas. The lease outlives the time given to a
// checkout, waiting included, so it never expires while one is being saved.
const (
	checkoutLease   = "borrowing-checkout"
	checkoutTTL     = 30 * time.Second
	checkoutTimeout = 10 * time.Second
	checkoutPoll    = 20 * time.Millisecond
)

// Approve checks the items out: they must still be available.
func (s *Service) Approve(ctx context.Context, id string) (Sheet, error) {
	sh, err := s.Load(ctx, id)
	if err != nil {
		return sh, err
	}
	switch {
	case sh.Status != StatusPending:
		return sh, problem.Conflict("sheet_not_pending", "only submitted sheets can be approved")
	case !sh.DueAt.After(s.Now.Now()):
		return sh, problem.Validation(map[string]string{"due_at": "future"})
	}
	_, fields, err := s.checkItems(ctx, sh.ID, sh.SiteID, sh.ItemIDs)
	if err != nil {
		return sh, err
	}
	if len(fields) > 0 {
		return sh, itemsUnavailable(fields)
	}
	err = s.exclusively(ctx, func(ctx context.Context) error { return s.checkout(ctx, &sh) })
	return sh, err
}

func itemsUnavailable(fields map[string]string) error {
	p := problem.Conflict("items_unavailable", "some items cannot be borrowed any more")
	p.Fields = fields
	return p
}

// checkout saves the approval of sh unless another sheet took an item since it was checked. The
// active sheets are the only record of who holds an item: nothing has to be released afterwards.
func (s *Service) checkout(ctx context.Context, sh *Sheet) error {
	fields := map[string]string{}
	if err := s.markHeld(ctx, sh.ID, sh.ItemIDs, fields); err != nil {
		return err
	}
	if len(fields) > 0 {
		return itemsUnavailable(fields)
	}
	now, approver := s.Now.Now(), principal.FromContext(ctx).ID
	sh.Status, sh.ApprovedAt, sh.ApprovedBy = StatusOngoing, &now, approver
	return s.save(ctx, sh, sh.Version, "approve",
		eventstore.Change{Type: EventApproved, Data: ApprovedData{SheetID: sh.ID, ApprovedBy: approver}},
		eventstore.Change{Type: EventCheckedOut, Data: CheckedOutData{SheetID: sh.ID, SiteID: sh.SiteID, ItemIDs: sh.ItemIDs}})
}

// exclusively runs fn while no other checkout is being saved. It goes on when the caller
// disconnects, and after a timeout, when the outcome of a write is unknown, it lets the lease
// expire instead of releasing it.
func (s *Service) exclusively(ctx context.Context, fn func(ctx context.Context) error) error {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), checkoutTimeout)
	defer cancel()
	l := lease.New(s.Store.DB, checkoutLease, checkoutTTL)
	for {
		ok, err := l.Acquire(ctx)
		if err != nil {
			return unavailable(err)
		}
		if ok {
			break
		}
		select {
		case <-ctx.Done():
			return unavailable(ctx.Err())
		case <-time.After(checkoutPoll):
		}
	}
	defer func() {
		if ctx.Err() == nil {
			_ = l.Release(ctx)
		}
	}()
	return fn(ctx)
}
