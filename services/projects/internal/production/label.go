package production

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/docstore"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/label"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/projects/internal/project"
	"github.com/Atelier-Epita/intranet/services/projects/internal/store"
)

const (
	// maxPrintedItems bounds the items printed at once.
	maxPrintedItems = 200
	// maxCheckText bounds a personalised text on a checklist.
	maxCheckText = 40
)

// EventPrint is published for each label to print, on the topic read by the devices service.
const EventPrint = "projects.label.print_requested"

// QRURL returns the URL encoded in the QR code of a label (the intranet resolves the code).
func (s *Service) QRURL(code string) string {
	return strings.TrimRight(s.PublicURL, "/") + "/q/" + code
}

// template returns the label format of v: the asked one, else the checklist for a unit with options.
func template(asked string, v View) (label.Template, error) {
	if asked == "" && v.Kind == KindUnit && slices.ContainsFunc(v.Options, func(o View) bool { return o.Status != ItemCancelled }) {
		asked = label.ChecklistTemplate
	}
	t, err := label.Resolve(cmp.Or(asked, label.DefaultTemplate))
	return t, labelError(err)
}

// labelContent builds what the sticker shows: the code, the name with its rank in the line, the
// order, the attribute values and the options with their state.
func (s *Service) labelContent(v View, orderNumber, template string) label.Content {
	return label.Content{Template: template, Code: v.Code, Name: ranked(v.Item), Site: v.SiteID, URL: s.QRURL(v.Code),
		Category: orderNumber, Model: strings.Join(v.values(), " · "), Checklist: checklist(v)}
}

func ranked(it Item) string {
	if it.Kind != KindGroup && it.Count > 1 {
		return fmt.Sprintf("%s %d/%d", it.Name, it.Index, it.Count)
	}
	return it.Name
}

// checklist lists the options of an item in depth, or the units of a group. Replaced and cancelled
// options are left out.
func checklist(v View) []label.Check {
	var out []label.Check
	for _, k := range v.Children {
		if k.Live() {
			out = append(out, label.Check{Text: ranked(k.Item), State: checkState(k.Overall)})
		}
	}
	var walk func(options []View, level int)
	walk = func(options []View, level int) {
		for _, o := range options {
			if o.Slot == "" {
				continue
			}
			out = append(out, label.Check{Text: checkText(o.Item), State: checkState(o.Status), Level: level})
			walk(o.Options, level+1)
		}
	}
	walk(v.Options, 0)
	return out
}

func checkText(it Item) string {
	var texts []string
	for _, p := range it.Personalization {
		if t := strings.Join(strings.Fields(p.Text), " "); t != "" {
			texts = append(texts, t)
		}
	}
	if len(texts) == 0 {
		return ranked(it)
	}
	return ranked(it) + " : " + shorten(strings.Join(texts, " / "), maxCheckText)
}

func checkState(status string) string {
	switch status {
	case ItemWaiting:
		return label.StateWaiting
	case ItemDone:
		return label.StateDone
	case ItemFailed:
		return label.StateFailed
	}
	return label.StateTodo
}

// Label renders the sticker of an item as SVG, with the current state of its options.
func (s *Service) Label(ctx context.Context, p project.Project, it Item, asked string) ([]byte, error) {
	v, err := s.Detail(ctx, it)
	if err != nil {
		return nil, err
	}
	t, err := template(asked, v)
	if err != nil {
		return nil, err
	}
	st, err := s.state(ctx, p)
	if err != nil {
		return nil, err
	}
	svg, err := label.SVG(s.labelContent(v, st.Order.Number, t.ID))
	return svg, labelError(err)
}

func labelError(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, label.ErrTemplate):
		return problem.Validation(map[string]string{"template": "oneof"})
	case errors.Is(err, label.ErrQRTooDense):
		return problem.Validation(map[string]string{"template": "qr_too_dense"}).WithCode("label_too_small")
	}
	return problem.Internal(err)
}

// PrintData is the payload of projects.label.print_requested (same shape as the inventory labels,
// consumed by the devices service).
type PrintData struct {
	Template  string `json:"template"`
	ItemID    string `json:"item_id"`
	SiteID    string `json:"site_id"`
	ShortCode string `json:"short_code"`
	QRURL     string `json:"qr_url"`
	Copies    int    `json:"copies"`
	PrinterID string `json:"printer_id,omitempty"`
}

// PrintInput requests labels for items of a project; without ItemIDs, the labelled items are the live
// units that are in no group and the groups (one code per batch).
type PrintInput struct {
	ItemIDs   []string `json:"item_ids" binding:"max=200"`
	Template  string   `json:"template" binding:"max=16"`
	Copies    int      `json:"copies" binding:"min=0,max=50"`
	PrinterID string   `json:"printer_id" binding:"max=26"`
}

func (in PrintInput) validate() error {
	if _, err := label.Resolve(cmp.Or(in.Template, label.DefaultTemplate)); err != nil {
		return labelError(err)
	}
	f := map[string]string{}
	if slices.ContainsFunc(in.ItemIDs, func(id string) bool { return !ids.Valid(id) }) {
		f["item_ids"] = "invalid"
	}
	if in.PrinterID != "" && !ids.Valid(in.PrinterID) {
		f["printer_id"] = "invalid"
	}
	return problem.Invalid(f)
}

// Print queues the label print jobs of items of p and returns how many were requested.
func (s *Service) Print(ctx context.Context, p project.Project, in PrintInput) (int, error) {
	if err := in.validate(); err != nil {
		return 0, err
	}
	filter := store.By("project_id", p.ID)
	if len(in.ItemIDs) > 0 {
		filter = append(filter, bson.E{Key: "_id", Value: store.In(in.ItemIDs)},
			bson.E{Key: "status", Value: store.By("$ne", ItemCancelled)})
	} else {
		filter = append(filter, store.Unset("parent_id"), store.Unset("host_id"),
			bson.E{Key: "status", Value: store.By("$nin", bson.A{ItemCancelled, ItemFailed})})
	}
	items, err := store.Find[Item](ctx, s.Store.Items, filter, byID().SetLimit(maxPrintedItems+1))
	if err != nil {
		return 0, err
	}
	switch {
	case len(items) == 0 || len(in.ItemIDs) > 0 && len(items) != len(in.ItemIDs):
		return 0, itemNotFound()
	case len(items) > maxPrintedItems:
		return 0, problem.Validation(map[string]string{"item_ids": "max"})
	}
	views, err := s.views(ctx, items)
	if err != nil {
		return 0, err
	}
	var eff docstore.Effects
	for _, v := range views {
		t, err := template(in.Template, v)
		if err != nil {
			return 0, err
		}
		eff.Add(s.Store.Effect(ctx, docstore.Event{Type: EventPrint, Subject: v.ID, Site: v.SiteID,
			Data: PrintData{Template: t.ID, ItemID: v.ID, SiteID: v.SiteID, ShortCode: v.Code, QRURL: s.QRURL(v.Code),
				Copies: max(in.Copies, 1), PrinterID: in.PrinterID}}, "projects.item.print_label", v.ARN().String()))
	}
	return len(views), s.Store.Write(ctx, ItemType, func(context.Context) (docstore.Effects, error) { return eff, nil })
}
