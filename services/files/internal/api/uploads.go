package api

import (
	"time"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/services/files/internal/file"
)

// upload is what a user reads of a file they sent, even once they may not read its owner any more.
type upload struct {
	ID string `json:"id"`
	// OwnerType is "<service>.<type>" of the owner, whose ID may be the one of another person.
	OwnerType string `json:"owner_type"`
	// Name is only set for the owners of namedOwners and for the caller's own profile.
	Name        string    `json:"name,omitempty"`
	ContentType string    `json:"content_type"`
	Size        int64     `json:"size"`
	Purpose     string    `json:"purpose,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
}

// namedOwners are the owner types whose files are not about people. The name of the others (borrowing
// sheets, invoices, orders, profile of someone else) may name a borrower or a customer.
var namedOwners = map[string]bool{"inventory.item": true, "inventory.issue": true, "devices.device": true, "events.event": true,
	"projects.project": true, "finance.expense": true, "finance.purchase": true}

func uploadOf(f file.File, userID string) upload {
	u := upload{ID: f.ID, ContentType: f.ContentType, Size: f.Size, Purpose: f.Purpose, CreatedAt: f.CreatedAt}
	o, err := arn.Parse(f.Owner)
	if err != nil {
		return u
	}
	u.OwnerType = o.Service + "." + o.Leaf().Type
	if namedOwners[u.OwnerType] || o.Service == "members" && o.Path[0] == (arn.Segment{Type: "member", ID: userID}) {
		u.Name = f.Name
	}
	return u
}

// myUploads lists the files sent by the caller.
func (h *Handler) myUploads(c *gin.Context) {
	limit, after, ok := httpx.PageParams(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	uid := principal.FromContext(ctx).SessionUserID()
	files, err := h.Files.Uploads(ctx, uid, after, limit+1)
	out := make([]upload, len(files))
	for i, f := range files {
		out[i] = uploadOf(f, uid)
	}
	httpx.WritePage(c, out, err, limit, func(u upload) string { return u.ID })
}
