package purchase

import (
	"context"
	"slices"
	"strconv"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/finance/internal/valid"
)

// ReceiveLine is a quantity received on a purchase line (milli-units).
type ReceiveLine struct {
	LineID        string `bson:"line_id" json:"line_id"`
	QuantityMilli int64  `bson:"quantity_milli" json:"quantity_milli"`
}

// ReceiveInput is the optional body of a receipt; no lines means everything remaining.
type ReceiveInput struct {
	Lines []ReceiveLine `json:"lines" binding:"max=200"`
}

// Receipt is one delivery recorded on a purchase.
type Receipt struct {
	Seq        int           `bson:"seq" json:"seq"`
	ReceivedBy string        `bson:"received_by" json:"received_by"`
	ReceivedAt time.Time     `bson:"received_at" json:"received_at"`
	Lines      []ReceiveLine `bson:"lines" json:"lines"`
}

// Receivable reports whether p awaits (more) deliveries.
func (p Purchase) Receivable() bool {
	switch p.Status {
	case StatusApproved, StatusOrdered, StatusPartiallyReceived:
		return true
	}
	return false
}

// remaining returns the quantity of l still to receive.
func remaining(l Line) int64 { return l.Quantity - l.ReceivedMilli }

// receipt validates in against p and returns the received quantities (all remaining when empty).
func (p Purchase) receipt(in ReceiveInput) ([]ReceiveLine, error) {
	if len(in.Lines) == 0 {
		out := []ReceiveLine{}
		for _, l := range p.Lines {
			if r := remaining(l); r > 0 {
				out = append(out, ReceiveLine{LineID: l.ID, QuantityMilli: r})
			}
		}
		return out, nil
	}
	f := valid.Fields{}
	seen := map[string]bool{}
	out := []ReceiveLine{}
	for i, rl := range in.Lines {
		key := "lines[" + strconv.Itoa(i) + "]"
		idx := p.lineIndex(rl.LineID)
		switch {
		case idx < 0 || seen[rl.LineID]:
			f[key+".line_id"] = "invalid"
		case rl.QuantityMilli < 0 || rl.QuantityMilli > remaining(p.Lines[idx]):
			f[key+".quantity_milli"] = "range"
		case rl.QuantityMilli > 0:
			out = append(out, rl)
		}
		seen[rl.LineID] = true
	}
	return out, f.Err()
}

func (p Purchase) lineIndex(id string) int {
	return slices.IndexFunc(p.Lines, func(l Line) bool { return l.ID == id })
}

// Receive records a (partial) delivery: the status becomes partially_received until every line
// is fully received, then received. The finance.purchase.received event carries only the quantities
// of this receipt and its sequence (inventory idempotency per line and receipt).
func (s *Service) Receive(ctx context.Context, p Purchase, in ReceiveInput) (Purchase, error) {
	if !p.Receivable() {
		return p, problem.Conflict("invalid_transition", "the purchase cannot move from "+p.Status+" to "+StatusReceived)
	}
	lines, err := p.receipt(in)
	if err != nil {
		return p, err
	}
	if len(lines) == 0 {
		return p, problem.Validation(map[string]string{"lines": "required"})
	}
	now := s.Clock.Now()
	for _, rl := range lines {
		p.Lines[p.lineIndex(rl.LineID)].ReceivedMilli += rl.QuantityMilli
	}
	rc := Receipt{Seq: len(p.Receipts) + 1, ReceivedBy: principal.FromContext(ctx).ID, ReceivedAt: now, Lines: lines}
	p.Receipts = append(p.Receipts, rc)
	p.Status = StatusReceived
	for _, l := range p.Lines {
		if remaining(l) > 0 {
			p.Status = StatusPartiallyReceived
		}
	}
	if p.Status == StatusReceived {
		p.ReceivedAt = &now
	}
	p.Version++
	return p, s.save(ctx, &p, EventReceived, "receive")
}

// Received returns the received event payload of the last receipt: lines with an item, net unit
// cost (discount included) rounded to the cent.
func (p Purchase) Received() ReceivedData {
	d := ReceivedData{PurchaseID: p.ID, SiteID: p.SiteID, ProjectID: p.ProjectID, Lines: []ReceivedLine{}}
	if len(p.Receipts) == 0 {
		return d
	}
	rc := p.Receipts[len(p.Receipts)-1]
	d.ReceiptSeq = rc.Seq
	for _, rl := range rc.Lines {
		l := p.Lines[p.lineIndex(rl.LineID)]
		if l.ItemID == "" {
			continue
		}
		unit := (l.NetCents*1000 + l.Quantity/2) / l.Quantity
		d.Lines = append(d.Lines, ReceivedLine{LineID: l.ID, ItemID: l.ItemID, Quantity: float64(rl.QuantityMilli) / 1000,
			QuantityMilli: rl.QuantityMilli, UnitCostCents: unit})
	}
	return d
}
