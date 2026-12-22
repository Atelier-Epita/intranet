package sources

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/search/internal/config"
	"github.com/Atelier-Epita/intranet/services/search/internal/model"
)

type signer struct{ fail bool }

func (s signer) Sign(p principal.Principal) (string, error) {
	if s.fail {
		return "", errors.New("no key")
	}
	return "tok-" + p.ID, nil
}

// upstream serves canned JSON per path (with query) and checks the service token.
func upstream(t *testing.T, routes map[string]string) string {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get(principal.Header) != "tok-search" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		body, ok := routes[r.URL.RequestURI()]
		switch {
		case !ok:
			w.WriteHeader(http.StatusNotFound)
		case body == "500":
			w.WriteHeader(http.StatusInternalServerError)
		case body == "410":
			w.WriteHeader(http.StatusGone)
		default:
			_, _ = w.Write([]byte(body))
		}
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

func TestFetchAndList(t *testing.T) {
	url := upstream(t, map[string]string{
		"/v1/members/directory?ids=u1":           `{"items":[{"id":"u1","display_name":"Zoé Martin","avatar_key":"k"}]}`,
		"/v1/members/directory?ids=u2":           `{"items":[]}`,
		"/v1/members/directory?limit=50&cursor=": `{"items":[{"id":"u1","display_name":"Zoé"},{"id":"bad/id","display_name":"x"}],"next_cursor":"c2"}`,
		"/v1/inventory/items/I1":                 `{"id":"I1","name":"Perceuse","site_id":"paris","short_code":"A-1","category":"Outils","brand":"Bosch","model":"X","tags":["bois"]}`,
		"/v1/inventory/items/I2":                 `{"id":"I2","name":"Old","deleted_at":"2026-01-01T00:00:00Z"}`,
		"/v1/inventory/items/I3":                 `{"id":"OTHER","name":"Mismatch"}`,
		"/v1/inventory/items/I4":                 `not json`,
		"/v1/inventory/items/I5":                 `500`,
		"/v1/inventory/items/I6":                 `410`,
		"/v1/members/directory?ids=u3":           `[]`,
		"/v1/inventory/items?limit=200&cursor=c": `{"items":[{"id":"I1","name":"Perceuse"}]}`,
	})
	c := New(config.Upstreams{Members: url, Inventory: url}, signer{}, time.Second)
	ctx := context.Background()
	d, ok, err := c.Fetch(ctx, model.TypeMember, "u1")
	if err != nil || !ok || d.Title != "Zoé Martin" || d.URL != "/app/members/u1" || d.Subtitle != "" {
		t.Fatalf("member: %+v %v %v", d, ok, err)
	}
	if _, ok, err := c.Fetch(ctx, model.TypeMember, "u2"); ok || err != nil {
		t.Fatal("absent member must not be indexed")
	}
	if _, ok, err := c.Fetch(ctx, model.TypeMember, "u3"); ok || err != nil {
		t.Fatal("malformed directory page must not be indexed")
	}
	docs, next, err := c.List(ctx, model.TypeMember, "")
	if err != nil || len(docs) != 1 || next != "c2" {
		t.Fatalf("member list: %+v %q %v", docs, next, err)
	}
	d, ok, _ = c.Fetch(ctx, model.TypeItem, "I1")
	if !ok || d.Subtitle != "A-1 · Outils · Bosch · X" || !slices.Contains(d.Keywords, "bois") || d.SiteID != "paris" {
		t.Fatalf("item: %+v", d)
	}
	for _, id := range []string{"I2", "I3", "I4", "I6", "missing"} {
		if _, ok, err := c.Fetch(ctx, model.TypeItem, id); ok || (err != nil && id != "I4") {
			t.Fatalf("%s must not be indexed: %v", id, err)
		}
	}
	if _, _, err := c.Fetch(ctx, model.TypeItem, "I5"); problem.From(err).Status != http.StatusServiceUnavailable {
		t.Fatalf("5xx: %v", err)
	}
	if docs, _, err := c.List(ctx, model.TypeItem, "c"); err != nil || len(docs) != 1 {
		t.Fatalf("item list: %v %v", docs, err)
	}
	if _, _, err := c.List(ctx, model.TypeItem, "zzz"); err == nil {
		t.Fatal("list 404 must fail")
	}
	bad := New(config.Upstreams{Inventory: url}, signer{fail: true}, time.Second)
	if _, _, err := bad.Fetch(ctx, model.TypeItem, "I1"); err == nil {
		t.Fatal("sign error expected")
	}
	down := New(config.Upstreams{Inventory: "http://127.0.0.1:1"}, signer{}, time.Second)
	if _, _, err := down.Fetch(ctx, model.TypeItem, "I1"); problem.From(err).Status != http.StatusServiceUnavailable {
		t.Fatalf("down: %v", err)
	}
	if len(c) != len(model.Types) {
		t.Fatal("the sources must cover every type")
	}
}

func conv(t *testing.T, f converter, raw string) model.Document {
	t.Helper()
	d, ok := f(json.RawMessage(raw))
	if !ok {
		t.Fatalf("not converted: %s", raw)
	}
	return d
}

func TestConverters(t *testing.T) {
	l := conv(t, convert(location), `{"id":"L1","site_id":"paris","name":"Armoire","type":"furniture","ancestors":[{"name":"Salle A"},{"name":""},{"name":"Mur"}]}`)
	if l.Subtitle != "Salle A / Mur" || l.URL != "/app/inventory?site=paris&location=L1" {
		t.Fatalf("location: %+v", l)
	}
	e := conv(t, convert(event), `{"id":"E1","title":"Réunion","visibility":"private","created_by":"u1","location":"Atelier",
		"invitees":{"user_ids":["u2"],"role_ids":["R1"],"project_role_ids":["PR1"]},"invite_read_private_holders":false}`)
	if e.ACL.Visibility != "private" || e.ACL.ReadPrivateHolders || e.ACL.InviteeIDs[0] != "u2" || e.Subtitle != "Atelier" {
		t.Fatalf("event: %+v", e)
	}
	if e := conv(t, convert(event), `{"id":"E2","title":"Old","visibility":"weird"}`); !e.ACL.ReadPrivateHolders || e.ACL.Visibility != "private" {
		t.Fatalf("event defaults: %+v", e.ACL)
	}
	if _, ok := convert(event)(json.RawMessage(`{"id":"E3","title":"Réservé","busy":true}`)); ok {
		t.Fatal("busy views must not be indexed")
	}
	p := conv(t, convert(project), `{"id":"P1","site_id":"paris","name":"Char","owner_id":"u1","member_ids":["u2"],"tags":["fête"]}`)
	if p.ProjectID != "P1" || !slices.Equal(p.ACL.MemberIDs, []string{"u2", "u1"}) {
		t.Fatalf("project: %+v", p)
	}
	s := conv(t, convert(sheet), `{"id":"S1","site_id":"paris","purpose":"Tournage","created_by":"u3","borrower":{"kind":"external","person_id":"X1","display_name":"Jean Secret"},"lines":[{"name":"Caméra","short_code":"A-2"}]}`)
	if s.Title != "" || s.ACL.BorrowerID != "" || strings.Contains(s.Title+s.Subtitle+strings.Join(s.Keywords, " "), "Secret") {
		t.Fatalf("external borrower leaked: %+v", s)
	}
	if s := conv(t, convert(sheet), `{"id":"S2","borrower":{"kind":"member","member_id":"u4","display_name":"Ana"}}`); s.Title != "Ana" || s.ACL.BorrowerID != "u4" {
		t.Fatalf("member sheet: %+v", s)
	}
	ind := conv(t, party(model.TypeCustomer, "/app/finance/customers/"), `{"id":"C1","kind":"individual","name":"Jean Dupont","account_code":"C00012","siren":"123"}`)
	if ind.Title != "C00012" || strings.Contains(strings.Join(ind.Keywords, " "), "123") {
		t.Fatalf("individual leaked: %+v", ind)
	}
	if _, ok := party(model.TypeCustomer, "/x/")(json.RawMessage(`{"id":"C2","kind":"individual","name":"Jean"}`)); ok {
		t.Fatal("individual without account code indexed")
	}
	co := conv(t, party(model.TypeSupplier, "/app/finance/suppliers/"), `{"id":"S1","kind":"company","name":"ACME","account_code":"F001","siret":"999"}`)
	if co.Title != "ACME" || co.URL != "/app/finance/suppliers/S1" || !slices.Contains(co.Keywords, "999") {
		t.Fatalf("company: %+v", co)
	}
	inv := conv(t, document(model.TypeInvoice, "/app/finance/invoices/"), `{"id":"F1","site_id":"paris","project_id":"P1","number":"F-PAR-2026-0001","subject":"Stand"}`)
	if inv.Title != "F-PAR-2026-0001" || inv.Subtitle != "Stand" || inv.ProjectID != "P1" {
		t.Fatalf("invoice: %+v", inv)
	}
	if dr := conv(t, document(model.TypeQuote, "/q/"), `{"id":"Q1","subject":"Stand"}`); dr.Title != "Stand" || dr.Subtitle != "" {
		t.Fatalf("draft quote: %+v", dr)
	}
	pu := conv(t, convert(purchase), `{"id":"A1","title":"Vis","requested_by":"u5","supplier_invoice_ref":"FA-9"}`)
	if pu.ACL.CreatorID != "u5" || pu.Keywords[0] != "FA-9" {
		t.Fatalf("purchase: %+v", pu)
	}
	for _, f := range []converter{
		convert(member), convert(item), convert(location), convert(event), convert(project), convert(sheet), convert(purchase),
		party(model.TypeCustomer, "/"), document(model.TypeQuote, "/"),
	} {
		if _, ok := f(json.RawMessage(`{"id":"x/y"}`)); ok {
			t.Fatal("invalid ID indexed")
		}
	}
}
