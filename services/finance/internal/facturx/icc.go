package facturx

import (
	"bytes"
	_ "embed"
)

// srgb is the sRGB IEC 61966-2.1 ICC v2 profile of ArgyllCMS (1024-point curves), released into the
// public domain by its author Graeme W. Gill (see its copyright tag).
//
//go:embed icc/sRGB.icc
var srgb []byte

// SRGBProfile returns the ICC profile embedded as the PDF/A output intent.
func SRGBProfile() []byte { return bytes.Clone(srgb) }
