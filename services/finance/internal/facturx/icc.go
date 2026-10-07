package facturx

import (
	"bytes"
	_ "embed"
)

// srgb is the compact sRGB IEC 61966-2.1 ICC v2 profile "sRGB-v2-magic" (true sRGB primaries,
// 182-point TRC) from github.com/saucecontrol/Compact-ICC-Profiles, released under CC0 1.0
// (see icc/LICENSE).
//
//go:embed icc/sRGB-v2-magic.icc
var srgb []byte

// SRGBProfile returns the ICC profile embedded as the PDF/A output intent.
func SRGBProfile() []byte { return bytes.Clone(srgb) }
