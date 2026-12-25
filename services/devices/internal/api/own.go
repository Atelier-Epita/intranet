package api

import (
	"time"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/principal"
)

// ownPrint is what a user reads of a print attributed to them without devices.device.read: neither who
// attributed it nor the stock it used.
type ownPrint struct {
	ID             string     `json:"id"`
	DeviceID       string     `json:"device_id"`
	SiteID         string     `json:"site_id"`
	ProjectID      string     `json:"project_id,omitempty"`
	Filename       string     `json:"filename"`
	Status         string     `json:"status"`
	StartedAt      *time.Time `json:"started_at,omitempty"`
	EndedAt        *time.Time `json:"ended_at,omitempty"`
	PrintDuration  float64    `json:"print_duration_s"`
	FilamentUsedMM float64    `json:"filament_used_mm"`
	AttributedAt   *time.Time `json:"attributed_at,omitempty"`
}

// myPrints lists the prints attributed to the caller.
func (h *Handler) myPrints(c *gin.Context) {
	limit, before, ok := httpx.PageParams(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	ps, err := h.Prints.OfUser(ctx, principal.FromContext(ctx).SessionUserID(), before, limit+1)
	out := make([]ownPrint, len(ps))
	for i, p := range ps {
		out[i] = ownPrint{ID: p.ID, DeviceID: p.DeviceID, SiteID: p.SiteID, ProjectID: p.ProjectID, Filename: p.Filename,
			Status: p.Status, StartedAt: p.StartedAt, EndedAt: p.EndedAt, PrintDuration: p.PrintDuration,
			FilamentUsedMM: p.FilamentUsedMM, AttributedAt: p.AttributedAt}
	}
	httpx.WritePage(c, out, err, limit, func(p ownPrint) string { return p.ID })
}
