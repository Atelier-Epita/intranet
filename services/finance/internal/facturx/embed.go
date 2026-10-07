package facturx

import (
	"bytes"
	"compress/zlib"
	"crypto/md5" //nolint:gosec // MD5 is mandated for embedded file checksums and the document ID
	"encoding/hex"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf16"
)

// ErrUnsupported is returned when the base PDF cannot be updated (unexpected structure).
var ErrUnsupported = errors.New("facturx: unsupported base PDF")

var (
	startxrefRe = regexp.MustCompile(`startxref\s+(\d+)\s+%%EOF\s*$`)
	sizeRe      = regexp.MustCompile(`/Size (\d+)`)
	rootRe      = regexp.MustCompile(`/Root (\d+) 0 R`)
	infoRe      = regexp.MustCompile(`/Info (\d+) 0 R`)
)

type update struct {
	base    []byte
	buf     bytes.Buffer
	offsets map[int]int
	next    int
}

func (u *update) object(n int, body string, stream []byte) {
	u.offsets[n] = len(u.base) + u.buf.Len()
	fmt.Fprintf(&u.buf, "%d 0 obj\n%s", n, body)
	if stream != nil {
		u.buf.WriteString("\nstream\n")
		u.buf.Write(stream)
		u.buf.WriteString("\nendstream")
	}
	u.buf.WriteString("\nendobj\n")
}

func (u *update) alloc() int {
	u.next++
	return u.next - 1
}

func pdfDate(t time.Time) string { return "D:" + t.UTC().Format("20060102150405") + "Z" }

// textString encodes s as a PDF text string (UTF-16BE with BOM when not plain ASCII).
func textString(s string) string {
	ascii := true
	for _, r := range s {
		ascii = ascii && r >= 0x20 && r < 0x7f
	}
	if ascii {
		return "(" + strings.NewReplacer(`\`, `\\`, "(", `\(`, ")", `\)`).Replace(s) + ")"
	}
	var b strings.Builder
	b.WriteString("<FEFF")
	for _, u := range utf16.Encode([]rune(s)) {
		fmt.Fprintf(&b, "%04X", u)
	}
	return b.String() + ">"
}

func match(re *regexp.Regexp, b []byte) (int, bool) {
	m := re.FindAllSubmatch(b, -1)
	if len(m) == 0 {
		return 0, false
	}
	n, err := strconv.Atoi(string(m[len(m)-1][1]))
	return n, err == nil
}

// Embed attaches the CII XML to base (a PDF produced by package pdf) as the Factur-X
// associated file, with XMP metadata and an sRGB output intent, through an incremental update
// (after rewriting the header as PDF 1.7 with the binary marker comment, see rebase).
func Embed(base, ciiXML []byte, meta Meta) ([]byte, error) {
	base, start, err := rebase(base)
	if err != nil {
		return nil, err
	}
	tail := base[start:]
	size, ok1 := match(sizeRe, tail)
	root, ok2 := match(rootRe, tail)
	info, ok3 := match(infoRe, tail)
	if !ok1 || !ok2 || !ok3 {
		return nil, ErrUnsupported
	}
	u := &update{base: base, offsets: map[int]int{}, next: size}
	if base[len(base)-1] != '\n' {
		u.buf.WriteByte('\n')
	}
	var z bytes.Buffer
	zw := zlib.NewWriter(&z)
	_, _ = zw.Write(ciiXML)
	_ = zw.Close()
	sum := md5.Sum(ciiXML) //nolint:gosec // checksum, not security
	date := pdfDate(meta.Date)

	file := u.alloc()
	u.object(file, fmt.Sprintf("<< /Type /EmbeddedFile /Subtype /text#2Fxml /Filter /FlateDecode /Length %d "+
		"/Params << /ModDate (%s) /Size %d /CheckSum <%s> >> >>", z.Len(), date, len(ciiXML), hex.EncodeToString(sum[:])), z.Bytes())
	spec := u.alloc()
	u.object(spec, fmt.Sprintf("<< /Type /Filespec /F (%s) /UF (%s) /Desc (Factur-X invoice) /AFRelationship /Data "+
		"/EF << /F %d 0 R /UF %d 0 R >> >>", FileName, FileName, file, file), nil)
	xmp := XMP(meta)
	metadata := u.alloc()
	u.object(metadata, fmt.Sprintf("<< /Type /Metadata /Subtype /XML /Length %d >>", len(xmp)), xmp)
	icc := SRGBProfile()
	profile := u.alloc()
	u.object(profile, fmt.Sprintf("<< /N 3 /Length %d >>", len(icc)), icc)
	intent := u.alloc()
	u.object(intent, fmt.Sprintf("<< /Type /OutputIntent /S /GTS_PDFA1 /OutputConditionIdentifier (sRGB IEC61966-2.1) "+
		"/Info (sRGB IEC61966-2.1) /DestOutputProfile %d 0 R >>", profile), nil)
	u.object(info, fmt.Sprintf("<< /Title %s /Author %s /Creator %s /Producer %s /CreationDate (%s) /ModDate (%s) >>",
		textString(meta.Title), textString(meta.Author), textString(meta.Producer), textString(meta.Producer), date, date), nil)
	u.object(root, fmt.Sprintf("<< /Type /Catalog /Version /1.7 /Pages 1 0 R /Lang (fr-FR) "+
		"/Names << /EmbeddedFiles << /Names [(%s) %d 0 R] >> >> /AF [%d 0 R] /Metadata %d 0 R /OutputIntents [%d 0 R] "+
		"/ViewerPreferences << /DisplayDocTitle true >> >>", FileName, spec, spec, metadata, intent), nil)

	xref := len(base) + u.buf.Len()
	u.buf.WriteString("xref\n")
	for _, n := range []int{info, root} {
		fmt.Fprintf(&u.buf, "%d 1\n%010d 00000 n \n", n, u.offsets[n])
	}
	fmt.Fprintf(&u.buf, "%d %d\n", size, u.next-size)
	for n := size; n < u.next; n++ {
		fmt.Fprintf(&u.buf, "%010d 00000 n \n", u.offsets[n])
	}
	id := md5.Sum(append(append([]byte{}, base...), ciiXML...)) //nolint:gosec // document ID, not security
	h := hex.EncodeToString(id[:])
	fmt.Fprintf(&u.buf, "trailer\n<< /Size %d /Root %d 0 R /Info %d 0 R /Prev %d /ID [<%s> <%s>] >>\nstartxref\n%d\n%%%%EOF\n",
		u.next, root, info, start, h, h, xref)
	return append(append([]byte{}, base...), u.buf.Bytes()...), nil
}
