package signing

import (
	"context"
	"encoding/base64"
	"errors"

	"github.com/skip2/go-qrcode"

	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/pkg/svcclient"
)

// ErrClosed is the answer when nothing is left to sign in an envelope.
var ErrClosed = problem.Conflict("signature_closed", "the signature request is closed; refresh the document")

// Session is what a signer needs to sign: Token is a bearer secret of the signer. QR is a PNG data
// URL of SigningURL, scanned to sign on a phone.
type Session struct {
	Token      string `json:"token"`
	SigningURL string `json:"signing_url"`
	QR         string `json:"qr"`
}

// Session returns the signing session of the signer at index in a pending envelope.
func (e Envelope) Session(index int) (Session, error) {
	if e.Status != StatusPending || index < 0 || index >= len(e.Signers) || e.Signers[index].Token == "" {
		return Session{}, ErrClosed
	}
	sg := e.Signers[index]
	png, err := qrcode.Encode(sg.SigningURL, qrcode.Medium, 512)
	if err != nil {
		return Session{}, problem.Internal(err)
	}
	return Session{Token: sg.Token, SigningURL: sg.SigningURL,
		QR: "data:image/png;base64," + base64.StdEncoding.EncodeToString(png)}, nil
}

// Drop cancels an envelope its owner no longer needs. Envelopes already closed or gone are fine.
func (c *Client) Drop(ctx context.Context, id string) error {
	_, err := c.Cancel(context.WithoutCancel(ctx), id)
	if err == nil || errors.Is(err, svcclient.ErrNotFound) || problem.From(err).Code == "envelope_closed" {
		return nil
	}
	return err
}

// Refresh reads the state of an envelope of owner from Documenso; a missing one is cancelled.
func (c *Client) Refresh(ctx context.Context, id, owner string) (Envelope, error) {
	env, err := c.Sync(ctx, id)
	if errors.Is(err, svcclient.ErrNotFound) {
		return Envelope{ID: id, Owner: owner, Status: StatusCancelled}, nil
	}
	return env, err
}
