package facturx

import (
	"bytes"
	"encoding/binary"
	"math"
)

// sRGB primaries and white point (D50, Bradford adapted) of the generated profile.
var (
	d50   = [3]float64{0.9642, 1.0, 0.8249}
	red   = [3]float64{0.4361, 0.2225, 0.0139}
	green = [3]float64{0.3851, 0.7169, 0.0971}
	blue  = [3]float64{0.1431, 0.0606, 0.7141}
)

func s15f16(v float64) uint32 { return uint32(int32(math.Round(v * 65536))) } //nolint:gosec // two's complement encoding

func xyzTag(v [3]float64) []byte {
	b := make([]byte, 20)
	copy(b, "XYZ ")
	for i, c := range v {
		binary.BigEndian.PutUint32(b[8+4*i:], s15f16(c))
	}
	return b
}

func textTag(s string) []byte { return append(append([]byte("text\x00\x00\x00\x00"), s...), 0) }

func descTag(s string) []byte {
	b := []byte("desc\x00\x00\x00\x00")
	b = binary.BigEndian.AppendUint32(b, uint32(len(s)+1)) //nolint:gosec // short constant strings
	b = append(append(b, s...), 0)
	b = append(b, make([]byte, 4+4+2+1+67)...) // empty Unicode and ScriptCode descriptions
	return b
}

// gammaTag is a single-gamma curve (2.2, an approximation of the sRGB transfer function).
func gammaTag() []byte {
	b := []byte("curv\x00\x00\x00\x00")
	b = binary.BigEndian.AppendUint32(b, 1)
	return binary.BigEndian.AppendUint16(b, 0x0233) // u8Fixed8 2.2
}

// SRGBProfile returns a minimal ICC v2 RGB display profile used as PDF/A output intent.
func SRGBProfile() []byte {
	type tag struct {
		sig  string
		data []byte
	}
	trc := gammaTag()
	tags := []tag{
		{"desc", descTag("sRGB IEC61966-2.1 (approximation)")}, {"cprt", textTag("No copyright, use freely")},
		{"wtpt", xyzTag(d50)}, {"rXYZ", xyzTag(red)}, {"gXYZ", xyzTag(green)}, {"bXYZ", xyzTag(blue)},
		{"rTRC", trc}, {"gTRC", trc}, {"bTRC", trc},
	}
	offset := 128 + 4 + 12*len(tags)
	var table, data bytes.Buffer
	_ = binary.Write(&table, binary.BigEndian, uint32(len(tags))) //nolint:gosec // nine tags
	shared := map[*byte]int{}
	for _, t := range tags {
		at, ok := shared[&t.data[0]]
		if !ok {
			at = offset + data.Len()
			shared[&t.data[0]] = at
			data.Write(t.data)
			for data.Len()%4 != 0 {
				data.WriteByte(0)
			}
		}
		table.WriteString(t.sig)
		_ = binary.Write(&table, binary.BigEndian, [2]uint32{uint32(at), uint32(len(t.data))}) //nolint:gosec // profile is a few hundred bytes
	}
	size := offset + data.Len()
	h := make([]byte, 128)
	binary.BigEndian.PutUint32(h[0:], uint32(size)) //nolint:gosec // a few hundred bytes
	binary.BigEndian.PutUint32(h[8:], 0x02100000)   // version 2.1
	copy(h[12:], "mntrRGB XYZ ")
	binary.BigEndian.PutUint16(h[24:], 2026) // creation date (fixed)
	binary.BigEndian.PutUint16(h[26:], 1)
	binary.BigEndian.PutUint16(h[28:], 1)
	copy(h[36:], "acsp")
	for i, c := range d50 {
		binary.BigEndian.PutUint32(h[68+4*i:], s15f16(c))
	}
	h = append(h, table.Bytes()...)
	return append(h, data.Bytes()...)
}
