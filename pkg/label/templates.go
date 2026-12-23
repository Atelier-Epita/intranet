package label

import "errors"

// DefaultTemplate preserves the original 62 × 29 mm tape size.
const DefaultTemplate = "medium"

// ChecklistTemplate is the sticker listing the options of a product and their state.
const ChecklistTemplate = "checklist"

// ErrTemplate is returned for an unknown sticker format.
var ErrTemplate = errors.New("label: unknown template")

// ErrQRTooDense means a larger label is needed for the configured QR URL.
var ErrQRTooDense = errors.New("label: QR modules are too small for this template")

// Template describes the physical print size; SVG units are tenths of a millimetre.
type Template struct {
	ID       string `json:"id"`
	WidthMM  int    `json:"width_mm"`
	HeightMM int    `json:"height_mm"`
	Logo     bool   `json:"logo"`
	qrX      int
	qrY      int
	qrSize   int
}

var templates = []Template{
	{ID: "mini", WidthMM: 20, HeightMM: 20, qrX: 20, qrY: 5, qrSize: 160},
	{ID: "small", WidthMM: 40, HeightMM: 20, Logo: true, qrX: 10, qrY: 10, qrSize: 180},
	{ID: "medium", WidthMM: 62, HeightMM: 29, Logo: true, qrX: 15, qrY: 15, qrSize: 260},
	{ID: "large", WidthMM: 90, HeightMM: 50, Logo: true, qrX: 20, qrY: 20, qrSize: 400},
}

// checklistTemplate lists the options of a product: it only makes sense with a Content.Checklist.
var checklistTemplate = Template{ID: ChecklistTemplate, WidthMM: 62, HeightMM: 100, qrX: 15, qrY: 15, qrSize: 230}

// Templates returns the formats suiting any item in ascending physical size, thus not ChecklistTemplate.
func Templates() []Template { return append([]Template(nil), templates...) }

// Resolve returns the selected template, defaulting to medium when omitted.
func Resolve(id string) (Template, error) {
	if id == "" {
		id = DefaultTemplate
	}
	if id == ChecklistTemplate {
		return checklistTemplate, nil
	}
	for _, t := range templates {
		if t.ID == id {
			return t, nil
		}
	}
	return Template{}, ErrTemplate
}
