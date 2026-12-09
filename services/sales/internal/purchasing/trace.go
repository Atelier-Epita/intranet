package purchasing

import (
	"github.com/Atelier-Epita/intranet/services/sales/internal/order"
	"github.com/Atelier-Epita/intranet/services/sales/internal/production"
)

// ItemRef is a production item of a traced line.
type ItemRef struct {
	ID         string `json:"id"`
	Code       string `json:"code"`
	Status     string `json:"status"`
	ReplacesID string `json:"replaces_id,omitempty"`
	Reason     string `json:"failure_reason,omitempty"`
}

// DocRef is a customer document of the order.
type DocRef struct {
	ID     string `json:"id"`
	Kind   string `json:"kind"`
	Number string `json:"number,omitempty"`
	Status string `json:"status"`
}

// LineTrace follows one sold line: its documents, its items (replacements included) and the
// purchases linked to the line or to one of its items.
type LineTrace struct {
	LineID      string    `json:"line_id"`
	Description string    `json:"description"`
	NetCents    int64     `json:"net_cents"`
	Items       []ItemRef `json:"items"`
	Failed      int       `json:"failed"`
	Purchases   []Link    `json:"purchases"`
}

// Trace is the chain sold line → production items → purchases of an order, with its documents.
type Trace struct {
	OrderID   string      `json:"order_id"`
	Documents []DocRef    `json:"documents"`
	Lines     []LineTrace `json:"lines"`
	// Unassigned are the purchases linked to the order as a whole.
	Unassigned []Link `json:"unassigned"`
}

// Margin is the profitability of an order: what was sold against what was bought.
type Margin struct {
	RevenueCents   int64 `json:"revenue_cents"`
	PurchasesCents int64 `json:"purchases_cents"`
	MarginCents    int64 `json:"margin_cents"`
	// MarginBP is the margin over the revenue, in basis points (0 without revenue).
	MarginBP int `json:"margin_bp"`
	Units    int `json:"units"`
	Failed   int `json:"failed_units"`
	// ReworkBP is the share of failed units among the units, in basis points.
	ReworkBP int `json:"rework_bp"`
	Links    int `json:"links"`
	// Pending counts the linked purchases not counted as costs (needs, rejected or cancelled).
	Pending int `json:"pending"`
}

// Build assembles the trace of o from its items and links.
func Build(o order.Order, items []production.Item, links []Link) Trace {
	t := Trace{OrderID: o.ID, Documents: []DocRef{}, Lines: []LineTrace{}, Unassigned: []Link{}}
	for _, d := range o.Live() {
		t.Documents = append(t.Documents, DocRef{ID: d.ID, Kind: d.Kind, Number: d.Number, Status: d.Status})
	}
	byLine := map[string]*LineTrace{}
	for _, l := range o.Lines {
		t.Lines = append(t.Lines, LineTrace{LineID: l.ID, Description: l.Description, NetCents: l.NetCents, Items: []ItemRef{}, Purchases: []Link{}})
	}
	for i := range t.Lines {
		byLine[t.Lines[i].LineID] = &t.Lines[i]
	}
	lineOfItem := map[string]string{}
	for _, it := range items {
		lt, ok := byLine[it.LineID]
		if !ok || it.Kind != production.KindUnit {
			continue
		}
		lineOfItem[it.ID] = it.LineID
		lt.Items = append(lt.Items, ItemRef{ID: it.ID, Code: it.Code, Status: it.Status, ReplacesID: it.ReplacesID, Reason: it.FailureReason})
		if it.Status == production.ItemFailed {
			lt.Failed++
		}
	}
	for _, l := range links {
		line := l.LineID
		if line == "" {
			line = lineOfItem[l.ItemID]
		}
		if lt, ok := byLine[line]; ok {
			lt.Purchases = append(lt.Purchases, l)
			continue
		}
		t.Unassigned = append(t.Unassigned, l)
	}
	return t
}

// Compute returns the margin of o from its items and links.
func Compute(o order.Order, items []production.Item, links []Link) Margin {
	m := Margin{RevenueCents: o.Totals.NetCents, Links: len(links)}
	for _, it := range items {
		if it.Kind != production.KindUnit || it.Status == production.ItemCancelled {
			continue
		}
		if it.ReplacesID == "" {
			m.Units++
		}
		if it.Status == production.ItemFailed {
			m.Failed++
		}
	}
	for _, l := range links {
		if l.Kind == KindPurchase && Counted(l.Status) {
			m.PurchasesCents += l.AmountCents
			continue
		}
		m.Pending++
	}
	m.MarginCents = m.RevenueCents - m.PurchasesCents
	if m.RevenueCents > 0 {
		m.MarginBP = int(m.MarginCents * 10000 / m.RevenueCents)
	}
	if m.Units > 0 {
		m.ReworkBP = m.Failed * 10000 / m.Units
	}
	return m
}
