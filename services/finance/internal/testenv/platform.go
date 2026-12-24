package testenv

import (
	"context"
	"strconv"
	"sync"

	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/finance/internal/afnor"
)

// Platform fakes an approved e-invoicing platform.
type Platform struct {
	mu    sync.Mutex
	Clock *testkit.Clock
	// Sent are the files submitted, in order.
	Sent []afnor.File
	// Err fails every call, SubmitErr the submissions; LoseAnswer accepts them but fails.
	Err, SubmitErr error
	LoseAnswer     bool
	// Directory lists the addresses that receive invoices.
	Directory map[string]bool

	flows []afnor.Flow
	files map[string][]byte
}

// Submit implements einvoice.Client.
func (p *Platform) Submit(_ context.Context, f afnor.File) (string, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.Err != nil || p.SubmitErr != nil {
		if p.Err != nil {
			return "", p.Err
		}
		return "", p.SubmitErr
	}
	p.Sent = append(p.Sent, f)
	id := p.add(afnor.Flow{TrackingID: f.TrackingID, Syntax: f.Syntax, Rule: f.Rule, Direction: afnor.DirectionOut}, afnor.AckPending, f.Data, nil)
	if p.LoseAnswer {
		return "", &afnor.Error{Status: 503}
	}
	return id, nil
}

func (p *Platform) add(f afnor.Flow, ack string, original, readable []byte) string {
	f.ID, f.UpdatedAt = "flow-"+strconv.Itoa(len(p.flows)+1), p.Clock.Now()
	f.Acknowledgement.Status = ack
	p.flows = append(p.flows, f)
	if p.files == nil {
		p.files = map[string][]byte{}
	}
	p.files[f.ID+afnor.DocOriginal], p.files[f.ID+afnor.DocReadable] = original, readable
	return f.ID
}

// Receive adds an incoming flow of type typ; readable may be nil.
func (p *Platform) Receive(typ, syntax string, original, readable []byte) string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.add(afnor.Flow{Type: typ, Syntax: syntax, Direction: afnor.DirectionIn}, afnor.AckOk, original, readable)
}

// Acknowledge records the outcome of the checks on the flows still pending.
func (p *Platform) Acknowledge(status string, details ...afnor.Detail) {
	p.mu.Lock()
	defer p.mu.Unlock()
	for i := range p.flows {
		if f := &p.flows[i]; f.Acknowledgement.Status == afnor.AckPending {
			f.Acknowledgement.Status, f.Acknowledgement.Details, f.UpdatedAt = status, details, p.Clock.Now()
		}
	}
}

// Search implements einvoice.Client, one flow a page.
func (p *Platform) Search(_ context.Context, where afnor.Where, cursor string) ([]afnor.Flow, string, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.Err != nil {
		return nil, "", p.Err
	}
	n, _ := strconv.Atoi(cursor)
	for i := n; i < len(p.flows); i++ {
		f := p.flows[i]
		if (where.TrackingID == "" || f.TrackingID == where.TrackingID) && (where.UpdatedAfter == nil || f.UpdatedAt.After(*where.UpdatedAfter)) {
			return []afnor.Flow{f}, strconv.Itoa(i + 1), nil
		}
	}
	return nil, "", nil
}

// Download implements einvoice.Client.
func (p *Platform) Download(_ context.Context, flowID, docType string) ([]byte, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.Err != nil {
		return nil, p.Err
	}
	if data := p.files[flowID+docType]; data != nil {
		return data, nil
	}
	return nil, afnor.ErrNotFound
}

// Listed implements einvoice.Client.
func (p *Platform) Listed(_ context.Context, address string) (bool, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.Directory[address], p.Err
}
