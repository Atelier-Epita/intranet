package layout

import (
	"cmp"
	"slices"
	"strconv"
	"strings"

	"github.com/Atelier-Epita/intranet/services/finance/internal/money"
)

// maxNumbers bounds the line numbers of a caption.
const maxNumbers = 20

// Figure is a picture of the document, printed once whatever the number of lines using it.
type Figure struct {
	// Key identifies the content: the SHA-256 of the file, or its ID.
	Key  string
	File money.File
	// Numbers are the numbers of the rows using it.
	Numbers []string
}

// Lines names the rows using the picture: "ligne 1", "lignes 1 à 3, 5".
func (f Figure) Lines() string { return lineNumbers(f.Numbers) }

// Picture is a figure ready to print: a JPEG without transparency.
type Picture struct {
	JPEG          []byte
	Width, Height int
}

func (b *builder) figure(f money.File, number string) {
	if !strings.HasPrefix(f.ContentType, "image/") {
		return
	}
	key := cmp.Or(f.SHA256, f.ID)
	i, ok := b.figures[key]
	if !ok {
		i = len(b.out.Figures)
		b.figures[key] = i
		f.Name = oneLine(f.Name)
		b.out.Figures = append(b.out.Figures, Figure{Key: key, File: f})
	}
	if fig := &b.out.Figures[i]; !slices.Contains(fig.Numbers, number) {
		fig.Numbers = append(fig.Numbers, number)
	}
}

func lineNumbers(numbers []string) string {
	if len(numbers) == 1 {
		return "ligne " + numbers[0]
	}
	parts := ranges(numbers)
	more := ""
	if len(parts) > maxNumbers+1 {
		more = " et " + strconv.Itoa(len(parts)-maxNumbers) + " autres"
		parts = parts[:maxNumbers]
	}
	return "lignes " + strings.Join(parts, ", ") + more
}

// ranges shortens three consecutive root numbers or more ("1 à 30").
func ranges(numbers []string) []string {
	var out []string
	for i := 0; i < len(numbers); {
		j := i
		if first, err := strconv.Atoi(numbers[i]); err == nil {
			for j+1 < len(numbers) && numbers[j+1] == strconv.Itoa(first+j+1-i) {
				j++
			}
		}
		if j-i < 2 {
			out = append(out, numbers[i])
			i++
			continue
		}
		out = append(out, numbers[i]+" à "+numbers[j])
		i = j + 1
	}
	return out
}
