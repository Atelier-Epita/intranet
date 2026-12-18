// Package pdfx holds the fonts shared by the PDF documents of the services: DejaVu Sans regular and
// bold (Bitstream Vera license, see fonts/LICENSE), embedded so that rendering needs no file system.
package pdfx

import _ "embed"

// Family is the font family name to register the fonts under.
const Family = "DejaVu"

var (
	// Regular is DejaVu Sans.
	//go:embed fonts/DejaVuSans.ttf
	Regular []byte
	// Bold is DejaVu Sans Bold.
	//go:embed fonts/DejaVuSans-Bold.ttf
	Bold []byte
)
