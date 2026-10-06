package sheet

import (
	"context"
	"errors"
	"regexp"
	"slices"
	"strings"

	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/clients"
)

// MaxDetectImages bounds the photos of one detection.
const MaxDetectImages = 10

// Suggestion is an item found in a photo; the user always confirms or edits suggestions.
type Suggestion struct {
	Code       string `json:"code"`
	ImageIndex int    `json:"image_index"`
	ItemID     string `json:"item_id"`
	Name       string `json:"name"`
	ShortCode  string `json:"short_code"`
	Status     string `json:"status"`
	Available  bool   `json:"available"`
	OnSheet    bool   `json:"on_sheet"`
	Returned   bool   `json:"returned"`
}

// Detection is the result of a QR detection.
type Detection struct {
	Codes       []clients.Code `json:"codes"`
	Suggestions []Suggestion   `json:"suggestions"`
	Unresolved  []string       `json:"unresolved"`
}

var codeRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]{0,63}$`)

// ShortCode extracts the inventory short code from QR content ("https://host/q/A-XYZ" or "A-XYZ").
func ShortCode(text string) (string, bool) {
	t := strings.TrimSpace(text)
	if i := strings.LastIndex(t, "/q/"); i >= 0 {
		t = t[i+3:]
		if j := strings.IndexAny(t, "?#/"); j >= 0 {
			t = t[:j]
		}
	}
	return t, codeRe.MatchString(t)
}

// Images downloads sheet photos (files of the sheet) for detection.
func (s *Service) Images(ctx context.Context, sh Sheet, fileIDs []string) ([]clients.Image, error) {
	if len(fileIDs) == 0 || len(fileIDs) > MaxDetectImages || !validIDs(fileIDs, MaxDetectImages) {
		return nil, validation(map[string]string{"file_ids": "files"})
	}
	if err := s.checkFiles(ctx, sh, "file_ids", fileIDs); err != nil {
		return nil, err
	}
	out := make([]clients.Image, 0, len(fileIDs))
	for _, id := range fileIDs {
		data, err := s.Files.Download(ctx, id, s.MaxPhotoBytes)
		if err != nil {
			return nil, err
		}
		out = append(out, clients.Image{Name: id, Data: data})
	}
	return out, nil
}

// Detect finds QR codes in images and resolves them to inventory items.
func (s *Service) Detect(ctx context.Context, sh Sheet, imgs []clients.Image) (Detection, error) {
	codes, err := s.Vision.DetectQR(ctx, imgs)
	if err != nil {
		return Detection{}, err
	}
	d := Detection{Codes: codes, Suggestions: []Suggestion{}, Unresolved: []string{}}
	if d.Codes == nil {
		d.Codes = []clients.Code{}
	}
	seen := map[string]bool{}
	for _, c := range codes {
		code, ok := ShortCode(c.Text)
		if !ok || seen[code] {
			if !ok {
				d.Unresolved = append(d.Unresolved, c.Text)
			}
			continue
		}
		seen[code] = true
		it, err := s.Inventory.Resolve(ctx, code)
		if errors.Is(err, clients.ErrNotFound) || errors.Is(err, clients.ErrForbidden) {
			d.Unresolved = append(d.Unresolved, code)
			continue
		}
		if err != nil {
			return Detection{}, err
		}
		d.Suggestions = append(d.Suggestions, s.suggest(sh, c, code, it))
	}
	return d, nil
}

func (s *Service) suggest(sh Sheet, c clients.Code, code string, it clients.Item) Suggestion {
	sg := Suggestion{Code: code, ImageIndex: c.ImageIndex, ItemID: it.ID, Name: it.Name, ShortCode: it.ShortCode,
		Status: it.Status, OnSheet: slices.Contains(sh.ItemIDs, it.ID)}
	sg.Available = it.Status == clients.StatusAvailable && it.SiteID == sh.SiteID
	sg.Returned = sg.OnSheet && !slices.Contains(sh.OpenItemIDs(), it.ID)
	return sg
}

// CheckDetectable reports whether detection makes sense for the sheet status.
func CheckDetectable(sh Sheet) error {
	if sh.Status == StatusDraft || sh.Active() {
		return nil
	}
	return problem.Conflict("sheet_not_detectable", "items are detected on drafts (checkout) or checked out sheets (return)")
}
