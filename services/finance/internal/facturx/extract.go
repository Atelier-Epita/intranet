package facturx

import (
	"bytes"
	"compress/zlib"
	"errors"
	"io"
)

// ErrNoXML is returned for a PDF without a readable CII attachment.
var ErrNoXML = errors.New("facturx: no invoice data in the PDF")

const (
	// maxXML bounds the invoice data read from a PDF.
	maxXML = 10 << 20
	// peek is where the root element of the data must start.
	peek = 4 << 10
)

// Extract returns the CII XML attached to a Factur-X PDF. The streams are read directly, so it does
// not depend on how the producer wrote its cross-reference table; encrypted files are not supported.
func Extract(pdf []byte) ([]byte, error) {
	for rest := pdf; ; {
		i := bytes.Index(rest, []byte("stream"))
		if i < 0 {
			return nil, ErrNoXML
		}
		closing := i >= 3 && string(rest[i-3:i]) == "end"
		rest = rest[i+len("stream"):]
		if closing {
			continue
		}
		body := bytes.TrimPrefix(bytes.TrimPrefix(rest, []byte("\r")), []byte("\n"))
		if x := invoiceData(body); x != nil {
			return x, nil
		}
	}
}

// invoiceData returns the content of the stream starting at body when it is a CII invoice, nil otherwise.
func invoiceData(body []byte) []byte {
	var r io.Reader
	if zr, err := zlib.NewReader(bytes.NewReader(body)); err == nil {
		r = zr
	} else {
		end := bytes.Index(body, []byte("endstream"))
		if end < 0 {
			return nil
		}
		r = bytes.NewReader(body[:end])
	}
	head := make([]byte, peek)
	n, _ := io.ReadFull(r, head)
	if !bytes.Contains(head[:n], []byte("CrossIndustryInvoice")) {
		return nil
	}
	tail, err := io.ReadAll(io.LimitReader(r, maxXML))
	if err != nil || len(tail) == maxXML {
		return nil
	}
	return bytes.TrimSpace(append(head[:n], tail...))
}
