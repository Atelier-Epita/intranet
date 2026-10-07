package wise

import (
	"context"
	"encoding/base64"
	"errors"
	"net/http"

	"github.com/Atelier-Epita/intranet/services/bank-sync/internal/provider"
)

// SCA headers (https://docs.wise.com/api-docs/features/strong-customer-authentication-2fa).
const (
	headerApproval       = "X-2fa-Approval"
	headerApprovalResult = "X-2fa-Approval-Result"
	headerSignature      = "X-Signature"
)

// ErrSCA means Wise requires strong customer authentication and no signing key is configured.
var ErrSCA = errors.New("wise: strong customer authentication required (set WISE_SCA_PRIVATE_KEY)")

// approve answers an SCA challenge carried by a 403 answer: it signs the one-time token and replays
// the request once. Other 403 answers are returned unchanged.
func (w *Wise) approve(ctx context.Context, req provider.Request, cause error, out any) error {
	se, ok := errors.AsType[*provider.StatusError](cause)
	if !ok || se.Header.Get(headerApprovalResult) != "REJECTED" || se.Header.Get(headerApproval) == "" {
		return cause
	}
	if w.SCAKey == nil {
		return errors.Join(ErrSCA, cause)
	}
	ott := se.Header.Get(headerApproval)
	sig, err := provider.SignRS256(w.SCAKey, []byte(ott))
	if err != nil {
		return err
	}
	h := req.Header.Clone()
	if h == nil {
		h = http.Header{}
	}
	h.Set(headerApproval, ott)
	h.Set(headerSignature, base64.StdEncoding.EncodeToString(sig))
	req.Header = h
	return w.Client.Do(ctx, req, out)
}
