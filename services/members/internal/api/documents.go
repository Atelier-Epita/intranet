package api

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/members/internal/agreement"
)

func (h *Handler) registerDocuments(g *gin.RouterGroup) {
	g.GET("/documents", h.listDocuments)
	g.POST("/documents", h.createDocument)
	g.GET("/documents/me", h.myDocuments)
	g.GET("/documents/:did", h.getDocument)
	g.PATCH("/documents/:did", h.updateDocument)
	g.GET("/documents/:did/versions", h.documentVersions)
	g.POST("/documents/:did/versions", h.publishDocument)
	g.GET("/documents/:did/signatories", h.signatories)
	g.POST("/documents/:did/signature", h.signDocument)
	g.GET("/documents/:did/signature", h.documentSession)
	g.POST("/documents/:did/signature/refresh", h.refreshDocument)
}

// documentDetail adds the progress of the signatures to a document.
type documentDetail struct {
	agreement.Document
	Progress *agreement.Progress `json:"progress,omitempty"`
}

func (h *Handler) manageDocuments(c *gin.Context) bool {
	return h.check(c, PermDocuments, agreement.ARN(arn.Wildcard))
}

func (h *Handler) listDocuments(c *gin.Context) {
	limit, after, ok := httpx.PageParams(c)
	if !ok || !h.manageDocuments(c) {
		return
	}
	ds, err := h.Documents.List(c.Request.Context(), c.Query("archived") == "true", after, limit+1)
	httpx.WritePage(c, ds, err, limit, func(d agreement.Document) string { return d.ID })
}

func (h *Handler) createDocument(c *gin.Context) {
	var in agreement.Input
	if !httpx.BindJSON(c, &in) || !h.manageDocuments(c) {
		return
	}
	reply(c, http.StatusCreated)(h.Documents.Create(c.Request.Context(), in))
}

// loadDocument loads :did for a manager.
func (h *Handler) loadDocument(c *gin.Context) (agreement.Document, bool) {
	if !h.manageDocuments(c) {
		return agreement.Document{}, false
	}
	d, err := h.Documents.Get(c.Request.Context(), c.Param("did"))
	if err != nil {
		httpx.Fail(c, err)
	}
	return d, err == nil
}

func (h *Handler) getDocument(c *gin.Context) {
	d, ok := h.loadDocument(c)
	if !ok {
		return
	}
	out := documentDetail{Document: d}
	if d.Current != nil {
		p, err := h.Documents.Progress(c.Request.Context(), d)
		if err != nil {
			httpx.Fail(c, err)
			return
		}
		out.Progress = &p
	}
	c.JSON(http.StatusOK, out)
}

func (h *Handler) updateDocument(c *gin.Context) {
	var in agreement.Patch
	if !httpx.BindJSON(c, &in) || !h.manageDocuments(c) {
		return
	}
	reply(c, http.StatusOK)(h.Documents.Update(c.Request.Context(), c.Param("did"), in))
}

func (h *Handler) publishDocument(c *gin.Context) {
	var in agreement.PublishInput
	if !httpx.BindJSON(c, &in) || !h.manageDocuments(c) {
		return
	}
	reply(c, http.StatusCreated)(h.Documents.Publish(c.Request.Context(), c.Param("did"), in))
}

func (h *Handler) documentVersions(c *gin.Context) {
	limit, before, ok := httpx.PageParams(c)
	if !ok {
		return
	}
	d, ok := h.loadDocument(c)
	if !ok {
		return
	}
	vs, err := h.Documents.Versions(c.Request.Context(), d.ID, before, limit+1)
	httpx.WritePage(c, vs, err, limit, func(v agreement.Version) string { return v.ID })
}

func (h *Handler) signatories(c *gin.Context) {
	limit, after, ok := httpx.PageParams(c)
	if !ok {
		return
	}
	state := c.DefaultQuery("state", "missing")
	if state != "missing" && state != "signed" {
		httpx.Fail(c, problem.BadRequest("invalid_state", "state must be missing or signed"))
		return
	}
	d, ok := h.loadDocument(c)
	if !ok {
		return
	}
	ss, err := h.Documents.Signatories(c.Request.Context(), d, state == "signed", after, limit+1)
	httpx.WritePage(c, ss, err, limit, func(s agreement.Signatory) string { return s.MemberID })
}

// signer returns the signed-in user: nobody signs for someone else, API keys included.
func signer(c *gin.Context) (string, bool) {
	uid := sessionUser(c)
	if uid == "" {
		httpx.Fail(c, problem.Forbidden("only signed-in users can sign documents"))
	}
	return uid, uid != ""
}

func (h *Handler) myDocuments(c *gin.Context) {
	limit, after, ok := httpx.PageParams(c)
	if !ok {
		return
	}
	if uid, ok := signer(c); ok {
		ds, err := h.Documents.ForMember(c.Request.Context(), uid, after, limit+1)
		httpx.WritePage(c, ds, err, limit, func(d agreement.MemberDocument) string { return d.ID })
	}
}

func (h *Handler) signDocument(c *gin.Context) {
	if uid, ok := signer(c); ok {
		reply(c, http.StatusOK)(h.Documents.Request(c.Request.Context(), uid, c.Param("did")))
	}
}

func (h *Handler) documentSession(c *gin.Context) {
	if uid, ok := signer(c); ok {
		c.Header("Cache-Control", "no-store")
		reply(c, http.StatusOK)(h.Documents.Session(c.Request.Context(), uid, c.Param("did")))
	}
}

func (h *Handler) refreshDocument(c *gin.Context) {
	if uid, ok := signer(c); ok {
		reply(c, http.StatusOK)(h.Documents.Refresh(c.Request.Context(), uid, c.Param("did")))
	}
}

// authorizeDocument answers the files service for the documents to sign and their signed copies;
// known is false for another owner. Anyone signed in reads a document; managers write it. A signed
// copy is read by its member and the managers, and written by the signatures service.
func (h *Handler) authorizeDocument(c *gin.Context, o arn.ARN, write bool) (known bool) {
	manage := func() {
		if h.manageDocuments(c) {
			c.Status(http.StatusNoContent)
		}
	}
	if memberID, ok := agreement.SignatureOwner(o); ok {
		switch {
		case write && isService(c, "signatures"), !write && isSelf(c, memberID):
			c.Status(http.StatusNoContent)
		case write:
			httpx.Fail(c, problem.Forbidden("permission denied"))
		default:
			manage()
		}
		return true
	}
	if len(o.Path) != 1 || o.Leaf().ID == arn.Wildcard || o.String() != agreement.ARN(o.Leaf().ID).String() {
		return false
	}
	if _, err := h.Documents.Get(c.Request.Context(), o.Leaf().ID); err != nil {
		httpx.Fail(c, err)
		return true
	}
	if !write && sessionUser(c) != "" {
		c.Status(http.StatusNoContent)
		return true
	}
	manage()
	return true
}
