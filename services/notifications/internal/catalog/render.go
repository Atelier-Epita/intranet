package catalog

import (
	"fmt"
	"strconv"
	"strings"
	"text/template"
	"time"
	_ "time/tzdata" // Europe/Paris in distroless images
)

// Zone is the time zone of rendered dates.
var Zone = mustZone("Europe/Paris")

func mustZone(name string) *time.Location {
	z, err := time.LoadLocation(name)
	if err != nil {
		panic(err)
	}
	return z
}

// FormatDate renders an RFC 3339 time as a local date in locale; other values are returned as is.
func FormatDate(locale, v string) string {
	t, err := time.Parse(time.RFC3339, v)
	if err != nil {
		return v
	}
	t = t.In(Zone)
	if locale == "en" {
		return t.Format("January 2, 2006")
	}
	return t.Format("02/01/2006")
}

// FormatMoney renders integer cents as euros in locale; other values are returned as is.
func FormatMoney(locale, v string) string {
	c, err := strconv.ParseInt(v, 10, 64)
	if err != nil {
		return v
	}
	sign := ""
	if c < 0 {
		sign, c = "-", -c
	}
	if locale == "en" {
		return fmt.Sprintf("%s€%d.%02d", sign, c/100, c%100)
	}
	return fmt.Sprintf("%s%d,%02d €", sign, c/100, c%100)
}

func execute(locale, src string, params map[string]string) (string, error) {
	t, err := template.New("t").Option("missingkey=zero").Funcs(template.FuncMap{
		"date":  func(v string) string { return FormatDate(locale, v) },
		"money": func(v string) string { return FormatMoney(locale, v) },
	}).Parse(src)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	if err := t.Execute(&b, params); err != nil {
		return "", err
	}
	return strings.TrimSpace(b.String()), nil
}

// Render returns the title and body of a notification of type id in locale. Unknown types and
// template errors fall back to the type ID and an empty body.
func Render(id, locale string, params map[string]string) (title, body string) {
	locale = Locale(locale)
	t, ok := types[id]
	if id == WebhookTest {
		t, ok = Type{ID: id, Texts: texts[id]}, true
	}
	if !ok {
		return id, ""
	}
	txt := t.Texts[locale]
	if params == nil {
		params = map[string]string{}
	}
	title, err := execute(locale, txt.Title, params)
	if err != nil || title == "" {
		title = id
	}
	body, _ = execute(locale, txt.Body, params)
	return title, body
}
