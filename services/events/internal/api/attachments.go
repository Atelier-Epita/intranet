package api

import (
	"context"

	"github.com/Atelier-Epita/intranet/pkg/attachment"
	"github.com/Atelier-Epita/intranet/services/events/internal/event"
)

// authorizeAttachment answers the files service about the files of events (holders of the permission on
// their project). Reading also needs to see the details of the event.
func (h *Handler) authorizeAttachment(ctx context.Context, req attachment.Request) error {
	if req.Owner.Leaf().Type != "event" {
		return attachment.ErrUnknownOwner
	}
	e, err := h.Events.Load(ctx, req.Owner.Leaf().ID)
	err = attachment.Check(ctx, h.Authz, req, e, err)
	if err != nil || req.Write || e.Visibility == event.Public {
		return err
	}
	a, err := h.access(ctx)
	if err == nil && a.Level(e) != event.Full {
		return attachment.ErrUnknownOwner
	}
	return err
}
