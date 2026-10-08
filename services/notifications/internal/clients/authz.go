package clients

import (
	"context"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/authzclient"
)

// SubjectLookup resolves permission holders (authzclient.Client).
type SubjectLookup interface {
	Subjects(ctx context.Context, permission string, target arn.ARN, parents ...arn.ARN) (authzclient.Holders, error)
}

// Holders resolves "holders of permission P on resource R" with the service identity.
type Holders struct {
	Authz  SubjectLookup
	Signer Signer
}

// Of returns the users explicitly holding permission on target. Holders through the default user
// role (every user) are not enumerated.
func (h *Holders) Of(ctx context.Context, permission string, target arn.ARN, parents ...arn.ARN) ([]string, error) {
	ctx, err := ServiceContext(ctx, h.Signer)
	if err != nil {
		return nil, err
	}
	res, err := h.Authz.Subjects(ctx, permission, target, parents...)
	if err != nil {
		return nil, err
	}
	return res.UserIDs, nil
}
