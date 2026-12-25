package api

import (
	"regexp"
	"slices"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
)

// ownRecord is what a user reads of the records of their own actions. The related IDs (refs) are left
// out: they may be those of other people.
type ownRecord struct {
	ID        string         `json:"id"`
	Time      time.Time      `json:"time"`
	Service   string         `json:"service"`
	Action    string         `json:"action"`
	Resource  string         `json:"resource,omitempty"`
	Outcome   audit.Outcome  `json:"outcome"`
	ActorKind principal.Kind `json:"actor_kind"`
	AdminMode bool           `json:"admin_mode,omitempty"`
	IP        string         `json:"ip,omitempty"`
}

var (
	uuidRe = regexp.MustCompile(`(?i)^[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}$`)
	// personTypes are the resources that stand for a person, whatever their ID.
	personTypes = []string{"member", "person", "customer", "supplier"}
)

// ownResource masks in resource the IDs of people other than userID: Keycloak IDs are the only UUIDs.
func ownResource(resource, userID string) string {
	a, err := arn.Parse(resource)
	if err != nil {
		return ""
	}
	for i, s := range a.Path {
		if s.ID != userID && (uuidRe.MatchString(s.ID) || slices.Contains(personTypes, s.Type)) {
			a.Path[i].ID = arn.Wildcard
		}
	}
	return a.String()
}

// own lists the records of the caller's actions, without the permission of the audit log.
func (h *Handler) own(c *gin.Context) {
	limit, before, ok := httpx.PageParams(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	uid := principal.FromContext(ctx).SessionUserID()
	recs, err := h.Store.Own(ctx, uid, before, limit+1)
	if err != nil {
		err = problem.Unavailable("audit store unavailable").Wrap(err)
	}
	out := make([]ownRecord, len(recs))
	for i, r := range recs {
		out[i] = ownRecord{ID: r.ID, Time: r.Time, Service: r.Service, Action: r.Action, Resource: ownResource(r.Resource, uid),
			Outcome: r.Outcome, ActorKind: r.ActorKind, AdminMode: r.AdminMode, IP: r.IP}
	}
	httpx.WritePage(c, out, err, limit, func(r ownRecord) string { return r.ID })
}
