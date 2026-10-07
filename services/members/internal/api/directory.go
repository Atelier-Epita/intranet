package api

import (
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/members/internal/member"
)

// directoryMaxLimit caps directory pages (pickers only need a few results).
const directoryMaxLimit = 50

type directoryQuery struct {
	Query string `form:"q" binding:"max=128"`
	IDs   string `form:"ids" binding:"max=4096"`
}

// directory lists the public cards of active members. Users need no grant (pickers, names);
// other principals (API keys, services) need members.member.read and only see their scope.
func (h *Handler) directory(c *gin.Context) {
	p, after, ok := params(c)
	if !ok {
		return
	}
	var q directoryQuery
	if !httpx.BindQuery(c, &q) {
		return
	}
	f := member.DirectoryFilter{Query: q.Query, IDs: splitIDs(q.IDs)}
	if len(f.IDs) > member.MaxDirectoryIDs {
		fail(c, problem.Validation(map[string]string{"ids": "max"}))
		return
	}
	scope, ok := h.directoryScope(c)
	if !ok {
		return
	}
	f.Scope = scope
	limit := min(p.Limit, directoryMaxLimit)
	es, err := h.Members.PublicDirectory(c.Request.Context(), f, after, limit+1)
	respond(c, es, err, limit, func(e member.Entry) string { return e.ID })
}

func (h *Handler) directoryScope(c *gin.Context) (authzclient.Scope, bool) {
	ctx := c.Request.Context()
	if principal.FromContext(ctx).Kind == principal.KindUser {
		return authzclient.Scope{All: true}, true
	}
	scope, err := h.Authz.Lookup(ctx, PermRead)
	if err != nil {
		httpx.Fail(c, err)
		return scope, false
	}
	if scope.Empty() {
		fail(c, problem.Forbidden("permission denied"))
		return scope, false
	}
	return scope, true
}

// splitIDs parses a comma-separated ID list, dropping blanks and duplicates.
func splitIDs(s string) []string {
	var out []string
	seen := map[string]bool{}
	for _, id := range strings.Split(s, ",") {
		if id = strings.TrimSpace(id); id != "" && !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	return out
}
