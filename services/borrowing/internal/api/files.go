package api

import (
	"context"
	"slices"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/attachment"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/sheet"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/store"
)

// signaturesService stores the signed copies.
const signaturesService = "signatures"

// signedPurposes are the purposes of the signed copies, which older sheets own directly.
var signedPurposes = map[string]bool{"signed_document": true, "signature_certificate": true}

// fileRequest is a question of the files service; File has no ID when uploading or listing.
type fileRequest struct {
	Owner  string `json:"owner" binding:"required,max=256"`
	Action string `json:"action" binding:"required,oneof=read write delete"`
	File   struct {
		ID         string `json:"id"`
		Purpose    string `json:"purpose"`
		UploadedBy string `json:"uploaded_by"`
	} `json:"file"`
}

// authorizeFiles answers the files service about the files of a sheet or of its signatures.
func (h *Handler) authorizeFiles(c *gin.Context) {
	var in fileRequest
	if !httpx.BindJSON(c, &in) {
		return
	}
	httpx.NoContent(c, h.fileAccess(c.Request.Context(), in))
}

func isService(ctx context.Context, name string) bool {
	p := principal.FromContext(ctx)
	return p.Kind == principal.KindService && p.ID == name
}

// archived reports whether in may read a signed copy of an erased borrower, kept as evidence only: it still
// names them. The signed copies of older sheets are owned by the sheet, like the photos: a request that does
// not name its file, such as a list, may show them.
func archived(sh sheet.Sheet, in fileRequest, signed bool) bool {
	if !sh.Borrower.Erased || sh.Signature == nil {
		return false
	}
	return signed || signedPurposes[in.File.Purpose] || slices.Contains([]string{"", sh.Signature.FileID, sh.Signature.CertificateFileID}, in.File.ID)
}

// fileAccess returns nil when the caller may do in. The signed copies of an erased borrower are read with
// borrowing.identity.read only. Signed copies are written by the signatures service
// and deleted by borrowing only, never by users. The member borrower and the creator add photos while the
// sheet accepts them; otherwise borrowing.sheet.update is required.
func (h *Handler) fileAccess(ctx context.Context, in fileRequest) error {
	owner, err := arn.Parse(in.Owner)
	if err != nil {
		return attachment.ErrUnknownOwner
	}
	id, signed, ok := sheet.OwnerOf(owner)
	if !ok {
		return attachment.ErrUnknownOwner
	}
	sh, err := h.Sheets.Load(ctx, id)
	switch {
	case err != nil:
		return err
	case sh.SiteID != owner.Site:
		return attachment.ErrUnknownOwner
	case in.Action == "read" && archived(sh, in, signed):
		return h.Authz.Check(ctx, PermIdentityRead, sh.ARN(), sh.Parents()...)
	case in.Action == "read":
		return h.authorizeSheet(ctx, sh, PermRead)
	case isService(ctx, store.Service), in.Action == "write" && isService(ctx, signaturesService):
		return nil
	case signed:
		return problem.Forbidden("signed documents cannot be changed")
	case in.Action == "delete":
		return deletePhoto(ctx, sh, in)
	case sh.AcceptsFiles():
		return h.authorizeSheet(ctx, sh, PermUpdate)
	}
	return h.Authz.Check(ctx, PermUpdate, sh.ARN(), sh.Parents()...)
}

// deletePhoto lets the uploader of a photo delete it while the sheet is a draft: it is evidence afterwards.
func deletePhoto(ctx context.Context, sh sheet.Sheet, in fileRequest) error {
	uid := principal.FromContext(ctx).SessionUserID()
	if uid == "" || in.File.UploadedBy != uid || sh.Status != sheet.StatusDraft || signedPurposes[in.File.Purpose] {
		return problem.Forbidden("only the uploader may delete a photo, while the sheet is a draft")
	}
	return nil
}
