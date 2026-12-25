package api

import (
	"time"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/httpx"
)

// ownTask is what a user reads of a task assigned to them, even once out of the project. Its text and
// designs are left out: they come from the order of a customer.
type ownTask struct {
	ID        string     `json:"id"`
	ProjectID string     `json:"project_id"`
	SiteID    string     `json:"site_id"`
	ItemID    string     `json:"item_id,omitempty"`
	Name      string     `json:"name"`
	Status    string     `json:"status"`
	StartedAt *time.Time `json:"started_at,omitempty"`
	DoneAt    *time.Time `json:"done_at,omitempty"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

// myTasks lists the tasks assigned to the caller.
func (h *Handler) myTasks(c *gin.Context) {
	limit, after, ok := httpx.PageParams(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	ts, err := h.Production.OfUser(ctx, uid(ctx), after, limit+1)
	out := make([]ownTask, len(ts))
	for i, t := range ts {
		out[i] = ownTask{ID: t.ID, ProjectID: t.ProjectID, SiteID: t.SiteID, ItemID: t.ItemID, Name: t.Name, Status: t.Status,
			StartedAt: t.StartedAt, DoneAt: t.DoneAt, CreatedAt: t.CreatedAt, UpdatedAt: t.UpdatedAt}
	}
	httpx.WritePage(c, out, err, limit, func(t ownTask) string { return t.ID })
}
