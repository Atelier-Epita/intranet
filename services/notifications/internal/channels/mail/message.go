package mail

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	htmltpl "html/template"
	"mime"
	"mime/quotedprintable"
	"net/textproto"
	"strings"
	texttpl "text/template"
	"time"
)

// Content is what a notification e-mail shows.
type Content struct {
	Locale string
	Title  string
	Body   string
	// Link and Settings are absolute URLs (Link may be empty).
	Link     string
	Settings string
}

var labels = map[string]struct{ Open, Footer, Manage string }{
	"fr": {"Ouvrir dans l'intranet", "Vous recevez ce message selon vos préférences de notification.", "Gérer mes notifications"},
	"en": {"Open in the intranet", "You receive this message according to your notification preferences.", "Manage my notifications"},
}

var htmlTpl = htmltpl.Must(htmltpl.New("html").Parse(`<!doctype html>
<html lang="{{.Locale}}"><head><meta charset="utf-8"><title>{{.Title}}</title></head>
<body style="margin:0;padding:24px;background:#f5f5f4;font-family:Arial,Helvetica,sans-serif;color:#1c1917">
<div style="max-width:560px;margin:0 auto;background:#ffffff;border-radius:8px;padding:24px">
<h1 style="font-size:20px;margin:0 0 16px">{{.Title}}</h1>
<p style="font-size:15px;line-height:1.5;white-space:pre-line;margin:0 0 16px">{{.Body}}</p>
{{if .Link}}<p style="margin:0 0 16px"><a href="{{.Link}}" style="display:inline-block;background:#1c1917;color:#ffffff;text-decoration:none;padding:10px 16px;border-radius:6px">{{.L.Open}}</a></p>{{end}}
<hr style="border:none;border-top:1px solid #e7e5e4;margin:24px 0 12px">
<p style="font-size:12px;color:#78716c;margin:0">{{.L.Footer}} <a href="{{.Settings}}" style="color:#78716c">{{.L.Manage}}</a></p>
</div></body></html>
`))

var textTpl = texttpl.Must(texttpl.New("text").Parse(`{{.Title}}

{{.Body}}
{{if .Link}}
{{.L.Open}}: {{.Link}}
{{end}}
--
{{.L.Footer}}
{{.L.Manage}}: {{.Settings}}
`))

// Render returns the text and HTML bodies of c.
func Render(c Content) (text, html string, err error) {
	l, ok := labels[c.Locale]
	if !ok {
		l = labels["fr"]
	}
	data := struct {
		Content
		L struct{ Open, Footer, Manage string }
	}{c, l}
	var t, h bytes.Buffer
	if err := textTpl.Execute(&t, data); err != nil {
		return "", "", err
	}
	if err := htmlTpl.Execute(&h, data); err != nil {
		return "", "", err
	}
	return t.String(), h.String(), nil
}

func token(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func qp(s string) string {
	var b bytes.Buffer
	w := quotedprintable.NewWriter(&b)
	_, _ = w.Write([]byte(strings.ReplaceAll(s, "\n", "\r\n")))
	_ = w.Close()
	return b.String()
}

// Build returns a multipart/alternative message. Addresses must be validated by the caller;
// the subject is encoded (no header injection).
func Build(from string, to []string, subject, text, html string, now time.Time) []byte {
	boundary := "atl-" + token(12)
	domain := "atelier.local"
	if i := strings.LastIndex(from, "@"); i >= 0 {
		domain = strings.Trim(from[i+1:], "> ")
	}
	h := textproto.MIMEHeader{}
	h.Set("From", from)
	h.Set("To", strings.Join(to, ", "))
	h.Set("Subject", mime.QEncoding.Encode("utf-8", subject))
	h.Set("Date", now.Format(time.RFC1123Z))
	h.Set("Message-ID", "<"+token(16)+"@"+domain+">")
	h.Set("MIME-Version", "1.0")
	h.Set("Auto-Submitted", "auto-generated")
	h.Set("Content-Type", `multipart/alternative; boundary="`+boundary+`"`)
	var b strings.Builder
	for _, k := range []string{"From", "To", "Subject", "Date", "Message-ID", "MIME-Version", "Auto-Submitted", "Content-Type"} {
		b.WriteString(k + ": " + h.Get(k) + "\r\n")
	}
	b.WriteString("\r\n")
	for _, part := range []struct{ typ, body string }{{"text/plain", text}, {"text/html", html}} {
		b.WriteString("--" + boundary + "\r\n")
		b.WriteString("Content-Type: " + part.typ + "; charset=utf-8\r\nContent-Transfer-Encoding: quoted-printable\r\n\r\n")
		b.WriteString(qp(part.body) + "\r\n")
	}
	b.WriteString("--" + boundary + "--\r\n")
	return []byte(b.String())
}
